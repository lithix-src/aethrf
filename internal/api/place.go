package api

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/ui"
	"github.com/lithix-src/aetherrf/internal/whereabouts"
)

const (
	worstAccuracyM = 100_000
	contacts       = "contacts"
	itself         = "station"
	itsName        = "The station"
	// Aircraft and ships know their own position much better than anyone who uses a phone.
	senderAccuracyM = 100
)

// placeNames are read when someone asks first, because most stations never need them.
var placeNames = sync.OnceValues(func() ([]whereabouts.Name, error) { return whereabouts.ReadNames(ui.Map()) })

func (s *Server) getPlace(r *http.Request) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	p, known := s.source.Place()
	if !known {
		return object{"known": false}, nil
	}
	return object{"known": true, "place": object{
		"latitude": p.Latitude, "longitude": p.Longitude, "accuracy_m": p.AccuracyM, "source": p.Source,
		"shared_at": journal.Stamp(p.SharedAt.UnixMilli()), "forgotten_at": journal.Stamp(p.SharedAt.Add(whereabouts.Lifetime).UnixMilli()),
	}}, nil
}

func (o operations) sharePlace(r *http.Request, caller authority.Principal) (any, error) {
	p, err := readPlace(r)
	if err != nil {
		return nil, err
	}
	if err := o.control.SharePlace(r.Context(), caller, p); err != nil {
		return nil, err
	}
	return o.getPlace(r)
}

// readPlace reads what a person said about where something is.
func readPlace(r *http.Request) (whereabouts.Place, error) {
	var b struct {
		Latitude  *float64 `json:"latitude"`
		Longitude *float64 `json:"longitude"`
		AccuracyM *float64 `json:"accuracy_m"`
		Source    *string  `json:"source"`
	}
	if err := decode(r, &b); err != nil {
		return whereabouts.Place{}, err
	}
	f := &fields{}
	p := whereabouts.Place{
		Point:     whereabouts.Point{Latitude: given(f, "latitude", b.Latitude), Longitude: given(f, "longitude", b.Longitude)},
		AccuracyM: given(f, "accuracy_m", b.AccuracyM), Source: given(f, "source", b.Source),
	}
	f.check(math.Abs(p.Latitude) <= 90, "latitude must be -90 to 90")
	f.check(math.Abs(p.Longitude) <= 180, "longitude must be -180 to 180")
	f.check(p.AccuracyM >= 0 && p.AccuracyM <= worstAccuracyM, "accuracy_m must be 0 to %d", worstAccuracyM)
	f.check(p.Source == whereabouts.FromDevice || p.Source == whereabouts.FromMap, "source must be device or map")
	return p, f.err
}

func (o operations) forgetPlace(r *http.Request, caller authority.Principal) (any, error) {
	return &reply{status: http.StatusNoContent}, o.control.ForgetPlace(r.Context(), caller)
}

func (s *Server) getStationPlace(r *http.Request) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	p, known := s.source.StationPlace()
	if !known {
		return object{"known": false}, nil
	}
	return object{"known": true, "place": object{
		"latitude": p.Latitude, "longitude": p.Longitude, "accuracy_m": p.AccuracyM, "source": p.Source,
		"set_at": journal.Stamp(p.SharedAt.UnixMilli()),
	}}, nil
}

func (o operations) placeStation(r *http.Request, caller authority.Principal) (any, error) {
	p, err := readPlace(r)
	if err != nil {
		return nil, err
	}
	if err := o.control.PlaceStation(r.Context(), caller, p); err != nil {
		return nil, err
	}
	return o.getStationPlace(r)
}

func (o operations) unplaceStation(r *http.Request, caller authority.Principal) (any, error) {
	return &reply{status: http.StatusNoContent}, o.control.UnplaceStation(r.Context(), caller)
}

// from describes something as seen from us. A direction to what is closer than anyone can know is left out.
func from(us whereabouts.Place, kind, name string, at whereabouts.Point, accuracyM float64) object {
	meters := whereabouts.Distance(us.Point, at)
	o := object{"kind": kind, "name": name, "latitude": at.Latitude, "longitude": at.Longitude, "distance_m": whereabouts.Round(meters)}
	if meters > us.AccuracyM+accuracyM {
		bearing := whereabouts.Bearing(us.Point, at)
		o["bearing_deg"], o["direction"] = bearing, whereabouts.Direction(bearing)
	}
	return o
}

func (s *Server) surroundings(r *http.Request) (any, error) {
	q := query(r, "kind", "name", "hours", "limit")
	limit, hours := q.integer("limit", 3, 1, 50), q.integer("hours", 1, 1, 168)
	kind, part := q.values.Get("kind"), strings.ToLower(q.values.Get("name"))
	senders := []string{bands.ReadAircraft, bands.ReadShips}
	if q.values.Has("kind") && !slices.Contains(slices.Concat(whereabouts.Kinds, senders, []string{contacts, itself}), kind) {
		q.fail("kind must be station, towns, airports, ports, contacts, aircraft or ships")
	}
	if q.values.Has("name") && (part == "" || len(part) > 200) {
		q.fail("name must have 1 to 60 characters")
	}
	if q.err != nil {
		return nil, q.err
	}
	us, known := s.source.Place()
	if !known {
		return object{"known": false}, nil
	}
	all, err := placeNames()
	if err != nil {
		return nil, err
	}
	around, looked := []object{}, object{}
	if at, known := s.source.StationPlace(); known && (kind == "" || kind == itself) && strings.Contains(strings.ToLower(itsName), part) {
		around = append(around, from(us, itself, itsName, at.Point, at.AccuracyM))
	}
	for _, one := range whereabouts.Kinds {
		if kind != "" && kind != one {
			continue
		}
		for _, n := range whereabouts.Nearest(all, us.Point, one, part, limit) {
			around = append(around, from(us, one, n.Name.Name, n.Point, whereabouts.NamesAccuracyM))
		}
	}
	if kind == "" || kind == contacts {
		found := s.peopleNear(us, part)
		around = append(around, found[:min(limit, len(found))]...)
	}
	for _, one := range senders {
		if kind != "" && kind != one {
			continue
		}
		found, records, err := s.sendersNear(r.Context(), us, one, part, time.Duration(hours)*time.Hour)
		if err != nil {
			return nil, err
		}
		around, looked[one] = append(around, found[:min(limit, len(found))]...), records
	}
	return object{"known": true, "shared_at": journal.Stamp(us.SharedAt.UnixMilli()), "accuracy_m": us.AccuracyM, "around": around, "looked": looked}, nil
}

// sendersNear returns the aircraft or ships of the last hours, the nearest first, and how many records
// could have some.
func (s *Server) sendersNear(ctx context.Context, us whereabouts.Place, kind, part string, window time.Duration) ([]object, int, error) {
	to := s.source.Live().NowMS
	found, looked, err := s.journal.Positions(ctx, []string{kind}, to-window.Milliseconds(), to)
	if err != nil {
		return nil, 0, err
	}
	var out []object
	for _, one := range found {
		var d struct {
			whereabouts.Point
			Address  string `json:"address"`
			MMSI     string `json:"mmsi"`
			Callsign string `json:"callsign"`
			Name     string `json:"name"`
			At       string `json:"position_at"`
			Altitude *int   `json:"altitude_ft"`
		}
		if err := json.Unmarshal(one.Data, &d); err != nil {
			return nil, 0, err
		}
		name := d.Name
		for _, other := range []string{d.Callsign, d.MMSI, d.Address} {
			if name == "" {
				name = other
			}
		}
		if !strings.Contains(strings.ToLower(name), part) {
			continue
		}
		o := from(us, kind, name, d.Point, senderAccuracyM)
		o["seen_at"], o["observation_id"] = d.At, one.ObservationID
		if d.Altitude != nil {
			o["altitude_ft"] = *d.Altitude
		}
		out = append(out, o)
	}
	return nearestFirst(out), looked[kind].Records, nil
}

package api

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/channels"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/mesh"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/whereabouts"
)

// nearHz is how far a signal in a scan may be from the frequency that someone reported.
const nearHz = 50_000

func sourceJSON(one mesh.Source, now time.Time, caller authority.Principal) object {
	out := object{
		"id": one.ID, "name": one.Name, "kind": one.Kind, "state": one.State(now), "simulated": one.Simulated,
		"since": journal.Stamp(one.Since.UnixMilli()), "findings": len(one.Findings),
	}
	if !one.LastReportAt.IsZero() {
		out["last_report_at"] = journal.Stamp(one.LastReportAt.UnixMilli())
	}
	if caller.Sees(one.Owner) {
		out["client_id"] = one.Owner.ClientID
	}
	return out
}

func sourceID(r *http.Request) (string, error) {
	id := r.PathValue("source_id")
	if !profile.ValidSlug(id) {
		return "", invalid("source_id must be a lowercase slug")
	}
	return id, nil
}

func (o operations) joinMesh(r *http.Request, caller authority.Principal) (any, error) {
	id, err := sourceID(r)
	if err != nil {
		return nil, err
	}
	var b struct {
		Name      *string `json:"name"`
		Kind      *string `json:"kind"`
		Simulated bool    `json:"simulated"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	name, kind := strings.TrimSpace(given(f, "name", b.Name)), given(f, "kind", b.Kind)
	f.check(name != "" && utf8.RuneCountInString(name) <= longestName, "name must have 1 to %d characters", longestName)
	f.check(slices.Contains(mesh.SourceKinds, kind), "kind must be one of %v", mesh.SourceKinds)
	if f.err != nil {
		return nil, f.err
	}
	one, err := o.control.JoinMesh(r.Context(), caller, id, name, kind, b.Simulated)
	if err != nil {
		return nil, err
	}
	return sourceJSON(one, o.now(), caller), nil
}

func (o operations) reportFindings(r *http.Request, caller authority.Principal) (any, error) {
	id, err := sourceID(r)
	if err != nil {
		return nil, err
	}
	var b struct {
		FoundAt *time.Time `json:"found_at"`
		Place   *struct {
			Latitude  *float64 `json:"latitude"`
			Longitude *float64 `json:"longitude"`
			AccuracyM *float64 `json:"accuracy_m"`
		} `json:"place"`
		Findings []mesh.Finding `json:"findings"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	at := given(f, "found_at", b.FoundAt)
	f.check(len(b.Findings) >= 1 && len(b.Findings) <= mesh.MostInReport, "findings must be 1 to %d", mesh.MostInReport)
	for _, one := range b.Findings {
		if err := one.Check(); err != nil {
			f.check(false, "findings: %v", err)
		}
	}
	var place *whereabouts.Point
	if p := b.Place; p != nil {
		place = &whereabouts.Point{Latitude: given(f, "latitude", p.Latitude), Longitude: given(f, "longitude", p.Longitude)}
		f.check(place.Latitude >= -90 && place.Latitude <= 90, "latitude must be -90 to 90")
		f.check(place.Longitude >= -180 && place.Longitude <= 180, "longitude must be -180 to 180")
		accuracy := given(f, "accuracy_m", p.AccuracyM)
		f.check(accuracy >= 0 && accuracy <= mesh.WorstAccuracyM, "accuracy_m must be 0 to %d. Leave the place out if it is not known better", mesh.WorstAccuracyM)
	}
	if f.err != nil {
		return nil, f.err
	}
	one, err := o.control.ReportFindings(r.Context(), caller, id, at, place, b.Findings)
	if err != nil {
		return nil, err
	}
	return sourceJSON(one, o.now(), caller), nil
}

func (o operations) leaveMesh(r *http.Request, caller authority.Principal) (any, error) {
	id, err := sourceID(r)
	if err != nil {
		return nil, err
	}
	return &reply{status: http.StatusNoContent}, o.control.LeaveMesh(r.Context(), caller, id)
}

func (s *Server) now() time.Time { return time.UnixMilli(s.source.Live().NowMS) }

// reported is a finding with the source that it is from.
type reported struct {
	source string
	mesh.Kept
}

// getMesh puts what every source found beside what the station's own radios did.
func (s *Server) getMesh(r *http.Request, caller authority.Principal) (any, error) {
	p := query(r, "hours", "source_id")
	hours, only := p.integer("hours", 24, 1, 168), p.slug("source_id")
	if p.err != nil {
		return nil, p.err
	}
	l, now := s.source.Live(), s.now()
	from := now.Add(-time.Duration(hours) * time.Hour)
	sources, all := []object{}, []reported{}
	for _, one := range s.source.Sources() {
		if only != "" && one.ID != only {
			continue
		}
		o, since := sourceJSON(one, now, caller), one.After(from)
		o["newest"] = newestOf(since)
		sources = append(sources, o)
		for _, k := range since {
			all = append(all, reported{one.ID, k})
		}
	}
	if only != "" && len(sources) == 0 {
		return nil, &problem{Status: http.StatusNotFound, Code: "not_found", Detail: "no such source"}
	}
	slices.SortStableFunc(all, func(a, b reported) int { return b.FoundAt.Compare(a.FoundAt) })
	// What the station heard at another place says nothing about this one.
	here := time.UnixMilli(max(from.UnixMilli(), l.MovedMS))
	looks, err := s.journal.LastLooks(r.Context(), here.UnixMilli(), l.NowMS+1)
	if err != nil {
		return nil, err
	}
	compared, err := s.compared(r.Context(), l, here, looks, all)
	if err != nil {
		return nil, err
	}
	out := object{
		"from": journal.Stamp(from.UnixMilli()), "to": journal.Stamp(l.NowMS), "simulated": s.cfg.Mode == evidence.ModeSimulation,
		"radios": radiosIn(l, looks), "sources": sources, "kinds": summedUp(all), "signals": compared,
	}
	if caller.May(authority.ReadPlace) {
		out["places"] = placesOf(all)
	}
	return out, nil
}

// newestOf leaves out where it was, so that everybody who may see the source may see it.
func newestOf(found []mesh.Kept) []object {
	out := []object{}
	for _, k := range mesh.Newest(found) {
		out = append(out, object{"found_at": journal.Stamp(k.FoundAt.UnixMilli()), "summary": k.Finding.InWords(), "finding": k.Finding})
	}
	return out
}

func radiosIn(l Live, looks []journal.LastLook) []object {
	out := []object{}
	for _, one := range l.Radios {
		o := object{"receiver_id": one.ID, "name": one.Name}
		if i := slices.IndexFunc(looks, func(k journal.LastLook) bool { return k.ReceiverID == one.ID }); i >= 0 {
			o["last_looked_at"], o["observation_id"] = journal.Stamp(looks[i].EndedAt), looks[i].ID
		}
		out = append(out, o)
	}
	return out
}

// summedUp counts the findings of each kind. all is newest first.
func summedUp(all []reported) []object {
	out := []object{}
	for _, k := range mesh.Kinds {
		by, states, newest := map[string]bool{}, map[string]int{}, time.Time{}
		for _, one := range all {
			if one.Finding.Kind != k.Name {
				continue
			}
			by[one.source] = true
			states[one.Finding.State]++
			if newest.IsZero() {
				newest = one.FoundAt
			}
		}
		o := object{"kind": k.Name, "title": k.Title, "sources": len(by), "found": states[mesh.Found], "nothing": states[mesh.Nothing], "not_looked": states[mesh.NotLooked]}
		o["summary"] = "Nobody has looked in this time."
		if len(by) > 0 {
			o["newest_at"] = journal.Stamp(newest.UnixMilli())
			o["summary"] = meshInWords(k, len(by), states)
		}
		out = append(out, o)
	}
	return out
}

func meshInWords(k mesh.Kind, sources int, states map[string]int) string {
	text := []string{}
	if n := states[mesh.Found]; n > 0 {
		text = append(text, count(n, "finding", "findings")+" of "+k.Places)
	}
	if n := states[mesh.Nothing]; n > 0 {
		text = append(text, strconv.Itoa(n)+" of "+k.Empty)
	}
	if n := states[mesh.NotLooked]; n > 0 {
		text = append(text, strconv.Itoa(n)+" where it could not look")
	}
	return strings.Join(text, ", ") + ", from " + count(sources, "source", "sources") + "."
}

// placesOf puts the findings of each square together, those with the newest first.
func placesOf(all []reported) []object {
	type square struct {
		at    whereabouts.Point
		found []object
	}
	squares := []*square{}
	in := map[whereabouts.Point]*square{}
	for _, one := range all {
		if one.Place == nil {
			continue
		}
		here := in[*one.Place]
		if here == nil {
			here = &square{at: *one.Place}
			in[*one.Place], squares = here, append(squares, here)
		}
		here.found = append(here.found, object{"source_id": one.source, "found_at": journal.Stamp(one.FoundAt.UnixMilli()), "finding": one.Finding})
	}
	out := []object{}
	for _, one := range squares {
		out = append(out, object{"latitude": one.at.Latitude, "longitude": one.at.Longitude, "size_deg": mesh.SquareDeg, "findings": one.found})
	}
	return out
}

// compared puts the newest finding of each source on a frequency beside the station's newest look there.
func (s *Server) compared(ctx context.Context, l Live, from time.Time, looks []journal.LastLook, all []reported) ([]object, error) {
	out, seen, byKind := []object{}, map[int64]bool{}, map[string][]channels.Look{}
	for _, first := range all {
		hz := first.Finding.FrequencyHz
		if hz == 0 || seen[hz] {
			continue
		}
		seen[hz] = true
		own, err := s.ownLook(ctx, l, from, looks, byKind, hz)
		if err != nil {
			return nil, err
		}
		of, states, had := []object{}, map[string]bool{}, map[string]bool{}
		for _, one := range all {
			if one.Finding.FrequencyHz != hz || had[one.source] {
				continue
			}
			had[one.source], states[one.Finding.State] = true, true
			of = append(of, object{"source_id": one.source, "state": one.Finding.State, "basis": one.Finding.Basis, "found_at": journal.Stamp(one.FoundAt.UnixMilli())})
		}
		title := mhz(hz) + " MHz"
		if _, at, ok := channels.Of(hz); ok && at == hz {
			title = s.titleOf(hz)
		}
		out = append(out, object{"frequency_hz": hz, "title": title, "station": own, "sources": of, "comparison": agreement(own["state"].(string), states)})
	}
	return out, nil
}

// agreement says whether the station and all sources that looked say the same.
func agreement(own string, states map[string]bool) string {
	switch {
	case own == mesh.NotLooked:
		return "station_did_not_look"
	case !states[mesh.Found] && !states[mesh.Nothing]:
		return "only_station"
	case states[mesh.Found] && states[mesh.Nothing], !states[own]:
		return "differ"
	}
	return "agree"
}

// ownLook is what the station's own radios say about a frequency.
func (s *Server) ownLook(ctx context.Context, l Live, from time.Time, looks []journal.LastLook, byKind map[string][]channels.Look, hz int64) (object, error) {
	say := func(found bool, at int64, id string) object {
		state := mesh.Nothing
		if found {
			state = mesh.Found
		}
		return object{"state": state, "looked_at": journal.Stamp(at), "observation_id": id}
	}
	if k, at, ok := channels.Of(hz); ok {
		scans, known := byKind[k.Title]
		if !known {
			since := []journal.Since{}
			for _, one := range l.Radios {
				since = append(since, journal.Since{ReceiverID: one.ID, MS: from.UnixMilli()})
			}
			var err error
			if scans, err = s.looksAt(ctx, k, since, false); err != nil {
				return nil, err
			}
			byKind[k.Title] = scans
		}
		for _, one := range scans {
			if one.StartHz <= at && one.StopHz > at {
				return say(one.Seen[at] > 0, one.At, one.ObservationID), nil
			}
		}
		return object{"state": mesh.NotLooked}, nil
	}
	for _, one := range looks {
		if hz < one.StartHz || hz >= one.StopHz {
			continue
		}
		near := int64(nearHz)
		var recipe profile.Profile
		if json.Unmarshal(one.Profile, &recipe) == nil && recipe.Sweep != nil {
			near = max(near, recipe.Sweep.BinWidthHz)
		}
		found := false
		for _, sig := range one.Signals {
			found = found || !sig.Own && max(sig.Hz-hz, hz-sig.Hz) <= near
		}
		return say(found, one.EndedAt, one.ID), nil
	}
	return object{"state": mesh.NotLooked}, nil
}

func (s *Server) titleOf(hz int64) string {
	k, _, _ := channels.Of(hz)
	title, _ := channelJSON(k, channels.Channel{Hz: hz})["title"].(string)
	return title
}

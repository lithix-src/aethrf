package api

import (
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/stations"
)

// otherJSON shows another station. Its login is not among it, and where it is only for those who
// may audit.
func otherJSON(o stations.State, p authority.Principal) object {
	out := object{"id": o.ID, "name": o.Name, "state": o.State, "added_at": journal.Stamp(o.Added)}
	set(out, "reason", o.Last.Reason)
	set(out, "detail", o.Last.Detail)
	set(out, "station_id", o.StationID)
	set(out, "version", o.Version)
	if !o.Asked.IsZero() {
		out["asked_at"] = journal.Stamp(o.Asked.UnixMilli())
	}
	if !o.Answered.IsZero() {
		out["answered_at"] = journal.Stamp(o.Answered.UnixMilli())
	}
	if p.SeesAll() {
		out["address"], out["fingerprint"] = o.Address, o.Fingerprint
	}
	return out
}

func (s *Server) otherStations(r *http.Request, caller authority.Principal) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	items := []object{}
	for _, one := range s.source.Stations().All() {
		items = append(items, otherJSON(one, caller))
	}
	return object{"stations": items}, nil
}

// wantedThere reads what is wanted of another station.
func wantedThere(r *http.Request) (id, path string, err error) {
	p := query(r, "path")
	path = p.values.Get("path")
	if path == "" || len(path) > 2000 {
		p.fail("path is required, with at most 2000 characters")
	}
	return r.PathValue("other_id"), path, p.err
}

// elsewhere turns what went wrong with another station into an answer of this one.
func elsewhere(id string, err error) error {
	var f *stations.Failure
	var r *stations.Refusal
	switch {
	case errors.As(err, &f):
		return &problem{Status: http.StatusBadGateway, Code: "station_unreachable", Reason: f.Reason, Detail: f.Detail}
	case errors.As(err, &r):
		return &problem{Status: r.Status, Code: r.Code, Reason: r.Reason, Detail: r.Detail, OldestCursor: r.OldestCursor, MissedEvents: r.MissedEvents, FromStation: id}
	case errors.Is(err, stations.ErrUnknown), errors.Is(err, stations.ErrNotPassedOn):
		return &problem{Status: http.StatusNotFound, Code: "not_found", Detail: err.Error()}
	}
	return err
}

func (s *Server) readElsewhere(r *http.Request) (any, error) {
	id, path, err := wantedThere(r)
	if err != nil {
		return nil, err
	}
	now := s.source.Live().NowMS
	answer, from, err := s.source.Stations().Read(r.Context(), id, path)
	if err != nil {
		return nil, elsewhere(id, err)
	}
	return object{"station": object{"id": id, "name": from.Name}, "asked_at": journal.Stamp(now), "path": path, "answer": answer}, nil
}

// fileElsewhere passes a file on while it arrives.
func (s *Server) fileElsewhere(r *http.Request) (any, error) {
	id, path, err := wantedThere(r)
	if err != nil {
		return nil, err
	}
	file, err := s.source.Stations().File(r.Context(), id, path, r.Header.Get("Range"))
	if err != nil {
		return nil, elsewhere(id, err)
	}
	return raw(func(w http.ResponseWriter, r *http.Request) {
		defer func() { _ = file.Body.Close() }()
		for _, name := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges"} {
			if v := file.Header.Get(name); v != "" {
				w.Header().Set(name, v)
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(10 * time.Minute))
		w.WriteHeader(file.Status)
		if r.Method != http.MethodHead {
			// If it breaks off, fewer bytes than the length says arrive, and the server ends the connection.
			_, _ = io.Copy(w, file.Body)
		}
	}), nil
}

var (
	marks = strings.NewReplacer(" ", "", ":", "")
	mark  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	login = regexp.MustCompile(`^[!-~]{8,200}$`)
)

func (o operations) putStation(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Name        *string `json:"name"`
		Address     *string `json:"address"`
		Fingerprint *string `json:"fingerprint"`
		Login       *string `json:"login"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	next := journal.OtherStation{ID: r.PathValue("other_id"), Name: f.label("name", b.Name)}
	f.check(profile.ValidSlug(next.ID), "the ID must be a lowercase slug")
	where, ok := radios.Address(given(f, "address", b.Address))
	f.check(ok, "address must be a name or a private IP address with a port, such as cabin.lan:8443")
	next.Address = where
	next.Fingerprint = strings.ToLower(marks.Replace(given(f, "fingerprint", b.Fingerprint)))
	f.check(mark.MatchString(next.Fingerprint), "fingerprint must be the 64 hexadecimal digits that Settings, Phone of the other station shows")
	if b.Login != nil {
		next.Login = *b.Login
		f.check(login.MatchString(next.Login), "login must be the secret of a login of the other station")
	}
	if f.err != nil {
		return nil, f.err
	}
	if err := o.control.PutStation(r.Context(), p, next); err != nil {
		return nil, elsewhere(next.ID, err)
	}
	now, ok := o.source.Stations().Find(next.ID)
	if !ok {
		return nil, journal.ErrNotFound // Somebody removed it in the meantime.
	}
	return otherJSON(now, p), nil
}

func (o operations) removeStation(r *http.Request, p authority.Principal) (any, error) {
	if err := o.control.RemoveStation(r.Context(), p, r.PathValue("other_id")); err != nil {
		return nil, err
	}
	return &reply{status: http.StatusNoContent}, nil
}

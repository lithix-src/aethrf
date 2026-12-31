package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/changes"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/library/kinds"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/snapshot"
)

func (s *Server) kinds(r *http.Request) (any, error) {
	p := query(r, "q")
	q, found := strings.TrimSpace(p.values.Get("q")), kinds.All
	if p.values.Has("q") {
		if q == "" || len(q) > 100 {
			p.fail("q must have 1 to 100 characters")
		}
		found = kinds.Find(q)
	}
	if p.err != nil {
		return nil, p.err
	}
	items := []object{}
	for _, k := range found {
		items = append(items, object{"id": k.ID, "title": k.Title})
	}
	return object{"kinds": items}, nil
}

func (s *Server) kind(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	k, ok := kinds.Of(r.PathValue("kind_id"))
	if !ok {
		return nil, &problem{Status: http.StatusNotFound, Code: "not_found", Detail: "no such kind"}
	}
	limits := []object{}
	for _, l := range k.Limits {
		one := object{"says": l.Says, "basis": "judgement"}
		if l.Source != "" {
			one["basis"], one["source"] = "source", l.Source
		}
		limits = append(limits, one)
	}
	out := object{
		"id": k.ID, "title": k.Title, "types": k.Types, "signals": append([]string{}, k.Signals...), "look_for": k.LookFor,
		"expect": k.Expect, "how": k.How, "good": k.Good, "weak": k.Weak, "false": k.False, "empty": k.Empty,
		"confused_with": k.Confused, "next": k.Next, "limits": limits,
	}
	set(out, "from_hz", k.FromHz)
	set(out, "to_hz", k.ToHz)
	set(out, "needs_processing", k.Missing)
	if k.Messages != nil {
		out["messages"] = k.Messages
	}
	return out, nil
}

// snapshot judges a record from what is stored.
func (s *Server) snapshot(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	o, now, err := s.reading(r.Context(), r.PathValue("observation_id"))
	started, ended := time.UnixMilli(o.StartedAt), time.UnixMilli(o.EndedAt)
	opts := snapshot.Options{To: ended, Simulated: o.Mode == evidence.ModeSimulation}
	if o.Decoded != nil {
		opts.ReadsMessages = o.ReceiverKind == radios.HackRF
		opts.Messages = &snapshot.Messages{
			Kind: o.Decoded.Kind, Senders: o.Decoded.Count, Messages: o.Decoded.Messages, HeardOnce: o.Decoded.HeardOnce, Seconds: ended.Sub(started).Seconds(),
		}
		if errors.Is(err, journal.ErrSpectrumExpired) { // The messages are kept for longer.
			return snapshot.Of(nil, opts), nil
		}
	}
	if err != nil {
		return nil, err
	}
	if o.Capture == evidence.Scan && recipeOf(o).Sweep != nil {
		if err := s.earlier(r.Context(), o, now, &opts); err != nil {
			return nil, err
		}
	}
	return snapshot.Of([]snapshot.Frame{{At: started, Spectrum: now.Spectrum, Sweeps: now.Sweeps}}, opts), nil
}

// earlier counts in which scans that were made alike there was a signal.
func (s *Server) earlier(ctx context.Context, o journal.Observation, now changes.Reading, opts *snapshot.Options) error {
	scans, power, err := s.journal.Alike(ctx, o, now.Spectrum, s.source.Live().MovedMS, changes.Most)
	if err != nil {
		return err
	}
	before := make([]changes.Reading, len(scans))
	for i := range scans {
		before[i] = readingOf(scans[i], power[i])
	}
	opts.EarlierScans = len(scans)
	opts.SeenEarlier = func(hz int64) (n int) {
		for _, b := range before {
			if b.Has(hz) {
				n++
			}
		}
		return n
	}
	return nil
}

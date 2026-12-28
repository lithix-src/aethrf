package api

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/journal"
)

const (
	defaultStrongest = 20
	mostStrongest    = 100
)

// lately reads a window from a query: the last 24 hours, unless it says something else.
func (s *Server) lately(p *params) (from, to int64, err error) {
	end := time.UnixMilli(s.source.Live().NowMS)
	if t := p.time("to", false); t != nil {
		end = *t
	}
	begin := end.Add(-levelsWindow)
	if t := p.time("from", false); t != nil {
		begin = *t
	}
	switch from, to = begin.UnixMilli(), end.UnixMilli(); {
	case p.err != nil:
		return 0, 0, p.err
	case from >= to:
		return 0, 0, invalid("from must be before to")
	case end.Sub(begin) > maxCoverageWindow:
		return 0, 0, &problem{Status: http.StatusBadRequest, Code: "window_too_large", Detail: "the window may span at most 7 days"}
	}
	return from, to, nil
}

// alike is how far apart two radios may show the same signal.
const alike = 50_000

// strongest ranks the signals of the newest look at each frequency. One radio may hear what another
// one misses, so only a newer look of the same radio replaces what it heard.
func (s *Server) strongest(r *http.Request) (any, error) {
	p := query(r, "from", "to", "limit")
	limit := p.integer("limit", defaultStrongest, 1, mostStrongest)
	from, to, err := s.lately(p)
	if err != nil {
		return nil, err
	}
	looks, err := s.journal.LastLooks(r.Context(), from, to)
	if err != nil {
		return nil, err
	}
	type found struct {
		hz    int64
		radio string
		above float64
		show  object
	}
	var all []found
	looked := []object{}
	for i, l := range looks {
		recipe, n := recipeOf(l.Observation), 0
		for at, one := range signalsJSON(l.Observation) {
			f := l.Signals[at]
			if f.Own {
				continue
			}
			n++
			if slices.ContainsFunc(looks[:i], func(newer journal.LastLook) bool {
				return newer.ReceiverID == l.ReceiverID && newer.StartHz <= f.Hz && f.Hz < newer.StopHz
			}) {
				continue
			}
			one["measured_at"], one["observation_id"], one["receiver_id"], one["profile_id"] = journal.Stamp(l.EndedAt), l.ID, l.ReceiverID, recipe.ID
			all = append(all, found{f.Hz, l.ReceiverID, f.AboveDB, one})
		}
		looked = append(looked, object{
			"from_hz": l.StartHz, "to_hz": l.StopHz, "band": cmp.Or(bands.Plain(l.StartHz, l.StopHz), "many bands"), "at": journal.Stamp(l.EndedAt),
			"signals": n, "observation_id": l.ID, "receiver_id": l.ReceiverID, "profile_id": recipe.ID,
		})
	}
	slices.SortStableFunc(all, func(a, b found) int { return cmp.Compare(b.above, a.above) })
	kept := all[:0:0]
	for _, f := range all {
		if !slices.ContainsFunc(kept, func(k found) bool { return k.radio != f.radio && max(k.hz-f.hz, f.hz-k.hz) <= alike }) {
			kept = append(kept, f)
		}
	}
	all = kept
	list := []object{}
	for _, f := range all[:min(len(all), limit)] {
		list = append(list, f.show)
	}
	read, err := s.lastReadings(r.Context(), from, to)
	if err != nil {
		return nil, err
	}
	// One line for each kind, because a few strong stations fill the list of single signals.
	kinds, at := []object{}, map[any]object{}
	for _, f := range all {
		if k := at[f.show["title"]]; k != nil {
			k["signals"] = k["signals"].(int) + 1
			continue
		}
		k := object{"signals": 1}
		for _, name := range []string{"type", "title", "frequency_hz", "above_noise_db", "measured_at", "observation_id"} {
			k[name] = f.show[name]
		}
		kinds, at[f.show["title"]] = append(kinds, k), k
	}
	out := object{"from": journal.Stamp(from), "to": journal.Stamp(to), "kinds": kinds, "messages": read, "signals": list, "signals_total": len(all), "looked": looked}
	switch {
	case len(looks) == 0:
		out["summary"] = "Nobody looked in this time, so it is not known what was on the air."
	case len(all) == 0:
		out["summary"] = "Nothing stood out from the noise in the ranges that were looked at. That says nothing about other frequencies."
	default:
		f := list[0]
		many := "signals stand"
		if len(all) == 1 {
			many = "signal stands"
		}
		out["summary"] = fmt.Sprintf("%d %s out in the newest looks. The strongest is at %s MHz (%s), %.0f dB above the noise.",
			len(all), many, mhz((all[0].hz+5_000)/10_000*10_000), f["title"], all[0].above)
	}
	return out, nil
}

// lastReadings says for each kind of message who was heard when the station last listened for
// it, or that it did not. Senders of short messages rarely stand out in a scan.
func (s *Server) lastReadings(ctx context.Context, from, to int64) ([]object, error) {
	out := []object{}
	for _, kind := range bands.Readings {
		one := object{"kind": kind.Kind, "title": kind.Title, "state": "not_listened", "summary": "The station did not listen for " + kind.Many + " in this time, so it is not known whether any were there."}
		o, err := s.journal.LastReading(ctx, kind.Kind, from, to)
		if err != nil {
			return nil, err
		}
		if o != nil {
			n := o.Decoded.Count + o.Decoded.HeardOnce
			one["at"], one["observation_id"], one["senders"], one["listened_seconds"] = journal.Stamp(o.EndedAt), o.ID, n, (o.EndedAt-o.StartedAt+500)/1000
			one["state"], one["summary"] = "heard", fmt.Sprintf("Heard when the station last listened: %d %s.", n, kind.Many)
			if n == 0 {
				one["state"], one["summary"] = "none_heard", kind.None+" when the station last listened. That does not mean that none was there."
			}
		}
		out = append(out, one)
	}
	return out, nil
}

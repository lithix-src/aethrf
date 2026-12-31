package api

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/changes"
	"github.com/lithix-src/aetherrf/internal/coverage"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/highlights"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/same"
)

const (
	lately = 24 * time.Hour // How far back warnings, usual signals and outages go.
	moving = time.Hour      // How far back someone counts as near.

	good, attention, unknown = "good", "attention", "unknown"
)

// about is one line of the situation.
type about struct {
	topic, state, title, detail string
	at                          int64
	record                      string
	missing                     string // What is not known, for the summary.
}

type situation struct {
	now   int64
	items []about
}

// situation says how things are, from the records and the state of the station.
func (s *Server) situation(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	now, err := s.situationNow(r.Context())
	if err != nil {
		return nil, err
	}
	items := []object{}
	for _, one := range now.items {
		o := object{"topic": one.topic, "state": one.state, "title": one.title, "detail": one.detail}
		set(o, "observation_id", one.record)
		if one.at != 0 {
			o["at"] = journal.Stamp(one.at)
		}
		items = append(items, o)
	}
	return object{"as_of": journal.Stamp(now.now), "simulated": s.cfg.Mode == evidence.ModeSimulation, "summary": now.summary(), "items": items}, nil
}

func (s *Server) situationNow(ctx context.Context) (situation, error) {
	l := s.source.Live()
	out := situation{now: l.NowMS}
	for _, find := range []func(context.Context, Live) (about, error){s.warnings, s.usualSignals, s.movement, s.radios, s.outages} {
		one, err := find(ctx, l)
		if err != nil {
			return out, err
		}
		out.items = append(out.items, one)
	}
	return out, nil
}

// summary has what needs attention first, and says what is not known.
func (s situation) summary() string {
	var urgent, open []string
	for _, one := range s.items {
		switch one.state {
		case attention:
			urgent = append(urgent, one.title)
		case unknown:
			open = append(open, one.missing)
		}
	}
	text := "Nothing needs attention."
	if len(urgent) > 0 {
		text = strings.Join(urgent, ". ") + "."
	}
	if len(open) > 0 {
		text += " It is not known " + inWordsOf(open) + "."
	}
	return text
}

// warnings is what weather radio sent. One counts until the time that it names.
func (s *Server) warnings(ctx context.Context, l Live) (about, error) {
	out := about{topic: "warnings", state: unknown, title: "No word from weather radio", missing: "whether there is a warning",
		detail: "Nobody has listened to weather radio in the last 24 hours, so the station does not know of any warning."}
	found, err := s.journal.Warned(ctx, l.NowMS-lately.Milliseconds(), 20)
	if err != nil || len(found) == 0 {
		return out, err
	}
	out.state, out.title, out.at, out.missing = good, "No warning was heard", found[0].EndedAt, ""
	out.detail = "Weather radio sent none while the station listened. It hears one only while it listens."
	over := false
	for _, o := range found {
		for _, a := range slices.Backward(o.Alerts) {
			if a.Kind == string(same.Test) || a.Kind == string(same.Message) {
				if !over && a.Kind == string(same.Test) {
					out.detail = "Weather radio sent only a test while the station listened. It hears a warning only while it listens."
				}
				continue
			}
			until, err := time.Parse(time.RFC3339, a.Until)
			if err == nil && until.UnixMilli() <= l.NowMS {
				if !over {
					over = true
					out.detail = "The last message was " + a.Title + " " + areas(a) + ", and its time is over."
				}
				continue
			}
			out.state, out.title, out.at, out.record = attention, a.Title+" "+areas(a), o.EndedAt, o.ID
			out.detail = "Weather radio sent it, and it holds until the time in the record. The station only repeats it, so follow the official sources."
			if !a.Confirmed {
				out.detail = "It was not heard often enough to be sure, so the place or the kind may be wrong. Listen again, and follow the official sources."
			}
			return out, nil
		}
	}
	return out, nil
}

// usualSignals compares the newest scan of each duty with what is usual there.
func (s *Server) usualSignals(ctx context.Context, l Live) (about, error) {
	out := about{topic: "usual_signals", state: unknown, title: "Too early to say what is usual", missing: "whether the usual signals are there",
		detail: fmt.Sprintf("That takes a schedule that repeats a scan, and %d scans made alike.", changes.Enough)}
	scans, err := s.journal.LastScans(ctx, l.NowMS-lately.Milliseconds())
	if err != nil {
		return out, err
	}
	// A comparison reads many scans, and pages ask often. Records never change, so it stays true.
	key := strconv.FormatInt(l.MovedMS, 10) + " " // What is usual starts anew at another place.
	for _, o := range scans {
		key += o.ID + " "
	}
	s.usual.Lock()
	defer s.usual.Unlock()
	if s.usual.key == key && len(scans) > 0 {
		return s.usual.about, nil
	}
	if out, err = s.comparedScans(ctx, scans, out); err == nil {
		s.usual.key, s.usual.about = key, out
	}
	return out, err
}

// compared is the last answer about the usual signals.
type compared struct {
	sync.Mutex
	key   string
	about about
}

func (s *Server) comparedScans(ctx context.Context, scans []journal.Observation, out about) (about, error) {
	there := 0
	for _, o := range scans {
		c, err := s.compare(ctx, o.ID, "")
		if err != nil {
			return out, err
		}
		if c.state != "compared" {
			continue
		}
		if out.state == unknown {
			out.state, out.at, out.record, out.missing = good, o.EndedAt, o.ID, ""
		}
		there += c.report.Unchanged
		var gone []string
		for _, x := range c.report.Changes {
			switch x.Reason {
			case changes.MostSignalsChanged:
				out.state, out.at, out.record = attention, o.EndedAt, o.ID
				out.title, out.detail = "Most signals changed at once", inWords(x, len(c.scans))
				return out, nil
			case changes.MissingSignal:
				gone = append(gone, strings.TrimSuffix(highlights.Near(x.Hz, 25_000), " MHz")) // To 10 kHz.
				out.detail = inWords(x, len(c.scans))
			}
		}
		if len(gone) > 0 {
			out.state, out.at, out.record = attention, o.EndedAt, o.ID
			out.title = "The usual signal at " + gone[0] + " MHz is missing"
			if len(gone) > 1 {
				out.title = strconv.Itoa(len(gone)) + " usual signals are missing"
				out.detail = "They are at " + inWordsOf(gone[:min(len(gone), 5)]) + " MHz. A station that is off the air and one that no longer reaches the antenna look the same."
			}
			return out, nil
		}
	}
	if out.state == good {
		out.title = "The usual signals are there"
		out.detail = count(there, "signal is", "signals are") + " as before in the newest scan of each schedule."
	}
	return out, nil
}

// movement counts who was heard. Nobody heard is not the same as nobody near.
func (s *Server) movement(ctx context.Context, l Live) (about, error) {
	out := about{topic: "movement", state: unknown, title: "Nobody looked for aircraft or ships", missing: "who is moving nearby",
		detail: "Nobody has looked for either in the last hour, so the station does not know who is near."}
	_, looked, err := s.journal.Positions(ctx, []string{bands.ReadAircraft, bands.ReadShips}, l.NowMS-moving.Milliseconds(), l.NowMS+1)
	if err != nil {
		return out, err
	}
	var heard, not []string
	for _, k := range []struct{ kind, one, many string }{{bands.ReadAircraft, "aircraft", "aircraft"}, {bands.ReadShips, "ship", "ships"}} {
		of := looked[k.kind]
		if of.Records == 0 {
			not = append(not, k.many)
			continue
		}
		out.at = max(out.at, of.LastEnded)
		if of.Senders == 0 {
			heard = append(heard, "no "+k.many)
		} else {
			heard = append(heard, count(of.Senders, k.one, k.many))
		}
	}
	if len(heard) == 0 {
		return out, nil
	}
	text := inWordsOf(heard)
	out.state, out.title, out.missing = good, strings.ToUpper(text[:1])+text[1:]+" heard in the last hour", ""
	out.detail = "Someone may be near who was not heard."
	if len(not) > 0 {
		out.detail = "Nobody looked for " + not[0] + ". " + out.detail
	}
	return out, nil
}

// radios says whether every radio works, as far as its last use shows.
func (s *Server) radios(_ context.Context, l Live) (about, error) {
	out := about{topic: "receiver", state: good, title: "The receiver works", detail: "Its last scan worked."}
	if l.HeldSinceMS != 0 {
		out.state, out.at = attention, l.HeldSinceMS
		out.title, out.detail = "The emergency stop holds the receiver", "Nothing is received until an owner releases it."
		return out, nil
	}
	name := func(r Radio) string {
		if len(l.Radios) == 1 {
			return "The receiver"
		}
		return "The radio " + r.Name
	}
	for _, r := range l.Radios {
		switch r.State {
		case "error", "unavailable":
			out.state, out.at = attention, r.SinceMS
			out.title, out.detail = name(r)+" does not work", cmp.Or(r.Detail, strings.ReplaceAll(r.Reason, "_", " "))
			switch r.Reason {
			case evidence.ReasonDeviceNotFound, evidence.ReasonUSBDisconnected:
				out.title, out.detail = name(r)+" is not found on USB", "Check its cable, and that the USB port has power. The station keeps trying."
			}
			return out, nil
		case "unknown":
			out.state, out.missing = unknown, "whether the receiver works"
			out.title, out.detail = name(r)+" was not used yet", "Whether it works shows with the first scan since the station started."
		}
	}
	return out, nil
}

// outages names when the station was off. A power cut and a program that was ended look alike.
func (s *Server) outages(ctx context.Context, l Live) (about, error) {
	out := about{topic: "outages", state: good, title: "No outage in the last 24 hours", detail: "The station cannot measure its power supply. It only knows when it was off."}
	spans, err := s.journal.Coverage(ctx, l.NowMS-lately.Milliseconds(), l.NowMS, l.NowMS, "", "")
	if err != nil {
		return out, err
	}
	off := map[string]int64{}
	for _, sp := range spans {
		if sp.State == coverage.StationOffline {
			off[sp.Reason] += sp.To - sp.From
			out.at = sp.To
		}
	}
	for _, one := range []struct{ reason, state, title, detail string }{
		{journal.UncleanShutdown, attention, "The station went off without a shutdown for ", "Its computer may have lost power, or the program was ended."},
		{journal.TimeDiscontinuity, attention, "The station stood still for ", "Its computer may have slept, or its clock was changed."},
		{journal.PlannedShutdown, good, "The station was shut down for ", "Someone stopped it, and it is on again."},
	} {
		if ms := off[one.reason]; ms > 0 {
			out.state, out.title, out.detail = one.state, one.title+roughly(time.Duration(ms)*time.Millisecond), one.detail
			return out, nil
		}
	}
	out.at = 0
	return out, nil
}

// roughly is a time for a person who only wants to know how long.
func roughly(d time.Duration) string {
	switch {
	case d < 90*time.Second:
		return "about a minute"
	case d < 90*time.Minute:
		return fmt.Sprintf("%.0f minutes", d.Minutes())
	}
	return fmt.Sprintf("%.0f hours", d.Hours())
}

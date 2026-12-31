package api

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/same"
)

const (
	recently    = 7 * 24 * time.Hour
	mostChanges = 6
	mostWarned  = 3
	// shortStop is how long a shutdown may last without being worth a line: an update of the program.
	shortStop = 10 * time.Minute
)

// happened is one line about what happened lately.
type happened struct {
	topic, text string
	at          int64
}

// thisWeek sums up the last 7 days from records and events. It is made anew each time, so it is never out
// of date, and it names no cause that was not recorded.
func (s *Server) thisWeek(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	l := s.source.Live()
	since := l.NowMS - recently.Milliseconds()
	var all []happened
	for _, find := range []func(context.Context, Live, int64) ([]happened, error){s.offLately, s.faultsLately, s.heardLately, s.warnedLately, s.signalsLately, s.changedLately} {
		some, err := find(r.Context(), l, since)
		if err != nil {
			return nil, err
		}
		all = append(all, some...)
	}
	slices.SortStableFunc(all, func(a, b happened) int { return cmp.Compare(b.at, a.at) })
	items := []object{}
	for _, one := range all {
		items = append(items, object{"topic": one.topic, "text": one.text, "at": journal.Stamp(min(one.at, l.NowMS))})
	}
	return object{"as_of": journal.Stamp(l.NowMS), "from": journal.Stamp(since), "simulated": s.cfg.Mode == evidence.ModeSimulation, "items": items}, nil
}

// offLately has one line for each way in which the station went off.
func (s *Server) offLately(ctx context.Context, _ Live, since int64) (out []happened, err error) {
	events, err := s.journal.EventsOf(ctx, since, 200, "coverage.gap")
	if err != nil {
		return nil, err
	}
	for _, how := range []struct{ reason, text string }{
		{journal.UncleanShutdown, "The station was off for %s without a shutdown before."},
		{journal.TimeDiscontinuity, "The station stood still for %s, or its clock was changed."},
		{journal.PlannedShutdown, "The station was shut down for %s."},
	} {
		var newest happened
		var whole time.Duration
		times := 0
		for _, e := range events {
			var gap struct {
				Reason   string
				From, To time.Time
			}
			if err := json.Unmarshal(e.Data, &gap); err != nil {
				return nil, err
			}
			long := gap.To.Sub(gap.From)
			if gap.Reason != how.reason || how.reason == journal.PlannedShutdown && long < shortStop {
				continue
			}
			if times == 0 {
				newest = happened{"outage", fmt.Sprintf(how.text, roughly(long)), e.OccurredAt}
			}
			times++
			whole += long
		}
		if times > 1 {
			newest.text += fmt.Sprintf(" That happened %d times in these 7 days, %s in all.", times, roughly(whole))
		}
		if times > 0 {
			out = append(out, newest)
		}
	}
	return out, nil
}

// faultsLately has one line for each radio that did not work.
func (s *Server) faultsLately(ctx context.Context, l Live, since int64) (out []happened, err error) {
	events, err := s.journal.EventsOf(ctx, since, 500, "receiver.fault", "receiver.recovered")
	if err != nil {
		return nil, err
	}
	for _, r := range l.Radios {
		name := "The receiver"
		if len(l.Radios) > 1 {
			name = "The radio " + r.Name
		}
		var fault, recovered int64
		times, reason := 0, ""
		for _, e := range events {
			var of struct {
				Receiver string `json:"receiver_id"`
				Reason   string
			}
			if err := json.Unmarshal(e.Data, &of); err != nil {
				return nil, err
			}
			switch {
			case cmp.Or(of.Receiver, radios.Main) != r.ID: // Older ones name none.
			case e.Type == "receiver.recovered":
				recovered = max(recovered, e.OccurredAt)
			default:
				if times++; times == 1 {
					fault, reason = e.OccurredAt, of.Reason
				}
			}
		}
		broken := r.State == "error" || r.State == "unavailable"
		if times == 0 && !broken {
			continue
		}
		text, at := "", max(fault, recovered)
		switch {
		case times == 0:
			at = l.NowMS
			text = fmt.Sprintf("%s has not worked for more than 7 days: %s.", name, inPlainWords(r.Reason))
		case broken:
			text = fmt.Sprintf("%s stopped working: %s. It has not worked since.", name, inPlainWords(r.Reason))
		case recovered < fault && r.State == "unknown":
			text = fmt.Sprintf("%s stopped working: %s. It was not used since the station started again.", name, inPlainWords(reason))
		default:
			text = fmt.Sprintf("%s had stopped working: %s. It works again.", name, inPlainWords(reason))
		}
		if times > 1 {
			text += fmt.Sprintf(" It had %d faults in these 7 days.", times)
		}
		out = append(out, happened{"fault", text, at})
	}
	return out, nil
}

func inPlainWords(reason string) string { return strings.ReplaceAll(reason, "_", " ") }

// heardLately has one line for each kind of sender that someone looked for.
func (s *Server) heardLately(ctx context.Context, _ Live, since int64) (out []happened, err error) {
	for _, kind := range bands.Readings {
		h, err := s.journal.HeardSince(ctx, kind.Kind, since)
		if err != nil {
			return nil, err
		}
		looked := fmt.Sprintf("The station looked for %s %d times", kind.Many, h.Looks)
		if h.Looks == 1 {
			looked = "The station looked for " + kind.Many + " once"
		}
		switch {
		case h.Looks == 0:
		case h.With == 0:
			out = append(out, happened{"heard", looked + " and heard none. That does not mean that none was near.", h.LastLook})
		case h.Looks == 1:
			out = append(out, happened{"heard", fmt.Sprintf("%s and heard %d.", looked, h.Most), h.LastAt})
		default:
			out = append(out, happened{"heard", fmt.Sprintf("%s and heard some in %d of these looks, at most %d in one.", looked, h.With, h.Most), h.LastAt})
		}
	}
	return out, nil
}

// warnedLately has the newest warnings of weather radio, each once.
func (s *Server) warnedLately(ctx context.Context, l Live, since int64) (out []happened, err error) {
	found, err := s.journal.Warned(ctx, since, 50)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, o := range found {
		for _, a := range slices.Backward(o.Alerts) {
			if a.Kind == string(same.Test) || a.Kind == string(same.Message) || len(a.Areas) == 0 {
				continue
			}
			text := "Weather radio sent: " + a.Title + " " + areas(a) + "."
			if seen[text] || len(out) == mostWarned {
				continue
			}
			seen[text] = true
			if until, err := time.Parse(time.RFC3339, a.Until); err == nil && until.UnixMilli() <= l.NowMS {
				text += " Its time is over."
			}
			if !a.Confirmed {
				text += " It was not heard often enough to be sure."
			}
			out = append(out, happened{"warning", text, o.EndedAt})
		}
	}
	return out, nil
}

// signalsLately says what is missing of the usual signals, and nothing if all is as before.
func (s *Server) signalsLately(ctx context.Context, l Live, _ int64) ([]happened, error) {
	usual, err := s.usualSignals(ctx, l)
	if err != nil || usual.state != attention {
		return nil, err
	}
	return []happened{{"signals", usual.title + ". " + usual.detail, usual.at}}, nil
}

// changedLately has what someone changed about the radios and where they are.
func (s *Server) changedLately(ctx context.Context, _ Live, since int64) (out []happened, err error) {
	texts := map[string]string{
		"antenna.changed":           "The antenna was described as “%s”.",
		"station.moved":             "Someone said that the station is at another place now. What was usual before does not count there.",
		"receiver.registered":       "The radio “%s” was added or changed.",
		"receiver.removed":          "A radio was removed.",
		"receiver.expected_changed": "Another HackRF was accepted as the station’s own.",
		"device.registered":         "The remote “%s” was registered.",
		"station.held":              "Someone pressed the emergency stop.",
		"station.released":          "The emergency stop was released.",
	}
	kinds := make([]string, 0, len(texts))
	for kind := range texts {
		kinds = append(kinds, kind)
	}
	events, err := s.journal.EventsOf(ctx, since, 50, kinds...)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, e := range events {
		var of struct{ Name string }
		if err := json.Unmarshal(e.Data, &of); err != nil {
			return nil, err
		}
		text := texts[e.Type]
		if strings.Contains(text, "%s") {
			text = fmt.Sprintf(text, of.Name)
		}
		if !seen[text] && len(out) < mostChanges {
			seen[text] = true
			out = append(out, happened{"change", text, e.OccurredAt})
		}
	}
	return out, nil
}

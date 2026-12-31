package api

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/dashboard"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/visual"
)

// drawnBy is the visual that decides what fits a panel and whether there is anything to see.
var drawnBy = map[dashboard.Name]visual.Name{dashboard.Spectrum: visual.Spectrum, dashboard.Waterfall: visual.Waterfall, dashboard.Map: visual.Map}

// panel is one that the page draws.
type panel struct {
	dashboard.Panel
	what    string // For a sentence, such as “map of aircraft”.
	missing string // Why there is nothing to see. Empty if there is.
}

func (p panel) title() string { return strings.ToUpper(p.what[:1]) + p.what[1:] }

func (p panel) json() object {
	out := pointers(p.Panel)
	out["title"], out["ready"] = p.title(), p.missing == ""
	set(out, "missing", p.missing)
	return out
}

// pointers shows a panel as it was asked for.
func pointers(p dashboard.Panel) object {
	out := object{"panel": p.Panel}
	set(out, "frequency_hz", p.FrequencyHz)
	set(out, "from_hz", p.FromHz)
	set(out, "to_hz", p.ToHz)
	set(out, "observation_id", p.ObservationID)
	set(out, "baseline_id", p.BaselineID)
	set(out, "kind", p.Kind)
	set(out, "hours", p.Hours)
	set(out, "width", p.Width)
	set(out, "height", p.Height)
	if p.From != nil {
		out["from"], out["to"] = journal.Stamp(p.From.UnixMilli()), journal.Stamp(p.To.UnixMilli())
	}
	return out
}

// lookAt finds out what a panel shows. An error says why it cannot fit, or that a record is unknown.
func (s *Server) lookAt(ctx context.Context, p dashboard.Panel) (panel, error) {
	out := panel{Panel: p, what: "situation board"}
	var err error
	switch p.Panel {
	case dashboard.Situation:
	case dashboard.Tuner:
		out.what, out.missing, err = s.tuner(p.FrequencyHz)
	case dashboard.Context:
		out.what, out.missing, err = s.context(ctx, p)
	default:
		out.what, out.missing, err = s.drawn(ctx, p)
	}
	return out, err
}

// around names what a panel is about.
func around(p dashboard.Panel) string {
	switch {
	case p.FromHz > 0:
		return " of " + mhz(p.FromHz) + " to " + mhz(p.ToHz) + " MHz"
	case p.FrequencyHz > 0:
		return " around " + mhz(p.FrequencyHz) + " MHz"
	case p.ObservationID != "":
		return " of one record"
	}
	return " of the newest scan"
}

// tuner is for what can be played live. Whether anything arrives there, only listening shows.
func (s *Server) tuner(hz int64) (what, missing string, err error) {
	class, what := profile.BroadcastAudio, "player for "+mhz(hz)+" MHz ("+bands.At(hz).Title+")"
	if _, ok := bands.Channel(hz); !ok && !bands.Playable(hz) {
		c, ok := bands.TelevisionAt(hz)
		if !ok {
			kind := bands.At(hz)
			why := ""
			for _, k := range bands.Kinds {
				if k.Type == kind.Type {
					why = " " + k.Sound
				}
			}
			return "", "", invalid("live_tuner: %s MHz cannot be played. That is %s.%s", mhz(hz), kind.Title, why)
		}
		class, what = profile.BroadcastTV, "player for television channel "+strconv.Itoa(c.Number)
	}
	if !slices.Contains(s.source.Live().Classes(), class) {
		missing = "No radio of this station can receive that now. It takes the newest container of the station, and for television a HackRF."
	}
	return what, missing, nil
}

// context is for what changed and what lives at a frequency, in a band or in a record.
func (s *Server) context(ctx context.Context, p dashboard.Panel) (what, missing string, err error) {
	what = "changes and signals of the newest scan"
	switch {
	case p.FrequencyHz > 0:
		what = "changes and signals around " + mhz(p.FrequencyHz) + " MHz"
	case p.ObservationID != "":
		what = "changes and signals of one record"
	case p.FromHz > 0:
		what = "changes and signals from " + mhz(p.FromHz) + " to " + mhz(p.ToHz) + " MHz"
	}
	if p.ObservationID != "" {
		q := s.seeingFor(ctx, p)
		_, err := q.settle(p.ObservationID, "")
		return what, "", err
	}
	if p.Middle() > 0 { // What lives there comes from the band table, also if nobody looked.
		return what, "", nil
	}
	found, _, err := s.journal.Observations(ctx, journal.ObservationFilter{Spectrum: true}, journal.Page{Limit: 1})
	if err == nil && len(found) == 0 {
		missing = "Nothing was recorded yet."
	}
	return what, missing, err
}

func (s *Server) seeingFor(ctx context.Context, p dashboard.Panel) *seeing {
	q := &seeing{Server: s, ctx: ctx, now: s.source.Live().NowMS, asked: url.Values{}, hz: p.Middle(), kind: p.Kind, hours: p.Hours}
	if q.hours == 0 {
		q.hours = dashboard.DefaultHours
	}
	return q
}

// drawn is for what a visual shows too. That one decides.
func (s *Server) drawn(ctx context.Context, p dashboard.Panel) (what, missing string, err error) {
	switch p.Panel {
	case dashboard.Map:
		what = "map of " + map[string]string{"": "aircraft and ships", bands.ReadAircraft: "aircraft", bands.ReadShips: "ships"}[p.Kind]
	case dashboard.Waterfall:
		what = "waterfall" + around(p)
	default:
		what = "spectrum" + around(p)
	}
	q := s.seeingFor(ctx, p)
	if _, err := q.settle(p.ObservationID, drawnBy[p.Panel]); err != nil {
		return "", "", err
	}
	if p.BaselineID != "" {
		if _, err := s.journal.Observation(ctx, p.BaselineID); err != nil {
			return "", "", err
		}
	}
	if p.FromHz > 0 && q.o != nil && p.ObservationID != "" {
		if from, to := covers(*q.o, recipeOf(*q.o)); p.ToHz <= from || p.FromHz >= to {
			return "", "", invalid("this record does not cover %s to %s MHz", mhz(p.FromHz), mhz(p.ToHz))
		}
	}
	one, err := q.of(drawnBy[p.Panel])
	if err != nil {
		return "", "", err
	}
	missing, _ = one["missing"].(string)
	if p.Panel == dashboard.Waterfall && missing == "" && p.ObservationID == "" {
		missing, err = q.scansIn(p)
	}
	return what, missing, err
}

// scansIn says why a waterfall of some time is empty.
func (q *seeing) scansIn(p dashboard.Panel) (missing string, err error) {
	hz := q.hz
	if hz == 0 && q.o != nil {
		from, to := covers(*q.o, recipeOf(*q.o))
		hz = (from + to) / 2
	}
	from, to := p.Window(q.now)
	found, err := q.journal.LevelsOf(q.ctx, hz, from, to, "")
	if err != nil || len(found.Levels) > 0 {
		return "", err
	}
	when := lastHours(q.hours)
	if p.From != nil {
		when = "in that time"
	}
	return nobodyLooked("at " + mhz(hz) + " MHz " + when), nil
}

// later is lookAt for a view that was accepted before. What it points to may be gone since then.
func (s *Server) later(ctx context.Context, p dashboard.Panel) (panel, error) {
	out, err := s.lookAt(ctx, p)
	var refused *problem
	switch {
	case errors.Is(err, journal.ErrNotFound):
		return panel{Panel: p, what: strings.ReplaceAll(string(p.Panel), "_", " "), missing: "The record was removed by retention."}, nil
	case errors.As(err, &refused):
		return panel{Panel: p, what: strings.ReplaceAll(string(p.Panel), "_", " "), missing: refused.Detail}, nil
	}
	return out, err
}

// inSentences says what a view shows. It is also what the station speaks, so it is short and plain.
func (s *Server) inSentences(ctx context.Context, all []panel) (string, error) {
	var names, empty []string
	board, why := false, ""
	for _, p := range all {
		names = append(names, "the "+p.what)
		board = board || p.Panel.Panel == dashboard.Situation
		if p.missing != "" {
			empty, why = append(empty, "the "+p.what), p.missing
		}
	}
	text := "This is " + inWordsOf(names) + "."
	switch len(empty) {
	case 0:
	case 1:
		if len(all) > 1 {
			text += " " + strings.ToUpper(empty[0][:1]) + empty[0][1:] + " is empty."
		}
		text += " " + why
	default:
		first := inWordsOf(empty)
		text += " " + strings.ToUpper(first[:1]) + first[1:] + " are empty, because nothing was recorded for them."
	}
	if board {
		now, err := s.situationNow(ctx)
		if err != nil {
			return "", err
		}
		text += " " + now.summary()
	}
	if s.cfg.Mode == evidence.ModeSimulation {
		text += " Everything in it is made up by the simulated receiver."
	}
	return text, nil
}

// inWordsOf joins a few things for a sentence.
func inWordsOf(all []string) string {
	if len(all) < 2 {
		return strings.Join(all, "")
	}
	return strings.Join(all[:len(all)-1], ", ") + " and " + all[len(all)-1]
}

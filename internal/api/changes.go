package api

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strings"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/changes"
	"github.com/lithix-src/aetherrf/internal/coverage"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/highlights"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

func (s *Server) reading(ctx context.Context, id string) (journal.Observation, changes.Reading, error) {
	o, err := s.journal.Observation(ctx, id)
	if err != nil {
		return o, changes.Reading{}, err
	}
	power, err := s.journal.Spectrum(ctx, id)
	return o, readingOf(o, power), err
}

func readingOf(o journal.Observation, s evidence.Spectrum) changes.Reading {
	return changes.Reading{Spectrum: s, Signals: o.Signals, Gains: o.Gains, Serial: o.HardwareSerial, Sweeps: journal.Averaged(recipeOf(o), o.Sweeps)}
}

// comparison is what one record looks like next to others.
type comparison struct {
	state     string
	scans     []journal.Observation // The earlier ones that were made alike, oldest first.
	report    changes.Report
	now       journal.Observation
	reference string // The one record that was named, if any.
	swings    changes.Swings
}

// near names a signal of the record as finely as its bins allow, as its highlights do.
func (c comparison) near(hz int64) string {
	return highlights.Near(hz, recipeOf(c.now).Sweep.BinWidthHz)
}

// compare looks at a record next to what is usual, or next to the baseline if one is named.
func (s *Server) compare(ctx context.Context, id, baseline string) (c comparison, err error) {
	c.state, c.reference = "compared", baseline
	o, now, err := s.reading(ctx, id)
	if c.now = o; err != nil {
		return c, err
	}
	var was changes.Reading
	if baseline != "" {
		if _, was, err = s.reading(ctx, baseline); err != nil {
			return c, err
		}
		if _, ok := spectrum.Diff(now.Spectrum, was.Spectrum); !ok {
			return c, &problem{Status: http.StatusConflict, Code: "invalid_state", Detail: "the two observations have no frequencies in common"}
		}
	}
	scan := o.Capture == evidence.Scan && recipeOf(o).Sweep != nil
	var earlier []changes.Reading
	if scan {
		var power []evidence.Spectrum
		if c.scans, power, err = s.journal.Alike(ctx, o, now.Spectrum, s.source.Live().MovedMS, changes.Most); err != nil {
			return c, err
		}
		for i := range c.scans {
			earlier = append(earlier, readingOf(c.scans[i], power[i]))
		}
	}
	switch {
	case baseline != "":
		c.report = changes.With(now, was, earlier)
	case !scan:
		c.state = "not_comparable"
	case len(c.scans) < changes.Enough:
		c.state = "too_few_scans"
	default:
		c.report = changes.WithUsual(now, earlier)
		c.swings = changes.FindSwings(append(earlier, now))
	}
	return c, nil
}

func (s *Server) changes(r *http.Request) (any, error) {
	p := query(r, "baseline_id")
	if p.err != nil {
		return nil, p.err
	}
	c, err := s.compare(r.Context(), r.PathValue("observation_id"), p.values.Get("baseline_id"))
	if err != nil {
		return nil, err
	}
	with := object{"kind": "usual", "scans": len(c.scans), "scans_needed": changes.Enough}
	if n := len(c.scans); n > 0 {
		with["from"], with["to"] = journal.Stamp(c.scans[0].StartedAt), journal.Stamp(c.scans[n-1].EndedAt)
	}
	if c.reference != "" {
		with["kind"], with["observation_id"] = "observation", c.reference
	}
	items := []object{}
	for _, one := range c.report.Changes {
		item, err := s.changeJSON(r.Context(), one, c.now, c.scans, c.reference != "")
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	out := object{"observation_id": c.now.ID, "state": c.state, "compared_with": with, "unchanged_signals": c.report.Unchanged, "changes": items}
	switch c.state {
	case "not_comparable":
		out["summary"] = "A live view or a recording has no usual level to compare with. It can be compared with one other record."
	case "too_few_scans":
		out["summary"] = fmt.Sprintf("Too early to say what is usual here. That takes %d earlier scans with the same settings, and there are %d.", changes.Enough, len(c.scans))
	default:
		out["summary"] = sumUp(c.report, len(c.scans), c.reference != "")
	}
	return out, nil
}

func tenth(v float64) float64 { return math.Round(v*10) / 10 }

func (s *Server) changeJSON(ctx context.Context, c changes.Change, o journal.Observation, about []journal.Observation, one bool) (object, error) {
	out := object{
		"subject": c.Subject, "kind": c.Kind, "explained": c.Explained, "reason": c.Reason, "detail": inWords(c, len(about)),
		"level_db": tenth(c.LevelDB), "before_db": tenth(c.BeforeDB), "change_db": tenth(c.ChangeDB), "actions": actions(c),
	}
	if !one && c.Subject != changes.AllSignals {
		out["usual_low_db"], out["usual_high_db"] = tenth(c.Low), tenth(c.High)
	}
	if c.Subject != changes.Signal {
		return out, nil
	}
	t := bands.At(c.Hz).Type
	out["frequency_hz"], out["type"], out["title"], out["basis"] = c.Hz, t, t.Title(), basisBandPlan
	if len(about) == 0 {
		return out, nil
	}
	out["seen_in"] = c.SeenIn
	if c.Kind != changes.Appeared && c.Kind != changes.Disappeared {
		return out, nil
	}
	started := func(i int) journal.Observation {
		if i < len(about) {
			return about[i]
		}
		return o
	}
	first := started(c.Since)
	out["since"] = journal.Stamp(first.StartedAt)
	if c.Since == 0 {
		return out, nil
	}
	spans, err := s.journal.Coverage(ctx, started(c.Since-1).EndedAt, first.StartedAt, s.source.Live().NowMS, "", o.ReceiverID)
	if err != nil {
		return nil, err
	}
	from, to := int64(0), int64(0)
	for _, sp := range spans {
		switch sp.State {
		case coverage.StationOffline, coverage.HardwareFault, coverage.ReceiverUnavailable, coverage.NoRecord:
			if from == 0 {
				from = sp.From
			}
			to = sp.To
		case coverage.Observed, coverage.Simulation, coverage.Idle:
		}
	}
	if from != 0 {
		out["unwatched"] = object{"from": journal.Stamp(from), "to": journal.Stamp(to)}
	}
	return out, nil
}

// actions lists what is worth doing next.
func actions(c changes.Change) []string {
	switch c.Subject {
	case changes.AllSignals:
		return []string{"check_antenna", "scan_again"}
	case changes.Background:
		return []string{"scan_again", "watch_live", "check_antenna"}
	case changes.Signal:
	}
	out := []string{}
	if _, ok := bands.Channel(c.Hz); ok && c.Kind != changes.Disappeared {
		out = append(out, "listen")
	}
	if c.Explained {
		return append(out, "view_history")
	}
	return append(out, "scan_again", "view_history", "watch_live")
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

func sumUp(r changes.Report, scans int, one bool) string {
	known := 0
	for _, c := range r.Changes {
		if c.Explained {
			known++
		}
	}
	with := fmt.Sprintf("Compared with %d earlier scans", scans)
	if one {
		with = "Compared with that record"
	}
	var out []string
	if n := len(r.Changes) - known; n > 0 {
		out = append(out, count(n, "change the station cannot explain", "changes the station cannot explain"))
	}
	if known > 0 {
		out = append(out, count(known, "explained change", "explained changes"))
	}
	if len(out) == 0 {
		out = append(out, "nothing stands out")
	}
	text := with + ": " + strings.Join(out, " and ") + "."
	if r.Unchanged > 0 {
		text += " " + count(r.Unchanged, "signal is", "signals are") + " as before."
	}
	return text
}

// inWords gives the explanation, or says what is unusual. It never names a cause that the
// station did not record.
func inWords(c changes.Change, scans int) string {
	band := bands.At(c.Hz)
	louder := "stronger"
	if c.ChangeDB < 0 {
		louder = "weaker"
	}
	size := fmt.Sprintf("%.0f dB", math.Abs(c.ChangeDB))
	switch c.Reason {
	case changes.GainMismatch:
		return "The two used different gains, and that accounts for it."
	case changes.BinWidthMismatch:
		return "The two used different bin widths, so their levels cannot be compared directly."
	case changes.ReceiverMismatch:
		return "The two came from different receivers, so their levels cannot be compared directly."
	case changes.AllSignalsChanged:
		return "Most signals changed in the same way at the same time, so this is not about this one transmitter."
	case changes.ComesAndGoes:
		return fmt.Sprintf("This one comes and goes: it was there in %d of %d earlier scans.", c.SeenIn, scans)
	case changes.NormalForBand:
		return fmt.Sprintf("Normal for this band (%s): signals here are not always on the air, so one scan often misses them or catches a new one.", band.Title)
	case changes.NewSignal:
		switch {
		case scans == 0:
			return "It was not in the other record, and there are no earlier scans that show how it normally behaves."
		case c.SeenIn == scans:
			return fmt.Sprintf("It was not in the other record, but in all of the %d scans before this one.", scans)
		case band.Type == bands.Unknown:
			return "New, on a frequency that the band table does not know. The station cannot tell what it is."
		}
		return fmt.Sprintf("New. Signals in this band (%s) normally stay on the air or are not there at all, and earlier scans did not have this one.", band.Title)
	case changes.StaysOn:
		return fmt.Sprintf("Signals in this band (%s) normally come and go, but this new one was there in every scan since it was first seen.", band.Title)
	case changes.MissingSignal:
		switch {
		case scans == 0:
			return "It was in the other record, and there are no earlier scans that show how it normally behaves."
		case c.SeenIn == 0:
			return fmt.Sprintf("It was in the other record, but in none of the %d scans before this one.", scans)
		}
		return fmt.Sprintf("It is missing, although it was there in %d of %d earlier scans. A station that is off the air and one that no longer reaches the antenna look the same.", c.SeenIn, scans)
	case changes.UnusualLevel:
		if c.Low == 0 && c.High == 0 {
			return fmt.Sprintf("%s %s than in the other record. The settings do not account for it.", size, louder)
		}
		return fmt.Sprintf("%s %s than usual. In 8 of 10 earlier scans it was between %.0f and %.0f dB.", size, louder, c.Low, c.High)
	case changes.MostSignalsChanged:
		return fmt.Sprintf("Most signals became about %s %s at once. Separate transmitters rarely do that, so look at this side first: the antenna, its cable and where it stands.", size, louder)
	case changes.BackgroundChanged:
		return fmt.Sprintf("The noise between the signals is %s %s than usual. Weak signals are easier to miss when it is high. Scan again, and see whether something nearby was switched on or off.", size, louder)
	}
	return string(c.Reason)
}

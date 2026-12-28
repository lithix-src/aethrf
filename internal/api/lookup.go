package api

import (
	"cmp"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/changes"
	"github.com/lithix-src/aetherrf/internal/coverage"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/processing"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

const (
	mostPoints    = 200
	defaultPoints = 100
	mostHz        = 1_000_000_000_000
	levelsWindow  = 24 * time.Hour
)

// level is a level for an answer: null if there is none.
func level(db float64) any {
	if math.IsNaN(db) {
		return nil
	}
	return tenth(db)
}

func (s *Server) outline(r *http.Request) (any, error) {
	p := query(r, "from_hz", "to_hz", "points")
	from, to := p.integer("from_hz", 0, 0, mostHz), p.integer("to_hz", mostHz, 1, mostHz)
	points := p.integer("points", defaultPoints, 1, mostPoints)
	if from >= to {
		p.fail("from_hz must be below to_hz")
	}
	if p.err != nil {
		return nil, p.err
	}
	id := r.PathValue("observation_id")
	sp, err := s.journal.Spectrum(r.Context(), id)
	if err != nil {
		return nil, err
	}
	o, ok := spectrum.OutlineOf(sp, int64(from), int64(to), points)
	if !ok {
		end := sp.StartHz + int64(float64(len(sp.Data))*sp.BinWidthHz)
		return nil, invalid("the record has no bin in this range. It covers %s to %s MHz", mhz(sp.StartHz), mhz(end))
	}
	items := make([]object, 0, len(o.Points))
	for _, one := range o.Points {
		items = append(items, object{"from_hz": one.FromHz, "to_hz": one.ToHz, "low_db": level(one.Low), "middle_db": level(one.Middle), "high_db": level(one.High)})
	}
	out := object{
		"observation_id": id, "from_hz": o.Points[0].FromHz, "to_hz": o.Points[len(o.Points)-1].ToHz, "bin_width_hz": sp.BinWidthHz,
		"bins": o.Bins, "bins_without_data": o.Missing, "bins_per_point": o.PerPoint, "points": items,
	}
	if !math.IsNaN(o.Middle) {
		out["middle_db"] = tenth(o.Middle)
	}
	return out, nil
}

// frequencyIn reads the frequency in a path.
func frequencyIn(r *http.Request, p *params) int64 {
	hz, err := strconv.ParseInt(r.PathValue("frequency_hz"), 10, 64)
	if err != nil || hz < 0 || hz > mostHz {
		p.fail("frequency_hz must be a whole number from 0 to %d", int64(mostHz))
	}
	return hz
}

func (s *Server) levels(r *http.Request) (any, error) {
	p := query(r, "from", "to", "profile_id", "points")
	hz, recipe, points := frequencyIn(r, p), p.slug("profile_id"), p.integer("points", defaultPoints, 1, mostPoints)
	to := time.UnixMilli(s.source.Live().NowMS)
	if t := p.time("to", false); t != nil {
		to = *t
	}
	from := to.Add(-levelsWindow)
	if t := p.time("from", false); t != nil {
		from = *t
	}
	if p.err != nil {
		return nil, p.err
	}
	a, b := from.UnixMilli(), to.UnixMilli()
	if a >= b {
		return nil, invalid("from must be before to")
	}
	if to.Sub(from) > maxCoverageWindow {
		return nil, &problem{Status: http.StatusBadRequest, Code: "window_too_large", Detail: "the window may span at most 7 days"}
	}
	found, err := s.journal.LevelsOf(r.Context(), hz, a, b, recipe)
	if err != nil {
		return nil, err
	}
	spans, err := s.journal.Coverage(r.Context(), a, b, s.source.Live().NowMS, "", found.ReceiverID)
	if err != nil {
		return nil, err
	}
	blind := slices.DeleteFunc(spans, func(sp coverage.Span) bool {
		return sp.State == coverage.Observed || sp.State == coverage.Simulation || sp.State == coverage.Idle
	})
	gaps := []object{}
	for _, sp := range blind {
		g := object{"state": sp.State, "from": journal.Stamp(sp.From), "to": journal.Stamp(sp.To)}
		set(g, "reason", sp.Reason)
		gaps = append(gaps, g)
	}
	out := object{
		"frequency_hz": hz, "from": journal.Stamp(a), "to": journal.Stamp(b), "scans": len(found.Levels), "scans_left_out": found.LeftOut,
		"points": pointsOf(found.Levels, blind, points), "jumps": []object{}, "gaps": gaps,
	}
	if found.ProfileID != "" {
		out["profile_id"], out["bin_width_hz"], out["applied_gains"] = found.ProfileID, found.BinWidthHz, found.Gains
	}
	out["summary"] = "Nobody scanned " + mhz(hz) + " MHz in this time. That does not mean that nothing was there."
	if len(found.Levels) > 0 {
		text := sumUpLevels(out, hz, found.Levels, len(blind))
		if found.Unread {
			text += " Only the newest scans were read, because there are too many. Ask for a shorter time to see older ones."
		}
		out["summary"] = text
	}
	return out, nil
}

// sumUpLevels adds what the levels have in common, and says it in words.
func sumUpLevels(out object, hz int64, all []journal.Level, blind int) string {
	db := make([]float64, len(all))
	for i, l := range all {
		db[i] = l.DB
	}
	jumps := []object{}
	for _, j := range changes.JumpsIn(db) {
		at := all[j.At]
		jumps = append(jumps, object{"at": journal.Stamp(at.From), "from_db": tenth(j.FromDB), "to_db": tenth(j.ToDB), "observation_id": at.ObservationID})
	}
	latest := db[len(db)-1]
	slices.Sort(db)
	middle := spectrum.Quantile(db, 0.5)
	out["latest_db"], out["middle_db"], out["jumps"] = tenth(latest), tenth(middle), jumps
	text := []string{fmt.Sprintf("%s MHz in %s: %.0f dB in the newest one, and %.0f dB in the middle.", mhz(hz), count(len(all), "scan", "scans"), latest, middle)}
	if len(all) >= changes.Enough {
		low, high := spectrum.Quantile(db, 0.1), spectrum.Quantile(db, 0.9)
		out["usual_low_db"], out["usual_high_db"] = tenth(low), tenth(high)
		text = append(text, fmt.Sprintf("8 of 10 were between %.0f and %.0f dB.", low, high))
	}
	if n := len(jumps); n > 0 {
		text = append(text, fmt.Sprintf("The level jumped %s and stayed there. The station does not know why.", count(n, "time", "times")))
	}
	if blind > 0 {
		text = append(text, "The station could not look all the time. The gaps say when.")
	}
	return strings.Join(text, " ")
}

// pointsOf joins levels that lie close together in time into at most the given number of
// points. A point spans a gap only if there are more gaps than points.
func pointsOf(all []journal.Level, blind []coverage.Span, most int) []object {
	if len(all) == 0 {
		return []object{}
	}
	began, length := all[0].From, all[len(all)-1].From-all[0].From+1
	run := func(at int64) int { // How many gaps lie before.
		n, _ := slices.BinarySearchFunc(blind, at, func(sp coverage.Span, at int64) int { return cmp.Compare(sp.To, at+1) })
		return n
	}
	var groups [][]journal.Level
	split := func(slices int64, byGap bool) {
		groups = nil
		slice, gap := int64(-1), -1
		for _, l := range all {
			k, g := (l.From-began)*slices/length, 0
			if byGap {
				g = run(l.From)
			}
			if k != slice || g != gap {
				groups, slice, gap = append(groups, nil), k, g
			}
			groups[len(groups)-1] = append(groups[len(groups)-1], l)
		}
	}
	if len(all) <= most {
		for i := range all {
			groups = append(groups, all[i:i+1])
		}
	} else {
		for n := int64(most); n > 0; n /= 2 {
			if split(n, true); len(groups) <= most {
				break
			}
		}
		if len(groups) > most {
			split(int64(most), false)
		}
	}
	out := make([]object, 0, len(groups))
	for _, g := range groups {
		db := make([]float64, len(g))
		for i, l := range g {
			db[i] = l.DB
		}
		low, middle, high := spectrum.Range(db)
		last := g[len(g)-1]
		out = append(out, object{
			"from": journal.Stamp(g[0].From), "to": journal.Stamp(last.To), "scans": len(g), "observation_id": last.ObservationID,
			"low_db": tenth(low), "middle_db": tenth(middle), "high_db": tenth(high),
		})
	}
	return out
}

func (s *Server) processing(r *http.Request) (any, error) {
	p := query(r, "id")
	all := processing.All
	if p.values.Has("id") {
		one, ok := processing.Of(p.values.Get("id"))
		if !ok {
			p.fail("id must be a profile class that the station can run, or changes")
		}
		all = []processing.Process{one}
	}
	if p.err != nil {
		return nil, p.err
	}
	return object{"processes": all}, nil
}

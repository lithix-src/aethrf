package api

import (
	"net/http"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

func spectrumJSON(id string, s evidence.Spectrum) object {
	return object{
		"observation_id": id, "start_hz": s.StartHz, "bin_width_hz": s.BinWidthHz, "bin_count": len(s.Data),
		"encoding": evidence.EncodingQ8, "offset_db": s.OffsetDB, "scale_db": s.ScaleDB, "data": s.Data,
	}
}

func (s *Server) spectra(r *http.Request) (any, error) {
	p := query(r, "profile_id", "from", "to", "receiver_id", "limit", "page_token")
	f := journal.ObservationFilter{ReceiverID: p.slug("receiver_id"), From: p.time("from", false), To: p.time("to", false), ProfileID: p.slug("profile_id")}
	page := p.pageOf(p.integer("limit", 50, 1, 200))
	if f.ProfileID == "" {
		p.fail("profile_id is required")
	}
	if p.err != nil {
		return nil, p.err
	}
	found, more, err := s.journal.Spectra(r.Context(), f, page)
	if err != nil {
		return nil, err
	}
	items := []object{}
	for _, sp := range found {
		o := spectrumJSON(sp.ObservationID, sp.Spectrum)
		o["started_at"], o["ended_at"] = journal.Stamp(sp.StartedAt), journal.Stamp(sp.EndedAt)
		o["applied_gains"], o["config_source"], o["capture"] = sp.Gains, sp.ConfigSource, sp.Capture
		items = append(items, o)
	}
	out := object{"spectra": items}
	if more {
		out["next_page_token"] = pageToken(found[len(found)-1].Position)
	}
	return out, nil
}

func (s *Server) diff(r *http.Request) (any, error) {
	p := query(r, "baseline_id")
	if p.values.Get("baseline_id") == "" {
		p.fail("baseline_id is required")
	}
	if p.err != nil {
		return nil, p.err
	}
	ids := [2]string{r.PathValue("observation_id"), p.values.Get("baseline_id")}
	var about [2]journal.Observation
	var power [2]evidence.Spectrum
	for i, id := range ids {
		var err error
		if about[i], err = s.journal.Observation(r.Context(), id); err != nil {
			return nil, err
		}
		if power[i], err = s.journal.Spectrum(r.Context(), id); err != nil {
			return nil, err
		}
	}
	d, ok := spectrum.Diff(power[0], power[1])
	if !ok {
		return nil, &problem{Status: http.StatusConflict, Code: "invalid_state", Detail: "the two observations have no frequencies in common"}
	}
	warnings := []string{}
	for _, w := range []struct {
		differs bool
		name    string
	}{
		{about[0].Gains != about[1].Gains, "gain_mismatch"},
		{d.WidthDiffers, "bin_width_mismatch"},
		{d.RangeDiffers, "range_mismatch"},
		{about[0].ConfigSource != about[1].ConfigSource, "config_source_mismatch"},
		{about[0].HardwareSerial != about[1].HardwareSerial, "receiver_mismatch"},
	} {
		if w.differs {
			warnings = append(warnings, w.name)
		}
	}
	return object{
		"observation_id": ids[0], "baseline_id": ids[1], "start_hz": d.StartHz, "bin_width_hz": d.BinWidthHz,
		"delta_db": d.Delta, "warnings": warnings,
	}, nil
}

// usualVideo is about how many bytes a second of recorded television takes.
const usualVideo = 400_000

func (s *Server) estimate(r *http.Request) (any, error) {
	p, live := query(r, "bin_width_hz", "from_hz", "to_hz", "receiver_id"), s.source.Live()
	named := p.radio(live)
	settings := profile.Overrides{BinWidthHz: int64(p.integer("bin_width_hz", 0, 10_000, 1_000_000))}
	from, to := p.integer("from_hz", 0, profile.MinHz, profile.MaxHz), p.integer("to_hz", 0, profile.MinHz, profile.MaxHz)
	if (from == 0) != (to == 0) {
		p.fail("from_hz and to_hz go together")
	}
	if from != 0 {
		settings.Range = &profile.Range{FromHz: int64(from), ToHz: int64(to)}
	}
	if p.err != nil {
		return nil, p.err
	}
	id := r.PathValue("profile_id")
	own, ok := s.profile(id)
	if !ok {
		return nil, journal.ErrNotFound
	}
	recipe, err := own.With(settings)
	if err != nil {
		return nil, invalid("%v", err)
	}
	radio, _ := live.Radio(named)
	if named == "" {
		radio = live.next(recipe)
	}
	var takes time.Duration
	out := object{}
	if seconds := recipe.Seconds(); seconds > 0 {
		takes = time.Duration(seconds)*time.Second + spectrum.Overhead
		switch {
		case recipe.Audio != nil:
			out["audio_bytes"] = seconds * evidence.AudioRateHz * 2
		case recipe.TV != nil:
			out["video_bytes"] = seconds * usualVideo
		}
	} else {
		plan := spectrum.PlanSweep(*recipe.Sweep)
		if radio.Kind == radios.RTLSDR {
			plan = spectrum.PlanTuner(*recipe.Sweep)
		}
		takes = plan.Duration
		out["sweeps"], out["bin_width_hz"], out["bin_count"], out["spectrum_bytes"] = recipe.Sweep.Sweeps, plan.BinWidthHz, plan.Bins, plan.Bins
	}
	last, err := s.journal.LastRun(r.Context(), recipe, radio.Kind)
	if err != nil {
		return nil, err
	}
	basis := "modelled"
	if last > 0 {
		takes, basis = last, "measured"
	}
	out["receiver_id"], out["profile_id"], out["duration_ms"], out["duration_basis"] = radio.ID, id, takes.Milliseconds(), basis
	out["max_duration_ms"] = recipe.MaxDuration.Milliseconds()
	out["receiver_busy"] = radio.busy() || live.HeldSinceMS != 0
	duties, err := s.journal.Duties(r.Context())
	if err != nil {
		return nil, err
	}
	if next := s.firstDue(live, duties, radio.ID); next != nil {
		// A duty that is already waiting starts when the receiver is free.
		due := max(next.NextDueAt, live.NowMS)
		out["next_duty"] = object{
			"duty_id": next.ID, "due_at": journal.Stamp(next.NextDueAt),
			"delayed_by_ms": max(0, live.NowMS+takes.Milliseconds()-due),
		}
	}
	return out, nil
}

// profile finds a recipe, whether the config file or the API defined it.
func (s *Server) profile(id string) (profile.Profile, bool) {
	for _, p := range slices.Concat(s.cfg.Profiles, s.source.Live().Recipes) {
		if p.ID == id {
			return p, true
		}
	}
	return finder.Recipe(id)
}

// firstDue finds the next duty that uses this radio.
func (s *Server) firstDue(l Live, duties []journal.Duty, radioID string) *journal.Duty {
	var first *journal.Duty
	for i, d := range duties {
		uses := d.ReceiverID
		if uses == "" {
			p, _ := s.profile(d.ProfileID)
			uses = l.stays(p).ID
		}
		if uses == radioID && d.State == "active" && (first == nil || d.NextDueAt < first.NextDueAt) {
			first = &duties[i]
		}
	}
	return first
}

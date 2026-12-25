package api

import (
	"net/http"
	"slices"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

func spectrumJSON(id string, s evidence.Spectrum) object {
	return object{
		"observation_id": id, "start_hz": s.StartHz, "bin_width_hz": s.BinWidthHz, "bin_count": len(s.Data),
		"encoding": evidence.EncodingQ8, "offset_db": s.OffsetDB, "scale_db": s.ScaleDB, "data": s.Data,
	}
}

func (s *Server) spectra(r *http.Request) (any, error) {
	p := query(r, "profile_id", "from", "to", "limit", "page_token")
	f := journal.ObservationFilter{From: p.time("from", false), To: p.time("to", false), ProfileID: p.slug("profile_id")}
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
		o["applied_gains"], o["config_source"] = sp.Gains, sp.ConfigSource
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

func (s *Server) estimate(r *http.Request) (any, error) {
	p := query(r, "bin_width_hz")
	width := p.integer("bin_width_hz", 0, 10_000, 1_000_000)
	if p.err != nil {
		return nil, p.err
	}
	id := r.PathValue("profile_id")
	own, ok := s.profile(id)
	if !ok {
		return nil, journal.ErrNotFound
	}
	recipe, err := own.With(profile.Overrides{BinWidthHz: int64(width)})
	if err != nil {
		return nil, invalid("%v", err)
	}
	plan, basis := spectrum.PlanSweep(*recipe.Sweep), "modelled"
	last, err := s.journal.LastRun(r.Context(), id, *recipe.Sweep)
	if err != nil {
		return nil, err
	}
	if last > 0 {
		plan.Duration, basis = last, "measured"
	}
	live := s.source.Live()
	out := object{
		"profile_id": id, "duration_ms": plan.Duration.Milliseconds(), "duration_basis": basis,
		"max_duration_ms": recipe.MaxDuration.Milliseconds(), "sweeps": recipe.Sweep.Sweeps,
		"bin_width_hz": plan.BinWidthHz, "bin_count": plan.Bins, "spectrum_bytes": plan.Bins,
		"receiver_busy": live.Receiver.ActiveJobID != "" || live.HeldSinceMS != 0,
	}
	duties, err := s.journal.Duties(r.Context())
	if err != nil {
		return nil, err
	}
	if next := firstDue(duties); next != nil {
		// A duty that is already waiting starts when the receiver is free.
		due := max(next.NextDueAt, live.NowMS)
		out["next_duty"] = object{
			"duty_id": next.ID, "due_at": journal.Stamp(next.NextDueAt),
			"delayed_by_ms": max(0, live.NowMS+plan.Duration.Milliseconds()-due),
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
	return profile.Profile{}, false
}

func firstDue(duties []journal.Duty) *journal.Duty {
	var first *journal.Duty
	for i, d := range duties {
		if d.State == "active" && (first == nil || d.NextDueAt < first.NextDueAt) {
			first = &duties[i]
		}
	}
	return first
}

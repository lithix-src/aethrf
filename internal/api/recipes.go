package api

import (
	"math"
	"net/http"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// listedProfile adds who owns a recipe to the contract's Profile.
type listedProfile struct {
	profile.Listed
	Source string `json:"source"`
}

func listed(p profile.Profile, source string) listedProfile {
	return listedProfile{p.Listed(), source}
}

// allProfiles returns the config's profiles, then the custom ones.
func (s *Server) allProfiles() []listedProfile {
	out := []listedProfile{}
	for _, p := range s.cfg.Profiles {
		out = append(out, listed(p, "config"))
	}
	for _, p := range s.source.Live().Recipes {
		out = append(out, listed(p, "api"))
	}
	return out
}

func (s *Server) everyProfile() []string {
	ids := []string{}
	for _, p := range s.allProfiles() {
		ids = append(ids, p.ID)
	}
	return ids
}

func (o operations) putProfile(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Title       *string        `json:"title"`
		Class       *profile.Class `json:"class"`
		MaxDuration *float64       `json:"max_duration_seconds"`
		Sweep       *struct {
			StartHz    *int64     `json:"start_hz"`
			StopHz     *int64     `json:"stop_hz"`
			BinWidthHz *int64     `json:"bin_width_hz"`
			Sweeps     *int       `json:"sweeps"`
			Gains      *gainsBody `json:"gains"`
		} `json:"spectrum_sweep"`
		Audio *struct {
			FrequencyHz *int64     `json:"frequency_hz"`
			Seconds     *int       `json:"seconds"`
			Gains       *gainsBody `json:"gains"`
		} `json:"broadcast_audio"`
		ADSB *struct {
			Seconds *int       `json:"seconds"`
			Gains   *gainsBody `json:"gains"`
		} `json:"aviation_adsb"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f, id := &fields{}, r.PathValue("profile_id")
	f.check(profile.ValidSlug(id), "profile_id must be a lowercase slug")
	seconds := given(f, "max_duration_seconds", b.MaxDuration)
	f.check(seconds >= 1 && seconds <= 3600, "max_duration_seconds must be 1 to 3600")
	recipe := profile.Profile{
		ID: id, Title: f.label("title", b.Title), Class: given(f, "class", b.Class),
		MaxDuration: time.Duration(math.Round(seconds*1000)) * time.Millisecond,
	}
	switch recipe.Class {
	case profile.SpectrumSweep:
		f.check(b.Sweep != nil && b.Sweep.Gains != nil && b.Audio == nil && b.ADSB == nil, "spectrum_sweep with its gains, and no other settings, is required")
	case profile.BroadcastAudio:
		f.check(b.Audio != nil && b.Audio.Gains != nil && b.Sweep == nil && b.ADSB == nil, "broadcast_audio with its gains, and no other settings, is required")
	case profile.AviationADSB:
		f.check(b.ADSB != nil && b.ADSB.Gains != nil && b.Sweep == nil && b.Audio == nil, "aviation_adsb with its gains, and no other settings, is required")
	default:
		f.check(false, "class must be %s, %s or %s", profile.SpectrumSweep, profile.BroadcastAudio, profile.AviationADSB)
	}
	if f.err == nil && b.ADSB != nil {
		recipe.ADSB = &profile.Decode{Seconds: given(f, "seconds", b.ADSB.Seconds), Gains: *f.gains(b.ADSB.Gains)}
	}
	if f.err == nil && b.Audio != nil {
		recipe.Audio = &profile.Audio{
			FrequencyHz: given(f, "frequency_hz", b.Audio.FrequencyHz), Seconds: given(f, "seconds", b.Audio.Seconds), Gains: *f.gains(b.Audio.Gains),
		}
	}
	if f.err == nil && b.Sweep != nil {
		recipe.Sweep = &profile.Sweep{
			StartHz: given(f, "start_hz", b.Sweep.StartHz), StopHz: given(f, "stop_hz", b.Sweep.StopHz),
			BinWidthHz: given(f, "bin_width_hz", b.Sweep.BinWidthHz), Sweeps: given(f, "sweeps", b.Sweep.Sweeps),
			Gains: *f.gains(b.Sweep.Gains),
		}
	}
	if f.err != nil {
		return nil, f.err
	}
	if err := o.control.PutProfile(r.Context(), p, recipe); err != nil {
		return nil, err
	}
	return listed(recipe, "api"), nil
}

func (o operations) deleteProfile(r *http.Request, p authority.Principal) (any, error) {
	if err := o.control.RemoveProfile(r.Context(), p, r.PathValue("profile_id")); err != nil {
		return nil, err
	}
	return &reply{status: http.StatusNoContent}, nil
}

func uiJSON(ui config.UI) object { return object{"advanced_rf_controls": ui.AdvancedRFControls} }

func (o operations) putUI(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Advanced *bool `json:"advanced_rf_controls"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	ui := config.UI{AdvancedRFControls: given(f, "advanced_rf_controls", b.Advanced)}
	if f.err != nil {
		return nil, f.err
	}
	if err := o.control.SetUI(r.Context(), p, ui); err != nil {
		return nil, err
	}
	return uiJSON(ui), nil
}

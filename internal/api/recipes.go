package api

import (
	"cmp"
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
		TV *struct {
			FrequencyHz *int64 `json:"frequency_hz"`
			Program     *int64 `json:"program"`
			readingBody
		} `json:"broadcast_tv"`
		SSTV *struct {
			FrequencyHz *int64 `json:"frequency_hz"`
			readingBody
		} `json:"iss_sstv"`
		ADSB *readingBody `json:"aviation_adsb"`
		AIS  *readingBody `json:"maritime_ais"`
		ISM  *struct {
			FrequencyHz *int64 `json:"frequency_hz"`
			readingBody
		} `json:"ism_sensors"`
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
	own := map[profile.Class]bool{ // Whether the settings of the class are there, and whole.
		profile.SpectrumSweep: b.Sweep != nil && b.Sweep.Gains != nil, profile.BroadcastAudio: b.Audio != nil && b.Audio.Gains != nil,
		profile.BroadcastTV: b.TV != nil && b.TV.Gains != nil, profile.AviationADSB: b.ADSB != nil && b.ADSB.Gains != nil, profile.MaritimeAIS: b.AIS != nil && b.AIS.Gains != nil,
		profile.ISMSensors: b.ISM != nil && b.ISM.Gains != nil, profile.ISSPictures: b.SSTV != nil && b.SSTV.Gains != nil,
	}
	whole, known := own[recipe.Class]
	f.check(known, "class must be %s, %s, %s, %s, %s, %s or %s", profile.SpectrumSweep, profile.BroadcastAudio, profile.BroadcastTV, profile.ISSPictures, profile.AviationADSB, profile.MaritimeAIS, profile.ISMSensors)
	groups := 0
	for _, there := range []bool{b.Sweep != nil, b.Audio != nil, b.TV != nil, b.SSTV != nil, b.ADSB != nil, b.AIS != nil, b.ISM != nil} {
		if there {
			groups++
		}
	}
	f.check(whole && groups == 1, "%s with its gains, and no other settings, is required", recipe.Class)
	if f.err == nil {
		recipe.ADSB, recipe.AIS = b.ADSB.settings(f), b.AIS.settings(f)
	}
	if f.err == nil && b.ISM != nil {
		recipe.ISM = b.ISM.settings(f)
		recipe.ISM.FrequencyHz = given(f, "frequency_hz", b.ISM.FrequencyHz)
	}
	if f.err == nil && b.SSTV != nil {
		recipe.SSTV = b.SSTV.settings(f)
		recipe.SSTV.FrequencyHz = given(f, "frequency_hz", b.SSTV.FrequencyHz)
	}
	if f.err == nil && b.TV != nil {
		d := b.TV.settings(f)
		tv := profile.TV{FrequencyHz: given(f, "frequency_hz", b.TV.FrequencyHz), Seconds: d.Seconds, Gains: d.Gains}
		if b.TV.Program != nil {
			tv.Program = int(f.integer("program", b.TV.Program, 1, 65535))
		}
		recipe.TV = tv.Centered()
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

func uiJSON(ui config.UI) object {
	out := object{"advanced_rf_controls": ui.AdvancedRFControls, "agent_looks_live": !ui.AgentStaysOff, "agent_name": ui.Agent()}
	if v := ui.AgentVoice; v.Voice != "" {
		out["agent_voice"] = object{"voice": v.Voice, "speed": cmp.Or(v.Speed, 100), "pitch": cmp.Or(v.Pitch, 100)}
	}
	return out
}

func (o operations) putUI(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Advanced *bool   `json:"advanced_rf_controls"`
		Looks    *bool   `json:"agent_looks_live"`
		Name     *string `json:"agent_name"`
		Voice    *struct {
			Voice *string `json:"voice"`
			Speed *int64  `json:"speed"`
			Pitch *int64  `json:"pitch"`
		} `json:"agent_voice"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	ui := o.source.Live().UI
	ui.AdvancedRFControls = given(f, "advanced_rf_controls", b.Advanced)
	if b.Looks != nil {
		ui.AgentStaysOff = !*b.Looks
	}
	if b.Name != nil {
		ui.AgentName = *b.Name
		f.name(ui.AgentName)
	}
	if b.Voice != nil {
		ui.AgentVoice = config.AgentVoice{
			Voice: f.slug("voice", b.Voice.Voice),
			Speed: int(f.integer("speed", b.Voice.Speed, config.MinSpeed, config.MaxSpeed)),
			Pitch: int(f.integer("pitch", b.Voice.Pitch, config.MinPitch, config.MaxPitch)),
		}
	}
	if f.err != nil {
		return nil, f.err
	}
	if err := o.control.SetUI(r.Context(), p, ui); err != nil {
		return nil, err
	}
	return uiJSON(ui), nil
}

// readingBody holds the settings of a recipe that reads messages.
type readingBody struct {
	Seconds *int       `json:"seconds"`
	Gains   *gainsBody `json:"gains"`
}

func (b *readingBody) settings(f *fields) *profile.Decode {
	if b == nil {
		return nil
	}
	return &profile.Decode{Seconds: given(f, "seconds", b.Seconds), Gains: *f.gains(b.Gains)}
}

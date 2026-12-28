package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
)

// HackRF One and contract limits for spectrum_sweep.
const (
	megahertz     = 1_000_000
	MinHz         = 1 * megahertz
	MaxHz         = 6000 * megahertz
	MinBinWidthHz = 10_000
	MaxBinWidthHz = 1_000_000
	maxSweeps     = 1000
	maxLNAGainDB  = 40
	lnaStepDB     = 8
	maxVGAGainDB  = 62
	vgaStepDB     = 2
)

// Limits for reading messages. A ship at anchor sends every 3 minutes, and many sensors once a minute, so there it may take longer.
const (
	minDecodeSeconds   = 5
	maxAircraftSeconds = 300
	maxShipSeconds     = 600
	maxDeviceSeconds   = 600
	maxPictureSeconds  = 900 // The space station passes for about 10 minutes.
)

// Limits for broadcast_audio and broadcast_tv.
const (
	minAudioSeconds = 5
	maxAudioSeconds = 120
	// TuningTime is what finding the radio and tuning it may take on top of the recording.
	TuningTime = 10 * time.Second
)

var slug = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,62}$`)

// ValidSlug reports whether s is a legal station, profile or duty ID.
func ValidSlug(s string) bool { return slug.MatchString(s) }

// Validate reports every way the profile breaks the hardware or contract limits.
func (p Profile) Validate() error {
	var errs []error
	if !ValidSlug(p.ID) {
		errs = append(errs, fmt.Errorf("id %q must match %s", p.ID, slug))
	}
	if p.MaxDuration <= 0 {
		errs = append(errs, errors.New("max_duration must be positive"))
	}
	switch p.Class {
	case SpectrumSweep:
		if p.Sweep == nil {
			errs = append(errs, errors.New("spectrum_sweep parameters are missing"))
		} else {
			errs = append(errs, p.Sweep.validate()...)
		}
	case BroadcastAudio:
		if p.Audio == nil {
			errs = append(errs, errors.New("broadcast_audio parameters are missing"))
		} else {
			errs = append(errs, p.Audio.validate(p.MaxDuration)...)
		}
	case BroadcastTV:
		if p.TV == nil {
			errs = append(errs, errors.New("broadcast_tv parameters are missing"))
		} else {
			errs = append(errs, p.TV.validate(p.MaxDuration)...)
		}
	case ISSPictures:
		if p.SSTV == nil {
			errs = append(errs, errors.New("iss_sstv parameters are missing"))
		} else {
			errs = append(errs, p.SSTV.validate(maxPictureSeconds, p.MaxDuration)...)
			if !slices.Contains(bands.PicturesHz, p.SSTV.FrequencyHz) {
				errs = append(errs, fmt.Errorf("frequency_hz %d is not one of %v, where the space station sends pictures. The station opens no other amateur radio", p.SSTV.FrequencyHz, bands.PicturesHz))
			}
		}
	case AviationADSB:
		if p.ADSB == nil {
			errs = append(errs, errors.New("aviation_adsb parameters are missing"))
		} else {
			errs = append(errs, p.ADSB.validate(maxAircraftSeconds, p.MaxDuration)...)
		}
	case MaritimeAIS:
		if p.AIS == nil {
			errs = append(errs, errors.New("maritime_ais parameters are missing"))
		} else {
			errs = append(errs, p.AIS.validate(maxShipSeconds, p.MaxDuration)...)
		}
	case ISMSensors:
		if p.ISM == nil {
			errs = append(errs, errors.New("ism_sensors parameters are missing"))
		} else {
			errs = append(errs, p.ISM.validate(maxDeviceSeconds, p.MaxDuration)...)
			if !slices.Contains(bands.DevicesHz, p.ISM.FrequencyHz) {
				errs = append(errs, fmt.Errorf("frequency_hz %d is not one of %v", p.ISM.FrequencyHz, bands.DevicesHz))
			}
		}
	case NarrowbandIQ:
		errs = append(errs, fmt.Errorf("class %s has no adapter in this version", p.Class))
	default:
		errs = append(errs, fmt.Errorf("unknown class %q", p.Class))
	}
	if p.Sweep != nil && p.Class != SpectrumSweep || p.Audio != nil && p.Class != BroadcastAudio || p.TV != nil && p.Class != BroadcastTV || p.SSTV != nil && p.Class != ISSPictures || p.ADSB != nil && p.Class != AviationADSB || p.AIS != nil && p.Class != MaritimeAIS || p.ISM != nil && p.Class != ISMSensors {
		errs = append(errs, fmt.Errorf("class %s has parameters of another class", p.Class))
	}
	return errors.Join(errs...)
}

func (d Decode) validate(most int, limit time.Duration) []error {
	var errs []error
	if d.Seconds < minDecodeSeconds || d.Seconds > most {
		errs = append(errs, fmt.Errorf("seconds %d is outside %d to %d", d.Seconds, minDecodeSeconds, most))
	} else if need := time.Duration(d.Seconds)*time.Second + TuningTime; limit < need {
		errs = append(errs, fmt.Errorf("max_duration %v is too short to receive for %d seconds; it must be at least %v", limit, d.Seconds, need))
	}
	return append(errs, d.Gains.Validate()...)
}

func (a Audio) validate(limit time.Duration) []error {
	var errs []error
	if !bands.Playable(a.FrequencyHz) {
		errs = append(errs, fmt.Errorf("frequency_hz %d is not an FM broadcast channel (87.5 to 107.9 MHz in steps of 100 kHz) or a NOAA weather channel "+
			"(162.400 to 162.550 MHz in steps of 25 kHz). The station turns nothing else into sound", a.FrequencyHz))
	}
	if a.Seconds < minAudioSeconds || a.Seconds > maxAudioSeconds {
		errs = append(errs, fmt.Errorf("seconds %d is outside %d to %d", a.Seconds, minAudioSeconds, maxAudioSeconds))
	} else if need := time.Duration(a.Seconds)*time.Second + TuningTime; limit < need {
		errs = append(errs, fmt.Errorf("max_duration %v is too short for %d seconds of sound; it must be at least %v", limit, a.Seconds, need))
	}
	return append(errs, a.Gains.Validate()...)
}

func (t TV) validate(limit time.Duration) []error {
	var errs []error
	if c, ok := bands.TelevisionAt(t.FrequencyHz); !ok || c.MiddleHz != t.FrequencyHz {
		errs = append(errs, fmt.Errorf("frequency_hz %d is not in a television channel from 2 to 36 (54 to 72, 76 to 88, 174 to 216 and 470 to 608 MHz). "+
			"The station turns nothing else into video", t.FrequencyHz))
	}
	if t.Program < 0 || t.Program > 65535 {
		errs = append(errs, fmt.Errorf("program %d is outside 1 to 65535", t.Program))
	}
	if t.Seconds < minAudioSeconds || t.Seconds > maxAudioSeconds {
		errs = append(errs, fmt.Errorf("seconds %d is outside %d to %d", t.Seconds, minAudioSeconds, maxAudioSeconds))
	} else if need := time.Duration(t.Seconds)*time.Second + TuningTime; limit < need {
		errs = append(errs, fmt.Errorf("max_duration %v is too short for %d seconds of television; it must be at least %v", limit, t.Seconds, need))
	}
	return append(errs, t.Gains.Validate()...)
}

// Centered returns t with the middle of the channel, if its frequency is in one.
func (t TV) Centered() *TV {
	if c, ok := bands.TelevisionAt(t.FrequencyHz); ok {
		t.FrequencyHz = c.MiddleHz
	}
	return &t
}

func (s Sweep) validate() []error {
	var errs []error
	check := func(ok bool, format string, args ...any) {
		if !ok {
			errs = append(errs, fmt.Errorf(format, args...))
		}
	}
	check(s.StartHz >= MinHz && s.StartHz <= MaxHz, "start_hz %d is outside %d to %d", s.StartHz, MinHz, MaxHz)
	check(s.StopHz >= MinHz && s.StopHz <= MaxHz, "stop_hz %d is outside %d to %d", s.StopHz, MinHz, MaxHz)
	check(s.StartHz < s.StopHz, "start_hz %d must be below stop_hz %d", s.StartHz, s.StopHz)
	check(s.StartHz%megahertz == 0 && s.StopHz%megahertz == 0, "start_hz and stop_hz must be whole MHz")
	check(s.BinWidthHz >= MinBinWidthHz && s.BinWidthHz <= MaxBinWidthHz,
		"bin_width_hz %d is outside %d to %d", s.BinWidthHz, MinBinWidthHz, MaxBinWidthHz)
	check(s.Sweeps >= 1 && s.Sweeps <= maxSweeps, "sweeps %d is outside 1 to %d", s.Sweeps, maxSweeps)
	return append(errs, s.Gains.Validate()...)
}

// Validate reports gains the hardware cannot apply exactly.
func (g Gains) Validate() []error {
	var errs []error
	if g.LNAGainDB < 0 || g.LNAGainDB > maxLNAGainDB || g.LNAGainDB%lnaStepDB != 0 {
		errs = append(errs, fmt.Errorf("lna_gain_db %d must be 0 to %d in steps of %d", g.LNAGainDB, maxLNAGainDB, lnaStepDB))
	}
	if g.VGAGainDB < 0 || g.VGAGainDB > maxVGAGainDB || g.VGAGainDB%vgaStepDB != 0 {
		errs = append(errs, fmt.Errorf("vga_gain_db %d must be 0 to %d in steps of %d", g.VGAGainDB, maxVGAGainDB, vgaStepDB))
	}
	return errs
}

// Listed is a profile in the form of the contract's Profile schema.
type Listed struct {
	ID          string  `json:"id"`
	Title       string  `json:"title,omitempty"`
	Class       Class   `json:"class"`
	MaxDuration float64 `json:"max_duration_seconds"`
	Sweep       *Sweep  `json:"spectrum_sweep,omitempty"`
	Audio       *Audio  `json:"broadcast_audio,omitempty"`
	TV          *TV     `json:"broadcast_tv,omitempty"`
	SSTV        *Decode `json:"iss_sstv,omitempty"`
	ADSB        *Decode `json:"aviation_adsb,omitempty"`
	AIS         *Decode `json:"maritime_ais,omitempty"`
	ISM         *Decode `json:"ism_sensors,omitempty"`
}

// Listed returns the profile as the contract shows it.
func (p Profile) Listed() Listed {
	return Listed{p.ID, p.Title, p.Class, p.MaxDuration.Seconds(), p.Sweep, p.Audio, p.TV, p.SSTV, p.ADSB, p.AIS, p.ISM}
}

// MarshalJSON writes the contract's Profile schema.
func (p Profile) MarshalJSON() ([]byte, error) { return json.Marshal(p.Listed()) }

// UnmarshalJSON reads what MarshalJSON wrote. It does not validate.
func (p *Profile) UnmarshalJSON(raw []byte) error {
	var l Listed
	if err := json.Unmarshal(raw, &l); err != nil {
		return err
	}
	*p = Profile{l.ID, l.Title, l.Class, time.Duration(math.Round(l.MaxDuration*1000)) * time.Millisecond, l.Sweep, l.Audio, l.TV, l.SSTV, l.ADSB, l.AIS, l.ISM}
	return nil
}

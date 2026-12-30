package profile

import (
	"cmp"
	"errors"
)

// Overrides are settings of a single job. Gains and BinWidthHz replace a profile's own,
// and need permission for that. Tune and Range pick what a broadcast_audio profile and
// LookCloser are there to pick.
type Overrides struct {
	Gains      *Gains `json:"gains,omitempty"`
	BinWidthHz int64  `json:"bin_width_hz,omitempty"`
	// Live runs until someone finishes it, instead of for a set time.
	Live  bool   `json:"live,omitempty"`
	Tune  *Tune  `json:"tune,omitempty"`
	Range *Range `json:"range,omitempty"`
	// MakeRoom allows that a radio is tuned anew for it, which interrupts other television channels
	// of the same caller.
	MakeRoom bool `json:"make_room,omitempty"`
}

// Tune names a public broadcast to listen to or to watch, and for how long. No Seconds means the
// profile's own.
type Tune struct {
	FrequencyHz int64 `json:"frequency_hz"`
	Seconds     int   `json:"seconds,omitempty"`
	Program     int   `json:"program,omitempty"` // Of a television channel.
}

// length is how many seconds to record, of a profile that allows most.
func (t Tune) length(live bool, most int) (int, error) {
	switch {
	case t.Seconds != 0 && live:
		return 0, errors.New("tune.seconds and live do not go together: a live session has no set length")
	case t.Seconds > most:
		return 0, errors.New("tune.seconds is more than the profile allows")
	case t.Seconds != 0:
		return t.Seconds, nil
	}
	return most, nil
}

// Manual reports whether o changes how the radio is set up.
func (o Overrides) Manual() bool { return o.Gains != nil || o.BinWidthHz != 0 }

// With returns a copy of p with the overrides applied, or why the result is impossible.
// p itself does not change.
func (p Profile) With(o Overrides) (Profile, error) {
	p, err := p.at(o)
	if err != nil {
		return p, err
	}
	switch {
	case p.Sweep != nil:
		if o.Tune != nil {
			return p, errors.New("tune is only for a broadcast_audio or a broadcast_tv profile")
		}
		sweep := *p.Sweep
		if o.Gains != nil {
			sweep.Gains = *o.Gains
		}
		if o.BinWidthHz != 0 {
			sweep.BinWidthHz = o.BinWidthHz
		}
		p.Sweep = &sweep
	case p.Audio != nil:
		if o.BinWidthHz != 0 {
			return p, errors.New("bin_width_hz is only for a spectrum_sweep profile")
		}
		audio := *p.Audio
		if o.Gains != nil {
			audio.Gains = *o.Gains
		}
		if t := o.Tune; t != nil {
			if t.Program != 0 {
				return p, errors.New("tune.program is only for a broadcast_tv profile")
			}
			if audio.Seconds, err = t.length(o.Live, audio.Seconds); err != nil {
				return p, err
			}
			audio.FrequencyHz = t.FrequencyHz
		}
		p.Audio = &audio
	case p.TV != nil:
		if o.BinWidthHz != 0 {
			return p, errors.New("bin_width_hz is only for a spectrum_sweep profile")
		}
		tv := *p.TV
		if o.Gains != nil {
			tv.Gains = *o.Gains
		}
		if t := o.Tune; t != nil {
			if tv.Seconds, err = t.length(o.Live, tv.Seconds); err != nil {
				return p, err
			}
			tv.FrequencyHz, tv.Program = t.FrequencyHz, t.Program
		}
		p.TV = tv.Centered()
	case p.SSTV != nil || p.Reading() != nil:
		if o.Tune != nil || o.BinWidthHz != 0 {
			return p, errors.New("tune and bin_width_hz do not apply: this profile reads messages or pictures on a fixed frequency")
		}
		decode := *cmp.Or(p.SSTV, p.Reading())
		if o.Gains != nil {
			decode.Gains = *o.Gains
		}
		switch {
		case p.SSTV != nil:
			p.SSTV = &decode
		case p.ADSB != nil:
			p.ADSB = &decode
		case p.AIS != nil:
			p.AIS = &decode
		default:
			p.ISM = &decode
		}
	}
	return p, p.Validate()
}

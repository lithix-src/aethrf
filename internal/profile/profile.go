// Package profile defines typed observation profiles and the HackRF One limits they
// must respect.
package profile

import (
	"cmp"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
)

// Class is a kind of observation. Each class has its own parameters and adapter.
type Class string

// Profile classes. The ones without a comment have no adapter yet.
const (
	// SpectrumSweep measures how strong each frequency is.
	SpectrumSweep Class = "spectrum_sweep"
	// BroadcastAudio listens to one public broadcast. Package bands says which are.
	BroadcastAudio Class = "broadcast_audio"
	// BroadcastTV receives one television channel.
	BroadcastTV Class = "broadcast_tv"
	// ISSPictures receives the pictures of the International Space Station.
	ISSPictures  Class = "iss_sstv"
	NarrowbandIQ Class = "narrowband_iq"
	// ISMSensors reads wireless sensors, car keys and other remotes.
	ISMSensors Class = "ism_sensors"
	// AviationADSB reads what aircraft broadcast about themselves.
	AviationADSB Class = "aviation_adsb"
	// MaritimeAIS reads what ships broadcast about themselves.
	MaritimeAIS Class = "maritime_ais"
)

// Classes lists every class in the contract, in a stable order.
var Classes = []Class{SpectrumSweep, BroadcastAudio, BroadcastTV, ISSPictures, NarrowbandIQ, MaritimeAIS, ISMSensors, AviationADSB}

// Sweep holds the parameters of a spectrum_sweep profile.
type Sweep struct {
	StartHz    int64 `json:"start_hz"`
	StopHz     int64 `json:"stop_hz"`
	BinWidthHz int64 `json:"bin_width_hz"`
	Sweeps     int   `json:"sweeps"`
	Gains      Gains `json:"gains"`
}

// Audio holds the parameters of a broadcast_audio profile.
type Audio struct {
	FrequencyHz int64 `json:"frequency_hz"`
	Seconds     int   `json:"seconds"` // Of a timed recording, and the most a request may ask for.
	Gains       Gains `json:"gains"`
}

// TV holds the parameters of a broadcast_tv profile.
type TV struct {
	FrequencyHz int64 `json:"frequency_hz"`      // The middle of the channel.
	Program     int   `json:"program,omitempty"` // Zero is the first one.
	Seconds     int   `json:"seconds"`
	Gains       Gains `json:"gains"`
}

// Decode holds the parameters of a profile that reads messages or pictures. Its class says which, and
// with that the frequency.
type Decode struct {
	// FrequencyHz is only for ISMSensors, and one of bands.DevicesHz, and for ISSPictures, and one
	// of bands.PicturesHz.
	FrequencyHz int64 `json:"frequency_hz,omitempty"`
	Seconds     int   `json:"seconds"` // Of a timed observation. A live one has no set length.
	Gains       Gains `json:"gains"`
}

// Profile is a station-owned recipe for one observation.
type Profile struct {
	ID          string
	Title       string
	Class       Class
	MaxDuration time.Duration
	// The parameters of its class. The others are nil.
	Sweep *Sweep
	Audio *Audio
	TV    *TV
	SSTV  *Decode
	ADSB  *Decode
	AIS   *Decode
	ISM   *Decode
}

// Reading returns the parameters of a profile that reads messages, and nil for any other.
func (p Profile) Reading() *Decode {
	return cmp.Or(p.ADSB, p.AIS, p.ISM)
}

// Reads returns the kind of message that a profile reads, and nothing for any other.
func (p Profile) Reads() string {
	switch {
	case p.ADSB != nil:
		return bands.ReadAircraft
	case p.AIS != nil:
		return bands.ReadShips
	case p.ISM != nil:
		return bands.ReadDevices
	}
	return ""
}

// Gains returns the settings of the front end.
func (p Profile) Gains() Gains {
	switch {
	case p.Sweep != nil:
		return p.Sweep.Gains
	case p.Audio != nil:
		return p.Audio.Gains
	case p.TV != nil:
		return p.TV.Gains
	case p.SSTV != nil:
		return p.SSTV.Gains
	case p.Reading() != nil:
		return p.Reading().Gains
	}
	return Gains{}
}

// Span is what a radio has to receive for it. Zero means that it does not matter.
func (p Profile) Span() (low, high int64) {
	switch {
	case p.Sweep != nil:
		return p.Sweep.StartHz, p.Sweep.StopHz
	case p.Audio != nil:
		return p.Audio.FrequencyHz, p.Audio.FrequencyHz
	case p.TV != nil:
		return p.TV.FrequencyHz - bands.WidthTelevisionHz/2, p.TV.FrequencyHz + bands.WidthTelevisionHz/2
	case p.SSTV != nil:
		return p.SSTV.FrequencyHz, p.SSTV.FrequencyHz
	case p.ADSB != nil:
		return bands.AircraftMessagesHz, bands.AircraftMessagesHz
	case p.AIS != nil:
		return bands.ShipMessagesLowHz, bands.ShipMessagesHighHz
	case p.ISM != nil:
		return p.ISM.FrequencyHz, p.ISM.FrequencyHz
	}
	return 0, 0
}

// Seconds is how long a timed observation takes. It is zero for a sweep, which has no set length.
func (p Profile) Seconds() int {
	switch {
	case p.Audio != nil:
		return p.Audio.Seconds
	case p.TV != nil:
		return p.TV.Seconds
	case p.SSTV != nil:
		return p.SSTV.Seconds
	case p.Reading() != nil:
		return p.Reading().Seconds
	}
	return 0
}

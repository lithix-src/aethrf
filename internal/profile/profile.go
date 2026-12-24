// Package profile defines typed observation profiles and the HackRF One limits they
// must respect.
package profile

import (
	"errors"
	"time"
)

// Class is a kind of observation. Each class has its own parameters and adapter.
type Class string

// Profile classes. Only SpectrumSweep can be configured in v1.
const (
	SpectrumSweep Class = "spectrum_sweep"
	NarrowbandIQ  Class = "narrowband_iq"
	MaritimeAIS   Class = "maritime_ais"
	ISMSensors    Class = "ism_sensors"
	AviationADSB  Class = "aviation_adsb"
)

// Classes lists every class in the contract, in a stable order.
var Classes = []Class{SpectrumSweep, NarrowbandIQ, MaritimeAIS, ISMSensors, AviationADSB}

// Default gains. The amp and bias-tee default to off.
const (
	DefaultLNAGainDB = 16
	DefaultVGAGainDB = 20
)

// Gains is the full front-end state that provenance has to record.
type Gains struct {
	LNAGainDB      int  `json:"lna_gain_db"`
	VGAGainDB      int  `json:"vga_gain_db"`
	AmpEnabled     bool `json:"amp_enabled"`
	BiasTeeEnabled bool `json:"bias_tee_enabled"`
}

// Sweep holds the parameters of a spectrum_sweep profile.
type Sweep struct {
	StartHz    int64 `json:"start_hz"`
	StopHz     int64 `json:"stop_hz"`
	BinWidthHz int64 `json:"bin_width_hz"`
	Sweeps     int   `json:"sweeps"`
	Gains      Gains `json:"gains"`
}

// Profile is a station-owned recipe for one observation.
type Profile struct {
	ID          string
	Title       string
	Class       Class
	MaxDuration time.Duration
	Sweep       *Sweep
}

var errTODO = errors.New("not implemented")

// Validate reports every way the profile breaks the hardware or contract limits.
func (p Profile) Validate() error { return errTODO }

// ValidSlug reports whether s is a legal station, profile or duty ID.
func ValidSlug(s string) bool { return false }

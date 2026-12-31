// Package evidence defines what a receiver can report: either measured evidence with
// its provenance, or a fault that says why there is none.
package evidence

import (
	"fmt"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
)

// Mode says whether evidence came from a physical radio. It is fixed per journal.
type Mode string

// The two modes. There is no way to switch between them while the station runs.
const (
	ModeHackRF     Mode = "hackrf"
	ModeSimulation Mode = "simulation"
)

// EncodingQ8 is the spectrum encoding: power_db = OffsetDB + ScaleDB*code, 255 = no data.
const EncodingQ8 = "q8_linear_v1"

// ConfigSource says whether the settings were the profile's own.
type ConfigSource string

// Where the applied settings came from.
const (
	ProfileDefault ConfigSource = "profile_default"
	ManualOverride ConfigSource = "manual_override"
)

// Summary holds the headline numbers of an observation.
type Summary struct {
	PeakDB   float64 `json:"peak_db"`
	PeakHz   int64   `json:"peak_hz"`
	MedianDB float64 `json:"median_db"`
}

// Spectrum is a quantized power array with one byte per bin.
type Spectrum struct {
	StartHz    int64
	BinWidthHz float64
	OffsetDB   float64
	ScaleDB    float64
	Data       []byte
}

// Capture says how long an observation ran for.
type Capture string

// A scan ends by itself. A live session runs until someone ends it, so its spectrum is a
// mean over a time that nobody chose in advance.
const (
	Scan Capture = "scan"
	Live Capture = "live"
)

// Reception says how well a broadcast is received.
type Reception struct {
	// Heard is false if there is probably nothing but static.
	Heard bool
	SNRDB float64
	// StereoPilot is the 19 kHz tone that FM stations send with stereo sound.
	StereoPilot bool
}

// Said is what an FM station says about itself at one moment. What it did not say is empty.
type Said struct {
	Groups                                 int // Whole pieces of data so far.
	ProgramID, CallSign, Name, ProgramType string
	Text, Title, Artist                    string // Title and artist are parts of the text.
}

// StationText is everything that a station said in one session, in the form in which the API
// shows it.
type StationText struct {
	Groups      int        `json:"groups"`
	ProgramID   string     `json:"program_id,omitempty"`
	CallSign    string     `json:"call_sign,omitempty"`
	Name        string     `json:"name,omitempty"`
	ProgramType string     `json:"program_type,omitempty"`
	Texts       []SentText `json:"texts"`
	LeftOut     int        `json:"texts_left_out,omitempty"`
}

// SentText is one text, with the times between which it was received.
type SentText struct {
	Text   string `json:"text"`
	Title  string `json:"title,omitempty"`
	Artist string `json:"artist,omitempty"`
	First  string `json:"first_received_at"`
	Last   string `json:"last_received_at"`
}

// Any reports whether the station said something that a person can read.
func (t *StationText) Any() bool {
	return t != nil && (t.Name != "" || t.ProgramType != "" || len(t.Texts) > 0)
}

// HeardAlert is what is known about one message of weather radio at one moment. A later one with
// the same number replaces it. Ended alone means that nothing else is new.
type HeardAlert struct {
	Number    int
	Header    string
	Copies    int
	Confirmed bool // Two copies agree in every character.
	Ended     bool
}

// EnoughMessages is how many an aircraft or a ship must send to be listed. One alone can be a
// wrong one that passed its checksum by chance.
const EnoughMessages = 2

// AudioRateHz is the sample rate of all sound.
const AudioRateHz = 32_000

// Recording is sound from a public broadcast: 16-bit little-endian mono.
type Recording struct {
	FrequencyHz int64
	StartedAt   time.Time
	RateHz      int
	PCM         []byte
	Reception   Reception
}

// Seconds is how long the recording is.
func (r Recording) Seconds() float64 { return float64(len(r.PCM)) / 2 / float64(r.RateHz) }

// Evidence is the result of one successful observation. Times and gains are what the
// receiver actually did, not what it was asked to do.
type Evidence struct {
	Mode           Mode
	HardwareSerial string
	StartedAt      time.Time
	EndedAt        time.Time
	AppliedGains   profile.Gains
	Summary        *Summary
	Spectrum       *Spectrum
	// Sweeps is how many the spectrum averages, if the receiver sweeps.
	Sweeps int
	// Dropouts is how often samples were lost while listening. Nil means that nobody knows.
	Dropouts *int
	// Capture is Scan if it is empty.
	Capture Capture
	// EndedBecause says why a live session ended.
	EndedBecause string
	Recordings   []Recording
	Videos       []Video
	Pictures     []Picture
	// Television is nil if nobody looked for any.
	Television *Television
	// StationText is nil if nobody looked for any.
	StationText *StationText
	// Alerts is nil if nobody listened for any.
	Alerts []Alert
	// Decoded is what was read, for a profile that reads messages. Nil for any other.
	Decoded *Decoded
}

// FaultKind separates "the hardware failed" from "there is no software to ask it".
type FaultKind string

// Fault kinds. The values are also coverage states.
const (
	HardwareFault       FaultKind = "hardware_fault"
	ReceiverUnavailable FaultKind = "receiver_unavailable"
)

// Fault reasons.
const (
	ReasonDeviceNotFound     = "device_not_found"
	ReasonUSBDisconnected    = "usb_disconnected"
	ReasonIdentityMismatch   = "device_identity_mismatch"
	ReasonTimeout            = "timeout"
	ReasonUnresponsive       = "unresponsive"
	ReasonToolFailure        = "tool_failure"
	ReasonAdapterUnavailable = "adapter_unavailable"
	ReasonToolMissing        = "tool_missing"
	ReasonAdapterError       = "adapter_error"
	ReasonAccessDenied       = "access_denied"
	ReasonDeviceBusy         = "device_busy"
	ReasonFirmwareTooOld     = "firmware_too_old"
	ReasonDeviceAmbiguous    = "device_ambiguous"
	// Of a receiver on another computer.
	ReasonSourceUnreachable = "source_unreachable"
	ReasonNotPrivate        = "address_not_private"
	ReasonNotTrusted        = "source_not_trusted"
	ReasonNetworkTooSlow    = "network_too_slow"
)

// Fault is the error a receiver returns when it could not observe.
type Fault struct {
	Kind   FaultKind
	Reason string
	Detail string
	// Found is the serial of the wrong device, for ReasonIdentityMismatch.
	Found string
	// Alone means that only one of several broadcasts ended, and the radio goes on with the others.
	Alone bool
}

func (f *Fault) Error() string {
	return fmt.Sprintf("%s (%s): %s", f.Kind, f.Reason, f.Detail)
}

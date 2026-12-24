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
)

// Fault is the error a receiver returns when it could not observe.
type Fault struct {
	Kind   FaultKind
	Reason string
	Detail string
	// Found is the serial of the wrong device, for ReasonIdentityMismatch.
	Found string
}

func (f *Fault) Error() string {
	return fmt.Sprintf("%s (%s): %s", f.Kind, f.Reason, f.Detail)
}

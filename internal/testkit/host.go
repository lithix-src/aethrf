package testkit

import (
	"slices"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// Host is a computer with scripted radios on its USB ports. It implements receiver.Host.
type Host struct {
	first  *Receiver // The others have its mode, clock and speed.
	mu     sync.Mutex
	listed []radios.Found
	radios map[string]*Receiver
}

// NewHost returns a computer without radios but the first.
func NewHost(first *Receiver) *Host { return &Host{first: first, radios: map[string]*Receiver{}} }

// Plug connects one more scripted HackRF with this serial.
func (h *Host) Plug(serial string) *Receiver {
	rx := &Receiver{AsMode: h.first.AsMode, Now: h.first.Now, Took: h.first.Took, Reads: h.first.Reads, board: serial}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.radios[serial] = rx
	h.listed = append(h.listed, radios.Found{Kind: radios.HackRF, Model: "HackRF One", Serial: serial, USBID: "1d50:6089"})
	return rx
}

// PlugRTLSDR connects a scripted RTL-SDR.
func (h *Host) PlugRTLSDR(serial string) *Receiver {
	rx := h.Plug(serial)
	rx.Tuner = true
	h.mu.Lock()
	defer h.mu.Unlock()
	h.listed[len(h.listed)-1] = radios.Found{Kind: radios.RTLSDR, Model: "RTL-SDR", Serial: serial, USBID: "0bda:2838"}
	return rx
}

// Reach puts a scripted RTL-SDR on another computer at this address.
func (h *Host) Reach(address string) *Receiver {
	h.mu.Lock()
	defer h.mu.Unlock()
	rx := &Receiver{AsMode: h.first.AsMode, Now: h.first.Now, Took: h.first.Took, Reads: h.first.Reads, Tuner: true, Remote: true, board: address}
	h.radios[address] = rx
	return rx
}

// PlugOther connects a radio that the station cannot use.
func (h *Host) PlugOther(f radios.Found) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.listed = append(h.listed, f)
}

// Connected implements receiver.Host.
func (h *Host) Connected() ([]radios.Found, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.listed), nil
}

// Open implements receiver.Host. A radio that was never plugged in has no script and fails.
func (h *Host) Open(_ radios.Kind, serial string) receiver.Receiver {
	h.mu.Lock()
	defer h.mu.Unlock()
	if rx, ok := h.radios[serial]; ok {
		return rx
	}
	return receiver.Unavailable{StationMode: h.first.AsMode}
}

// Receiving is what a radio takes in for one or more broadcasts.
type Receiving struct {
	ReceptionID string `json:"reception_id"`
	Class       string
	FromHz      int64     `json:"from_hz"`
	ToHz        int64     `json:"to_hz"`
	LNA         int       `json:"lna_gain_db"`
	VGA         int       `json:"vga_gain_db"`
	EndsBy      time.Time `json:"ends_by"`
	Broadcasts  int
	Jobs        []struct {
		JobID   string `json:"job_id"`
		Hz      int64  `json:"frequency_hz"`
		Program int
	}
}

// Together is what the station says about broadcasts that someone wants at once.
type Together struct {
	All        bool
	Broadcasts []struct {
		Hz          int64 `json:"frequency_hz"`
		Kind, Title string
		Channel     int
		Fits, Joins bool
		MakeRoom    bool `json:"make_room"`
		Order       int
		ReceiverID  string `json:"receiver_id"`
		Reason      string
		Detail      string
	}
	Decoders struct {
		Limit int
		InUse int `json:"in_use"`
	}
}

// RadioState is a radio of the station and what it is doing.
type RadioState struct {
	ID, Kind, Model, Name, Serial string
	Address                       string
	RegisteredAt                  time.Time `json:"registered_at"`
	State, Reason                 string
	Found                         string `json:"found_serial"`
	ActiveJobID                   string `json:"active_job_id"`
	StopRequested                 bool   `json:"stop_requested"`
	FromHz                        int64  `json:"from_hz"`
	ToHz                          int64  `json:"to_hz"`
	Classes                       []string
	Receiving                     *Receiving
	Antenna                       struct {
		Name    string
		Assumed bool
	}
}

// Radios returns every registered radio.
func (w *World) Radios() []RadioState {
	w.T.Helper()
	return Get[struct{ Receivers []RadioState }](w, "/v1/receivers", nil).Receivers
}

// Register adds a HackRF to the station under this ID, or changes its name.
func (w *World) Register(id, serial, name string) RadioState {
	w.T.Helper()
	return Want[RadioState](w.Owner(), 200, "PUT", "/v1/admin/receivers/"+id, "", RadioRequest(serial, name))
}

// RadioRequest is the body that registers a HackRF.
func RadioRequest(serial, name string) map[string]any {
	return map[string]any{"kind": "hackrf", "serial": serial, "name": name}
}

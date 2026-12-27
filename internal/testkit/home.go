package testkit

import (
	"fmt"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/devices"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// Sensors returns a valid profile that reads sensors and remotes for ten seconds.
func Sensors(id string, hz int64) profile.Profile {
	return profile.Profile{
		ID: id, Title: "Sensors and remotes", Class: profile.ISMSensors, MaxDuration: time.Minute,
		ISM: &profile.Decode{FrequencyHz: hz, Seconds: 10, Gains: profile.Gains{LNAGainDB: 24, VGAGainDB: 24}},
	}
}

// Lines as rtl_433 prints them, without the fields about the reception.
const (
	Thermometer = `"model" : "Acurite-Tower", "id" : 11524, "channel" : "A", "battery_ok" : 0, "temperature_C" : 25.4, "humidity" : 52, "mic" : "CHECKSUM"`
	// GateRemote is a remote with a fixed code, and CarKey one whose code changes.
	GateRemote = `"model" : "Generic-Remote", "id" : 50691, "cmd" : 12, "tristate" : "0Z01101Z0010"`
	CarKey     = `"model" : "Microchip-HCS200", "id" : "0D5F1A2", "battery_ok" : 1, "button" : 2, "learn" : 0, "repeat" : 0, "encrypted" : "9AB37C55"`
	// Stranger is a remote that the decoder takes for something else.
	Stranger = `"model" : "Smoke-GS558", "id" : 7734148829, "unit" : 10, "learn" : 0, "code" : "21898a"`
)

// Codes are what must never be seen of the remotes above.
var Codes = []string{"50691", "tristate", "0Z01101Z0010", "0D5F1A2", "9AB37C55", "7734148829", "21898a"}

// Home is what the scripted receiver hears in one second: a thermometer now and then, a gate
// remote and a car key once each, and a stranger twice.
func Home(second int) []string {
	switch second {
	case 1, 31, 61, 91:
		return []string{Thermometer}
	case 2:
		return []string{GateRemote}
	case 3:
		return []string{CarKey}
	case 4, 6:
		return []string{Stranger}
	}
	return nil
}

// home decodes these lines with the station's own decoder.
type home struct {
	mu  sync.Mutex
	dec *devices.Decoder
}

func (h *home) hear(at time.Time, lines []string) evidence.Decoded {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, l := range lines {
		h.dec.Line(fmt.Appendf(nil, `{"time" : %q, %s, "mod" : "ASK", "freq" : 433.906, "rssi" : -12.5, "snr" : 20.1, "noise" : -32.6}`,
			at.UTC().Format("2006-01-02 15:04:05.000000"), l))
	}
	return h.dec.Decoded()
}

func (r *Receiver) house(req receiver.Request) func(second int) evidence.Decoded {
	h := &home{dec: devices.New(r.Now, req.Registered, req.Pressed)}
	r.mu.Lock()
	lines := r.lines
	r.mu.Unlock()
	if lines == nil {
		lines = Home
	}
	return func(second int) evidence.Decoded { return h.hear(r.Now(), lines(second)) }
}

// Hears replaces what later readings of sensors and remotes hear in each second.
func (r *Receiver) Hears(lines func(second int) []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lines = lines
}

// Device is a sensor or a remote.
type Device struct {
	Number                                                  int
	Group, Kind, Model, ID, Channel, Button, Withheld, Name string

	CodeType     string `json:"code_type"`
	RegisteredID string `json:"registered_id"`
	Checked      bool
	Values       []struct {
		Quantity, Unit string
		Value          float64
	}
	States   []string
	Messages int
}

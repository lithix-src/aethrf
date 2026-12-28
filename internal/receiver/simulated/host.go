package simulated

import (
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// SecondSerial is that of the invented HackRF that can be registered as another radio.
const SecondSerial = "000000000000000000000000513ada02"

// Host is a computer with one more invented HackRF, so that several radios can be tried.
type Host struct{ Now func() time.Time }

// Connected implements receiver.Host.
func (h Host) Connected() ([]radios.Found, error) {
	return []radios.Found{{Kind: radios.HackRF, Model: "Simulated HackRF One", Serial: SecondSerial}}, nil
}

// Open implements receiver.Host. Only the invented radio is there.
func (h Host) Open(kind radios.Kind, serial string) receiver.Receiver {
	if kind != radios.HackRF || serial != SecondSerial {
		return receiver.Unavailable{StationMode: evidence.ModeSimulation}
	}
	return New(h.Now)
}

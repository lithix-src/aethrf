package discuss

import (
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/mesh"
)

func TestWhichDeviceIsMeant(t *testing.T) {
	all := []mesh.Source{{Name: "Nimbus", Kind: "phone"}, {Name: "Nimbus 2", Kind: "computer"}, {Name: "Garden receiver", Kind: "receiver"}, {Name: "Radio", Kind: "other"}}
	for q, want := range map[string]string{
		"what is NIMBUS?":                         "Nimbus",
		"what does nimbus 2 say":                  "Nimbus 2",
		"play it on the garden receiver":          "Garden receiver there",
		"is the garden wet?":                      "",
		"compare Nimbus with the Garden receiver": "Nimbus, Garden receiver there",
		"play the radio":                          "",
		"Is my phone connected?":                  "Nimbus",
		"ask our phone to look":                   "Nimbus there",
		"what is a phone number station?":         "",
		"which devices are connected?":            "network",
		"who is in the mesh?":                     "network",
		"what does our network see":               "network",
		"is everything on my mesh network fine":   "network",
		"which TV network is on channel 9?":       "",
		"what Wi-Fi network is that?":             "",
		"how strong is Nimbus on our network":     "Nimbus",
		"which devices send at 433 MHz?":          "",
	} {
		m := devicesIn(q, all)
		names := []string{}
		for _, one := range m.devices {
			names = append(names, one.Name)
		}
		got := strings.Join(names, ", ")
		if m.there {
			got += " there"
		}
		if m.network {
			got += "network"
		}
		if got != want {
			t.Errorf("%q: %q, want %q", q, got, want)
		}
	}
}

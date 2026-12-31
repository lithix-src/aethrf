package mesh

import (
	"testing"
	"time"
)

func TestAFindingInWords(t *testing.T) {
	three, delay, level := int64(3), int64(80), -91.0
	for want, f := range map[string]Finding{
		"Connection: yes, over mobile data, the station answered in 80 ms.": {Kind: "connection", State: Found, Basis: "measured", Via: "cellular", DelayMS: &delay},
		"Connection: none, as the device says.":                             {Kind: "connection", State: Nothing, Basis: "device"},
		"Cell towers: 3, 4G, the strongest -91 dBm.":                        {Kind: "cellular", State: Found, Basis: "measured", Technology: "4g", Count: &three, LevelDBM: &level},
		"Bluetooth devices: it could not look, so nobody knows.":            {Kind: "bluetooth", State: NotLooked, Basis: "measured"},
		"Signal at 98.5 MHz: yes, as a person said.":                        {Kind: Signal, State: Found, Basis: "person", FrequencyHz: 98_500_000},
	} {
		if got := f.InWords(); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
}

func TestTheNewestOfEachKind(t *testing.T) {
	var all []Kept
	for i := range 8 {
		at := time.Unix(int64(1000-i), 0)
		all = append(all, Kept{Finding: Finding{Kind: "wifi", State: Found}, FoundAt: at}, Kept{Finding: Finding{Kind: Signal, State: Found, FrequencyHz: int64(i+1) * 1_000_000}, FoundAt: at})
	}
	got := Newest(all)
	if len(got) != 1+mostSignals || got[0].FoundAt != time.Unix(1000, 0) || got[5].Finding.FrequencyHz != 5_000_000 {
		t.Errorf("%+v", got)
	}
}

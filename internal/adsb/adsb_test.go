package adsb

import (
	"encoding/hex"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/adsb/adsbtest"
	"github.com/lithix-src/aetherrf/internal/evidence"
)

// Published messages, from “The 1090 Megahertz Riddle” by Junzi Sun.
const (
	name     = "8D4840D6202CC371C32CE0576098"
	even     = "8D40621D58C382D690C8AC2863A7"
	odd      = "8D40621D58C386435CC412692AD6"
	velocity = "8D485020994409940838175B284F"
	airspeed = "8DA05F219B06B6AF189400CBC33F"
)

func bytesOf(t *testing.T, message string) []byte {
	t.Helper()
	raw, err := hex.DecodeString(message)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

var began = time.Date(2026, 12, 26, 20, 0, 0, 0, time.UTC)

// tell gives messages to a tracker, one per second.
func tell(t *testing.T, messages ...string) evidence.Decoded {
	t.Helper()
	var all tracker
	for i, m := range messages {
		raw := bytesOf(t, m)
		if !valid(raw) {
			t.Fatalf("%s is not valid", m)
		}
		all.hear(raw, began.Add(time.Duration(i)*time.Second), -20)
	}
	return all.decoded(time.Time{})
}

func TestReadsPublishedMessages(t *testing.T) {
	a := tell(t, name, name).Aircraft[0]
	if a.Address != "4840d6" || a.AddressKind != "icao" || a.Callsign != "KLM1023" || a.Category != "" || a.AltitudeFt != nil || a.Latitude != nil {
		t.Errorf("name: %+v", a)
	}
	a = tell(t, odd, even).Aircraft[0]
	if a.Latitude == nil || math.Abs(*a.Latitude-52.2572) > 1e-4 || math.Abs(*a.Longitude-3.91937) > 1e-4 || *a.AltitudeFt != 38_000 || *a.OnGround || *a.PositionAt != evidence.At(began.Add(time.Second)) {
		t.Errorf("position: %+v", a)
	}
	a = tell(t, velocity, velocity).Aircraft[0]
	if *a.SpeedKt != 159.2 || *a.TrackDeg != 182.9 || *a.ClimbFpm != -832 {
		t.Errorf("velocity: %v %v %v", *a.SpeedKt, *a.TrackDeg, *a.ClimbFpm)
	}
	// This one gives the speed through the air, which is not the speed over the ground.
	a = tell(t, airspeed, airspeed).Aircraft[0]
	if a.SpeedKt != nil || a.TrackDeg != nil || *a.ClimbFpm != -2304 {
		t.Errorf("airspeed: %+v", a)
	}
}

func TestAPositionIsNeverGuessed(t *testing.T) {
	if a := tell(t, even, even, even).Aircraft[0]; a.Latitude != nil || *a.AltitudeFt != 38_000 {
		t.Errorf("from one half: %+v", a)
	}
	var all tracker
	all.hear(bytesOf(t, even), began, -20)
	all.hear(bytesOf(t, odd), began.Add(11*time.Second), -20)
	if a := all.decoded(time.Time{}).Aircraft[0]; a.Latitude != nil {
		t.Errorf("from halves that are too far apart: %+v", a)
	}
}

func TestASingleMessageIsCountedAndNotListed(t *testing.T) {
	d := tell(t, name, velocity, velocity)
	if d.Messages != 3 || d.HeardOnce != 1 || len(d.Aircraft) != 1 || d.Aircraft[0].Address != "485020" {
		t.Errorf("%+v", d)
	}
}

func TestDamagedMessagesAreThrownAway(t *testing.T) {
	for bit := range 112 {
		raw := bytesOf(t, name)
		raw[bit/8] ^= 0x80 >> (bit % 8)
		if valid(raw) {
			t.Errorf("bit %d is wrong, and nobody noticed", bit)
		}
	}
	// Replies to radar have the address mixed into their checksum, so they prove nothing.
	if valid(bytesOf(t, "A0001838CA3E51F0A8000047A36A")) {
		t.Error("a radar reply was taken for a broadcast")
	}
}

// hear runs samples through a decoder in pieces of an odd size, as a pipe would.
func hear(iq []byte) (*Decoder, int) {
	spectra, clock := 0, began
	d := New(func() time.Time { return clock }, func(evidence.Spectrum) { spectra++ })
	for piece := range slices.Chunk(iq, 99_999) {
		_, _ = d.Write(piece)
		clock = clock.Add(time.Duration(len(piece)) * time.Second / (2 * RateHz))
	}
	return d, spectra
}

func TestReceivesFromSamples(t *testing.T) {
	var sent [][]byte
	for range 20 {
		for _, m := range []string{name, odd, even, velocity, "8D485020994409940838175B284F"} {
			sent = append(sent, bytesOf(t, m))
		}
	}
	for _, amplitude := range []float64{100, 30, 12} {
		d, spectra := hear(adsbtest.IQ(sent, amplitude, 3, rand.New(rand.NewPCG(1, 2))))
		got := d.Decoded()
		if got.Messages < 95 || got.Messages > 100 || len(got.Aircraft) != 3 {
			t.Errorf("amplitude %v: %d of 100 messages from %d aircraft", amplitude, got.Messages, len(got.Aircraft))
			continue
		}
		i := slices.IndexFunc(got.Aircraft, func(a evidence.Aircraft) bool { return a.Address == "40621d" })
		if i < 0 || got.Aircraft[i].Latitude == nil {
			t.Errorf("amplitude %v: %+v", amplitude, got.Aircraft)
		}
		want := 20 * math.Log10(amplitude/128)
		if level := got.Aircraft[0].LevelDB; math.Abs(level-want) > 2 {
			t.Errorf("level %v, want %v", level, want)
		}
		if _, s := d.Spectrum(); s == nil || spectra == 0 || len(s.Data) != 640 {
			t.Errorf("%d spectra, mean %+v", spectra, s)
		}
	}
}

func TestNoiseSaysNothing(t *testing.T) {
	noise := rand.New(rand.NewPCG(3, 4))
	d, _ := hear(adsbtest.IQ(make([][]byte, 1000), 0, 20, noise)) // 1 s.
	if got := d.Decoded(); got.Messages != 0 || got.HeardOnce != 0 || len(got.Aircraft) != 0 {
		t.Errorf("%+v", got)
	}
	if s := d.Seconds(); math.Abs(s-1) > 0.01 {
		t.Errorf("%v s", s)
	}
}

func TestRecentLeavesOutWhoIsGone(t *testing.T) {
	d, _ := hear(nil)
	for i, m := range []string{name, name, velocity, velocity} {
		d.all.hear(bytesOf(t, m), began.Add(time.Duration(i)*40*time.Second), -20)
	}
	if got := d.Recent(began.Add(121 * time.Second)); len(got.Aircraft) != 1 || got.Aircraft[0].Address != "485020" || got.Messages != 4 {
		t.Errorf("%+v", got)
	}
	if got := d.Decoded(); len(got.Aircraft) != 2 || got.Aircraft[0].Address != "485020" {
		t.Errorf("%+v", got)
	}
}

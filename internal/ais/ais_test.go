package ais

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/ais/aistest"
	"github.com/lithix-src/aetherrf/internal/evidence"
)

// Published messages, with what they say, from the test data of gpsd (test/sample.aivdm).
var (
	underway = aistest.Bits("15RTgt0PAso;90TKcjM8h6g208CQ", 0)
	moored   = aistest.Bits("16SteH0P00Jt63hHaa6SagvJ087r", 0)
	base     = aistest.Bits("403OviQuMGCqWrRO9>E6fE700@GO", 0)
	voyage   = aistest.Bits("55?MbV02;H;s<HtKR20EHE:0@T4@Dn2222222216L961O5Gf0NSQEp6ClRp888888888880", 2)
	rescue   = aistest.Bits("91b55wi;hbOS@OdQAC062Ch2089h", 0)
	small    = aistest.Bits("B52K>;h00Fc>jpUlNV@ikwpUoP06", 0)
	extended = aistest.Bits("C5N3SRgPEnJGEBT>NhWAwwo862PaLELTBJ:V00000000S0D:R220", 0)
	buoy     = aistest.Bits("E1mg=5J1T4W0h97aRh6ba84<h2d;W:Te=eLvH50```q:D44QDlp0C1DU00", 2)
	partA    = aistest.Bits("H42O55i18tMET00000000000000", 2)
	partB    = aistest.Bits("H42O55lti4hhhilD3nink000?050", 0)
)

var began = time.Date(2026, 12, 26, 20, 0, 0, 0, time.UTC)

// tell gives messages to a tracker, one per second.
func tell(t *testing.T, messages ...[]byte) evidence.Decoded {
	t.Helper()
	var all tracker
	for i, m := range messages {
		if !all.hear(m, began.Add(time.Duration(i)*time.Second), -20) {
			t.Fatalf("message %d was not read", i)
		}
	}
	return all.decoded(time.Time{})
}

func near(p *float64, want float64) bool { return p != nil && math.Abs(*p-want) < 1e-4 }

func TestReadsPublishedMessages(t *testing.T) {
	// Each is told twice, because a single message is not listed.
	s := tell(t, underway, underway).Ships[0]
	if s.MMSI != "371798000" || s.Kind != "class_a" || s.Status != "under_way_engine" || !near(s.SpeedKt, 12.3) || !near(s.Longitude, -123.39538) || !near(s.Latitude, 48.38163) ||
		!near(s.CourseDeg, 224) || *s.HeadingDeg != 215 || *s.PositionAt != evidence.At(began.Add(time.Second)) {
		t.Errorf("under way: %+v", s)
	}
	s = tell(t, moored, moored).Ships[0]
	if s.MMSI != "440348000" || !near(s.SpeedKt, 0) || !near(s.CourseDeg, 93.4) || s.HeadingDeg != nil || s.Name != "" {
		t.Errorf("without a heading: %+v", s)
	}
	s = tell(t, base, base).Ships[0]
	if s.MMSI != "003669702" || s.Kind != "base_station" || !near(s.Longitude, -76.35236) || !near(s.Latitude, 36.88377) || s.SpeedKt != nil {
		t.Errorf("base station: %+v", s)
	}
	s = tell(t, voyage, voyage).Ships[0]
	if s.MMSI != "351759000" || s.Name != "EVER DIADEM" || s.Callsign != "3FOF8" || s.IMO != 9134270 || s.Category != "cargo" || s.Destination != "NEW YORK" || !near(s.DraughtM, 12.2) ||
		s.LengthM != 295 || s.BeamM != 32 || s.Latitude != nil {
		t.Errorf("voyage: %+v", s)
	}
	s = tell(t, rescue, rescue).Ships[0]
	if s.MMSI != "111232511" || s.Kind != "rescue_aircraft" || !near(s.SpeedKt, 42) || !near(s.Longitude, -6.27884) || !near(s.Latitude, 58.144) || !near(s.CourseDeg, 154.5) {
		t.Errorf("rescue aircraft: %+v", s)
	}
	s = tell(t, small, small).Ships[0]
	if s.MMSI != "338087471" || s.Kind != "class_b" || !near(s.SpeedKt, 0.1) || !near(s.Longitude, -74.07213) || !near(s.Latitude, 40.68454) || !near(s.CourseDeg, 79.6) || s.Status != "" {
		t.Errorf("class B: %+v", s)
	}
	s = tell(t, extended, extended).Ships[0]
	if s.MMSI != "367059850" || s.Name != "CAPT.J.RIMES" || !near(s.SpeedKt, 8.7) || !near(s.Latitude, 29.543695) || !near(s.CourseDeg, 335.9) {
		t.Errorf("extended class B: %+v", s)
	}
	s = tell(t, buoy, buoy).Ships[0]
	if s.MMSI != "123456789" || s.Kind != "aid_to_navigation" || s.Name != "CHINA ROSE MURPHY EXPRESS ALERT" || !near(s.Longitude, -122.69859) || !near(s.Latitude, 47.92062) || s.Virtual {
		t.Errorf("aid to navigation: %+v", s)
	}
	// The two parts come one after the other, and belong together.
	s = tell(t, partA, partB).Ships[0]
	if s.MMSI != "271041815" || s.Name != "PROGUY" || s.Callsign != "TC6163" || s.Category != "passenger" || s.LengthM != 15 || s.BeamM != 5 {
		t.Errorf("static data: %+v", s)
	}
}

// put writes a value into a copy of a message.
func put(m []byte, at, n int, v uint64) []byte {
	m = slices.Clone(m)
	for k := range n {
		m[at+k] = byte(v >> (n - 1 - k) & 1)
	}
	return m
}

func TestWhatIsNotKnownIsAbsent(t *testing.T) {
	m := put(put(put(put(underway, 50, 10, 1023), 61, 28, 181*600_000), 116, 12, 3600), 38, 4, 15)
	if s := tell(t, m, m).Ships[0]; s.SpeedKt != nil || s.Longitude != nil || s.Latitude != nil || s.PositionAt != nil || s.CourseDeg != nil || s.Status != "" {
		t.Errorf("%+v", s)
	}
	// Seconds later the ship knows less than before. What it said last still stands.
	if s := tell(t, underway, m).Ships[0]; !near(s.SpeedKt, 12.3) || *s.PositionAt != evidence.At(began) {
		t.Errorf("%+v", s)
	}
}

func TestWhoSendsDecidesTheKind(t *testing.T) {
	m := put(underway, 8, 30, 970_123_456)
	if s := tell(t, m, m).Ships[0]; s.Kind != "emergency_device" {
		t.Errorf("%+v", s)
	}
}

func TestMessagesForOneShipAreNotRead(t *testing.T) {
	var all tracker
	for _, kind := range []uint64{0, 6, 7, 8, 10, 12, 13, 14, 25, 26, 63} {
		if all.hear(put(underway, 0, 6, kind), began, -20) {
			t.Errorf("type %d was read", kind)
		}
	}
	if d := all.decoded(time.Time{}); d.Messages != 0 || d.HeardOnce != 0 {
		t.Errorf("%+v", d)
	}
	// A length that its type cannot have.
	if all.hear(underway[:160], began, -20) || all.hear(put(underway, 8, 30, 0), began, -20) || all.hear(put(underway, 8, 30, 1<<30-1), began, -20) {
		t.Error("an impossible message was read")
	}
}

func hear(iq []byte) (*Decoder, int) {
	spectra, clock := 0, began
	d := New(func() time.Time { return clock }, func(evidence.Spectrum) { spectra++ })
	for piece := range slices.Chunk(iq, 99_999) {
		_, _ = d.Write(piece)
		clock = clock.Add(time.Duration(len(piece)) * time.Second / (2 * RateHz))
	}
	d.Flush()
	return d, spectra
}

func TestReceivesFromSamples(t *testing.T) {
	for _, c := range []struct{ amplitude, noise, off float64 }{{100, 3, 0}, {20, 3, 2500}, {20, 3, -3300}, {4, 6, 700}} {
		var sent []aistest.Message
		for k := range 3 {
			for i, m := range [][]byte{underway, voyage, small, buoy} {
				sent = append(sent, aistest.Message{Bits: m, Upper: (i+k)%2 == 0, Off: c.off, Amplitude: c.amplitude})
			}
		}
		d, spectra := hear(aistest.IQ(sent, c.noise, rand.New(rand.NewPCG(1, 2))))
		got := d.Decoded()
		if got.Messages != len(sent) || len(got.Ships) != 4 {
			t.Errorf("%+v: %d of %d messages, from %d ships", c, got.Messages, len(sent), len(got.Ships))
			continue
		}
		if level, want := got.Ships[0].LevelDB, 20*math.Log10(c.amplitude/128); math.Abs(level-want) > 2 {
			t.Errorf("%+v: level %v, want %v", c, level, want)
		}
		if _, s := d.Spectrum(); s == nil || spectra == 0 || s.StartHz > 161_975_000 {
			t.Errorf("%d spectra, mean %+v", spectra, s)
		}
	}
}

func TestDamagedMessagesAreThrownAway(t *testing.T) {
	good := aistest.Data(underway)
	if !sound(good) || !slices.Equal(inOrder(good[:len(good)-checksum]), underway) {
		t.Fatal("a whole message is refused")
	}
	for bit := range good {
		broken := slices.Clone(good)
		broken[bit] ^= 1
		if sound(broken) {
			t.Errorf("bit %d is wrong, and nobody noticed", bit)
		}
	}
}

func TestNoiseSaysNothing(t *testing.T) {
	d, _ := hear(aistest.IQ(make([]aistest.Message, 50), 20, rand.New(rand.NewPCG(3, 4)))) // 3 s.
	if got := d.Decoded(); got.Messages != 0 || got.HeardOnce != 0 {
		t.Errorf("%+v", got)
	}
	if s := d.Seconds(); math.Abs(s-3) > 0.01 {
		t.Errorf("%v s", s)
	}
}

func TestRecentKeepsShipsAtAnchor(t *testing.T) {
	d, _ := hear(nil)
	for i, m := range [][]byte{small, small, moored, moored} {
		d.all.hear(m, began.Add(time.Duration(i)*3*time.Minute), -20)
	}
	if got := d.Recent(began.Add(14 * time.Minute)); len(got.Ships) != 1 || got.Ships[0].MMSI != "440348000" || got.Messages != 4 {
		t.Errorf("%+v", got)
	}
	if got := d.Decoded(); len(got.Ships) != 2 {
		t.Errorf("%+v", got)
	}
}

package bands

import (
	"strings"
	"testing"
)

func TestPlanIsOrdered(t *testing.T) {
	end := int64(0)
	for _, b := range Plan {
		if b.FromHz < end || b.ToHz <= b.FromHz || b.ApartHz <= 0 || !b.Type.Valid() || b.Type == Unknown {
			t.Errorf("%+v", b)
		}
		if b.Title == "" || !strings.HasSuffix(b.About, ".") {
			t.Errorf("%s: about %q", b.Title, b.About)
		}
		end = b.ToHz
	}
}

func TestAt(t *testing.T) {
	for hz, want := range map[int64]Type{
		87_499_999: TVBroadcast, 87_500_000: FMBroadcast, 107_999_999: FMBroadcast, 108_000_000: AircraftNavigation,
		161_975_000: ShipPosition, 162_100_000: Unknown, 162_550_000: WeatherRadio, 433_920_000: WirelessSensor, 446_000_000: Amateur,
		1_090_000_000: AircraftPosition, 2_441_000_000: WiFiBluetooth, 1: Unknown, 5_999_000_000: Unknown,
	} {
		if got := At(hz).Type; got != want {
			t.Errorf("%d Hz is %s, want %s", hz, got, want)
		}
	}
}

// The lesser-known ranges have types too, from 1 MHz up.
func TestLesserKnownTypes(t *testing.T) {
	for hz, want := range map[int64]Type{
		1_000_000: ShortwaveBroadcast, 6_000_000: ShortwaveBroadcast, 7_200_000: Amateur, 9_600_000: ShortwaveBroadcast,
		10_000_000: TimeSignal, 14_200_000: Amateur, 15_000_000: TimeSignal, 15_400_000: ShortwaveBroadcast,
		1_575_420_000: SatelliteNavigation, 1_621_000_000: Satellite, 1_694_100_000: Satellite, 2_332_000_000: Satellite,
		2_800_000_000: Radar, 4_100_000_000: Satellite, 4_300_000_000: AircraftNavigation, 5_800_000_000: WiFiBluetooth,
	} {
		if got := At(hz).Type; got != want {
			t.Errorf("%d Hz is %s, want %s", hz, got, want)
		}
	}
}

// Only public broadcasts may become sound.
func TestPlayable(t *testing.T) {
	weather := 0
	for hz := int64(1e6); hz < 6e9; hz += 12_500 {
		if !Playable(hz) {
			continue
		}
		switch {
		case hz >= 87.5e6 && hz < 108e6:
		case hz >= 162_400_000 && hz <= 162_550_000:
			weather++
		default:
			t.Fatalf("%d Hz can be played", hz)
		}
	}
	if weather != 7 {
		t.Errorf("%d weather channels, want 7", weather)
	}
}

func TestChannel(t *testing.T) {
	for hz, want := range map[int64]int64{
		98_460_000: 98_500_000, 98_549_000: 98_500_000, 162_548_000: 162_550_000, 162_405_000: 162_400_000,
		98_590_000: 98_600_000, 98_570_000: 98_500_000, 98_640_000: 98_700_000, 107_970_000: 107_900_000,
		162_380_000: 0, 121_500_000: 0, 161_975_000: 0,
	} {
		if got, ok := Channel(hz); ok != (want != 0) || ok && got != want {
			t.Errorf("%d Hz belongs to %d (%v), want %d", hz, got, ok, want)
		}
	}
}

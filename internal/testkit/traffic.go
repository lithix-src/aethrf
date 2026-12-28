package testkit

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// Planes returns a valid profile that reads aircraft messages for ten seconds.
func Planes(id string) profile.Profile {
	return profile.Profile{
		ID: id, Title: "Aircraft", Class: profile.AviationADSB, MaxDuration: time.Minute,
		ADSB: &profile.Decode{Seconds: 10, Gains: profile.Gains{LNAGainDB: 32, VGAGainDB: 30}},
	}
}

// Traffic is what the scripted receiver reads: one aircraft that says everything, one that
// only gives its address, and one single message.
func Traffic(from, to time.Time) evidence.Decoded {
	ptr := func(v float64) *float64 { return &v }
	flying, altitude, climb, at := false, 38_000, -832, evidence.At(to)
	return evidence.Decoded{Messages: 13, HeardOnce: 1, Aircraft: []evidence.Aircraft{
		{
			Address: "4840d6", AddressKind: evidence.AddressICAO, Callsign: "KLM1023", Category: "heavy", OnGround: &flying, AltitudeFt: &altitude,
			Latitude: ptr(52.2572), Longitude: ptr(3.91937), PositionAt: &at, SpeedKt: ptr(159.2), TrackDeg: ptr(182.9), ClimbFpm: &climb,
			Messages: 9, FirstHeard: evidence.At(from), LastHeard: evidence.At(to), LevelDB: -21.5,
		},
		{Address: "a0b1c2", AddressKind: evidence.AddressOther, Messages: 3, FirstHeard: evidence.At(from), LastHeard: evidence.At(from), LevelDB: -33},
	}}
}

// Harbor is the same with ships: one that says everything, one that only sent its number, and
// one single message.
func Harbor(from, to time.Time) evidence.Decoded {
	ptr := func(v float64) *float64 { return &v }
	heading, at := 215, evidence.At(to)
	return evidence.Decoded{Messages: 16, HeardOnce: 1, Ships: []evidence.Ship{
		{
			MMSI: "351759000", Kind: evidence.ShipClassA, Name: "EVER DIADEM", Callsign: "3FOF8", IMO: 9134270, Category: "cargo", Status: "under_way_engine",
			Latitude: ptr(48.38163), Longitude: ptr(-123.39538), PositionAt: &at, SpeedKt: ptr(12.3), CourseDeg: ptr(224), HeadingDeg: &heading,
			LengthM: 295, BeamM: 32, DraughtM: ptr(12.2), Destination: "NEW YORK",
			Messages: 11, FirstHeard: evidence.At(from), LastHeard: evidence.At(to), LevelDB: -24.5,
		},
		{MMSI: "338087471", Kind: evidence.ShipClassB, Messages: 4, FirstHeard: evidence.At(from), LastHeard: evidence.At(from), LevelDB: -41},
	}}
}

// read is the healthy behavior of a decoder: it hears its Traffic or Harbor from the first second.
func (r *Receiver) read(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
	start, p := r.Now(), req.Profile
	hear, hz := Traffic, int64(1_090_000_000)
	if p.AIS != nil {
		hear, hz = Harbor, 161_975_000
	}
	second := 0
	if p.ISM != nil {
		house := r.house(req)
		hear, hz = func(_, _ time.Time) evidence.Decoded { return house(second) }, p.ISM.FrequencyHz
	}
	out := evidence.Evidence{
		Mode: r.AsMode, HardwareSerial: r.connected(), StartedAt: start, AppliedGains: r.applied(p.Gains()), Dropouts: new(int),
		Spectrum: Band(hz-2_500_000, liveHz, 625, hz, r.Line),
		Summary:  &evidence.Summary{PeakDB: -40, PeakHz: hz, MedianDB: -80},
	}
	for n := 1; ; n++ {
		select {
		case <-ctx.Done():
			return evidence.Evidence{}, ctx.Err()
		case <-req.Finish:
			return out, nil
		case <-time.After(time.Second):
		}
		out.EndedAt, second = r.Now(), n
		heard := hear(start, out.EndedAt)
		out.Decoded = &heard
		req.Stream.Spectrum(*out.Spectrum)
		req.Decoded(heard)
		if !req.Live && n == p.Reading().Seconds {
			return out, nil
		}
	}
}

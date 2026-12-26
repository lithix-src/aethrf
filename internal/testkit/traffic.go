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

// read is the healthy behavior of a decoder: it hears its Traffic from the first second.
func (r *Receiver) read(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
	start, p := r.Now(), req.Profile
	out := evidence.Evidence{
		Mode: r.AsMode, HardwareSerial: r.connected(), StartedAt: start, AppliedGains: p.Gains(), Dropouts: new(int),
		Spectrum: Band(1_087_500_000, liveHz, 625, 1_090_000_000),
		Summary:  &evidence.Summary{PeakDB: -40, PeakHz: 1_090_000_000, MedianDB: -80},
	}
	for n := 1; ; n++ {
		select {
		case <-ctx.Done():
			return evidence.Evidence{}, ctx.Err()
		case <-req.Finish:
			return out, nil
		case <-time.After(time.Second):
		}
		out.EndedAt = r.Now()
		heard := Traffic(start, out.EndedAt)
		out.Decoded = &heard
		req.Stream.Spectrum(*out.Spectrum)
		req.Decoded(heard)
		if !req.Live && n == p.ADSB.Seconds {
			return out, nil
		}
	}
}

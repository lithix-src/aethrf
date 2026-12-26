package simulated

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// read invents a few aircraft or ships. Their names start with SIM and their numbers belong
// to nobody, so that nobody takes them for real ones, wherever they are copied to.
func (r *Receiver) read(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
	start, frames := r.now(), 0
	invent, hz := traffic, int64(bands.AircraftMessagesHz)
	if req.Profile.AIS != nil {
		invent, hz = harbor, bands.ShipMessagesLowHz
	}
	var last evidence.Decoded
	e, err := r.stream(ctx, req, hz-aroundHz/2, liveBinHz, aroundHz/liveBinHz, func() {
		frames++
		last = invent(start, r.now(), frames)
		if req.Decoded != nil && time.Duration(frames)*frame%time.Second == 0 {
			req.Decoded(last)
		}
	})
	e.Sweeps, e.Dropouts, e.Decoded = 0, new(int), &last
	return e, err
}

// traffic is five aircraft that fly in circles above the middle of the Pacific. The last one
// never says where it is, as some do.
func traffic(start, now time.Time, frames int) evidence.Decoded {
	const count, latitude, longitude = 5, 0.0, -160.0
	out := evidence.Decoded{HeardOnce: 1, Messages: 1}
	for n := range count {
		// Whole minutes for a full circle, so that they are where the clock says.
		period := float64(600 + 240*n)
		angle := 2 * math.Pi * math.Mod(float64(now.UnixMilli())/1000, period) / period
		radius := 0.1 + 0.1*float64(n)
		flying, feet, climb, at := false, 6000+7000*n, 0, evidence.At(now)
		speed := math.Round(2*math.Pi*radius*60/(period/3600)*10) / 10
		// It flies clockwise, so its track is a quarter turn ahead of where it is.
		track := math.Mod(math.Round((angle*180/math.Pi+90)*10)/10, 360)
		a := evidence.Aircraft{
			Address: fmt.Sprintf("0000%02x", n+1), AddressKind: evidence.AddressOther, Callsign: fmt.Sprintf("SIM%d", 101+n), Category: "large",
			OnGround: &flying, AltitudeFt: &feet, SpeedKt: &speed, TrackDeg: &track, ClimbFpm: &climb,
			Messages: 1 + frames, FirstHeard: evidence.At(start), LastHeard: at, LevelDB: float64(-18 - 4*n),
		}
		if n < count-1 {
			lat := math.Round((latitude+radius*math.Cos(angle))*1e5) / 1e5
			lon := math.Round((longitude+radius*math.Sin(angle))*1e5) / 1e5
			a.Latitude, a.Longitude, a.PositionAt = &lat, &lon, &at
		}
		out.Messages += a.Messages
		out.Aircraft = append(out.Aircraft, a)
	}
	return out
}

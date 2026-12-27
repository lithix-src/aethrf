package simulated

import (
	"fmt"
	"math"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// harbor is four ships that sail in circles in the middle of the Pacific, and a buoy. Their
// numbers begin with zeros and the number of a country that does not exist.
func harbor(start, now time.Time, frames int) evidence.Decoded {
	const latitude, longitude = 0.0, -160.0
	at := evidence.At(now)
	out := evidence.Decoded{HeardOnce: 1, Messages: 1}
	add := func(s evidence.Ship, lat, lon float64) {
		lat, lon = math.Round(lat*1e5)/1e5, math.Round(lon*1e5)/1e5
		n := len(out.Ships) + 1
		s.MMSI, s.Latitude, s.Longitude, s.PositionAt = fmt.Sprintf("%09d", n), &lat, &lon, &at
		s.Messages, s.FirstHeard, s.LastHeard, s.LevelDB = 2+frames/n, evidence.At(start), at, float64(-20-5*n)
		out.Messages += s.Messages
		out.Ships = append(out.Ships, s)
	}
	for n, s := range []evidence.Ship{
		{Kind: evidence.ShipClassA, Category: "cargo", LengthM: 294, BeamM: 32, Destination: "SIM HARBOR"},
		{Kind: evidence.ShipClassA, Category: "passenger", LengthM: 140, BeamM: 27, Destination: "SIM ISLAND"},
		{Kind: evidence.ShipClassA, Category: "tug", LengthM: 30, BeamM: 11},
		{Kind: evidence.ShipClassB, Category: "sailing", LengthM: 12, BeamM: 4},
	} {
		// Whole hours for a full circle, so that they are where the clock says.
		period, radius := float64(3600*(n+1)), 0.02+0.02*float64(n)
		angle := 2 * math.Pi * math.Mod(float64(now.UnixMilli())/1000, period) / period
		speed := math.Round(2*math.Pi*radius*60/(period/3600)*10) / 10
		course := math.Mod(math.Round((angle*180/math.Pi+90)*10)/10, 360)
		s.Name, s.SpeedKt, s.CourseDeg = fmt.Sprintf("SIM SHIP %d", n+1), &speed, &course
		if s.Kind == evidence.ShipClassA {
			s.Status = "under_way_engine"
		}
		add(s, latitude+radius*math.Cos(angle), longitude+radius*math.Sin(angle))
	}
	add(evidence.Ship{Kind: evidence.AidToNavigation, Name: "SIM BUOY"}, latitude, longitude)
	return out
}

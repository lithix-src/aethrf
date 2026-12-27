package api

import (
	"testing"

	"github.com/lithix-src/aetherrf/internal/coverage"
	"github.com/lithix-src/aetherrf/internal/journal"
)

// A point never reaches across a gap, and none is lost, while there are fewer gaps than points.
func TestPointsStopAtGaps(t *testing.T) {
	var all []journal.Level
	for i := int64(0); i < 1000; i++ {
		if i < 300 || i >= 420 && i < 423 || i >= 500 {
			all = append(all, journal.Level{From: i * 1000, To: i*1000 + 10, DB: -float64(i % 7)})
		}
	}
	blind := []coverage.Span{{From: 299_500, To: 420_000}, {From: 422_500, To: 500_000}}
	for _, most := range []int{3, 4, 10, 200} {
		points, scans := pointsOf(all, blind, most), 0
		if len(points) > most {
			t.Errorf("%d points, at most %d", len(points), most)
		}
		for _, p := range points {
			scans += p["scans"].(int)
			for _, g := range blind {
				if p["from"].(string) < journal.Stamp(g.From) && p["to"].(string) > journal.Stamp(g.To) {
					t.Errorf("at most %d: %v reaches across %v", most, p, g)
				}
			}
		}
		if scans != len(all) {
			t.Errorf("%d scans, want %d", scans, len(all))
		}
	}
	if points := pointsOf(all, blind, 1); len(points) != 1 || points[0]["scans"] != len(all) {
		t.Errorf("more gaps than points: %v", points)
	}
}

package hackrf

import (
	"testing"
	"time"
)

// A computer that reads slower than the radio sends is noticed within seconds, and so is that it keeps up again.
func TestPace(t *testing.T) {
	var p pace
	at, received := time.Unix(0, 0), 0.0
	for _, one := range []struct {
		speed   float64
		seconds int
		slow    bool
	}{{1, 30, false}, {0.98, 60, false}, {0.8, 15, true}, {1, 15, false}, {20, 5, false}} {
		var slow bool
		for range one.seconds * 100 {
			at, received = at.Add(10*time.Millisecond), received+one.speed/100
			slow = p.slow(at, received)
		}
		if slow != one.slow {
			t.Errorf("at %v times the speed: slow is %v", one.speed, slow)
		}
	}
	if !p.ever.Load() {
		t.Error("forgot that it was too slow once")
	}
}

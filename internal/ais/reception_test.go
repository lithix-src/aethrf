package ais

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/lithix-src/aetherrf/internal/ais/aistest"
)

// share is how many of 40 position reports are read. snrDB is the energy of a bit over the
// noise in one hertz, which does not depend on how wide anything filters.
func share(snrDB, offHz float64) int {
	const noise = 3
	amplitude := noise * math.Sqrt(2*math.Pow(10, snrDB/10)*BitHz/RateHz)
	sent := make([]aistest.Message, 40)
	for k := range sent {
		sent[k] = aistest.Message{Bits: underway, Upper: k%2 == 0, Off: offHz, Amplitude: amplitude}
	}
	d, _ := hear(aistest.IQ(sent, noise, rand.New(rand.NewPCG(1, 2))))
	return d.Decoded().Messages
}

func TestReadsWeakMessages(t *testing.T) {
	// Taking bits for frequencies alone, it read none at 8 dB, and needed 14 dB.
	for _, offHz := range []float64{0, 1200, -3300} {
		t.Run(fmt.Sprint(offHz), func(t *testing.T) {
			t.Parallel()
			if got := share(8, offHz); got < 36 {
				t.Errorf("%d of 40 messages", got)
			} else {
				t.Logf("%d of 40 messages", got)
			}
		})
	}
}

// BenchmarkSecond says how long a second of samples takes.
func BenchmarkSecond(b *testing.B) {
	iq := aistest.IQ(make([]aistest.Message, 17), 3, rand.New(rand.NewPCG(1, 2)))
	for b.Loop() {
		hear(iq)
	}
}

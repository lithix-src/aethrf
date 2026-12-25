package demod

import (
	"math"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

const (
	// heardSNR is what it takes to call something a station. Around 10 dB, speech over FM
	// becomes easy to understand.
	heardSNR = 10
	// What is reported when there is no carrier at all, or no noise.
	lowestSNR, highestSNR = -20, 60

	pilotHz = 19_000
	// How much stronger the pilot is than its surroundings, where nothing is sent.
	pilotAbove = 10
)

// quality judges one second at a time.
//
// The strength of an FM carrier is constant, and that of noise is not. Comparing the second
// and fourth powers of the samples tells how much of each there is, without having to know
// what silence looks like here.
type quality struct {
	n          int
	sum2, sum4 float64
	pilot      [5]goertzel
}

// The pilot's neighbors lie between the mono sound and the stereo part.
var pilotAndNeighbors = [5]float64{pilotHz, 17_300, 17_900, 20_100, 20_700}

type goertzel struct{ s1, s2 float64 }

func (q *quality) add(i, qu, freq []float32, wide bool) (r evidence.Reception, ok bool) {
	for k := range i {
		p := float64(i[k])*float64(i[k]) + float64(qu[k])*float64(qu[k])
		q.sum2 += p
		q.sum4 += p * p
	}
	rate := audioHz
	if wide {
		rate = wideHz
		for k, hz := range pilotAndNeighbors {
			g, c := &q.pilot[k], 2*math.Cos(2*math.Pi*hz/wideHz)
			for _, v := range freq {
				g.s1, g.s2 = float64(v)+c*g.s1-g.s2, g.s1
			}
		}
	}
	if q.n += len(i); q.n < rate {
		return r, false
	}
	r = evidence.Reception{SNRDB: math.Round(q.snr()*10) / 10}
	r.Heard = r.SNRDB >= heardSNR
	r.StereoPilot = wide && r.Heard && q.stereo()
	*q = quality{}
	return r, true
}

func (q *quality) snr() float64 {
	m2, m4 := q.sum2/float64(q.n), q.sum4/float64(q.n)
	carrier := math.Sqrt(max(0, 2*m2*m2-m4))
	noise := m2 - carrier
	if carrier <= 0 {
		return lowestSNR
	}
	if noise <= 0 {
		return highestSNR
	}
	return max(lowestSNR, min(highestSNR, 10*math.Log10(carrier/noise)))
}

func (q *quality) stereo() bool {
	power := func(k int) float64 {
		g, c := q.pilot[k], 2*math.Cos(2*math.Pi*pilotAndNeighbors[k]/wideHz)
		return g.s1*g.s1 + g.s2*g.s2 - c*g.s1*g.s2
	}
	around := 0.0
	for k := 1; k < len(q.pilot); k++ {
		around += power(k) / float64(len(q.pilot)-1)
	}
	return power(0) > around*math.Pow(10, pilotAbove/10.0)
}

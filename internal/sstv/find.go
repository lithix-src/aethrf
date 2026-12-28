package sstv

import "math"

// ms is so many milliseconds in positions of the tape.
func ms(v float64) float64 { return v * toneHz / 1000 }

// header is what comes before each picture: a long tone, and then ten short ones that name the
// mode. It is 600 ms long without its beginning.
type header struct {
	mode *mode
	at   float64 // Where the picture begins.
	miss float64
}

const headerMs = 600

// at reads a header that would end at a position. miss is how far its tones are off.
func (t *tape) header(end float64) (h header, ok bool) {
	near := func(from, long, want, off float64) bool {
		v := t.mean(end-ms(from), long)
		h.miss += math.Abs(v - want)
		return math.Abs(v-want) < off // Never for NaN.
	}
	if !near(20, 10, syncHz, 90) || !near(290, 20, syncHz, 90) || !near(590, 280, callHz, 60) {
		return h, false
	}
	code, ones := 0, 0
	for k := range 8 {
		v := t.mean(end-ms(265-30*float64(k)), 20)
		one := v < 1200
		want := 1300.0
		if one {
			want = 1100
			ones++
			code |= 1 << k
		}
		if h.miss += math.Abs(v - want); math.Abs(v-want) > 90 {
			return h, false
		}
	}
	code &= 1<<7 - 1
	for k := range modes {
		if modes[k].code == code && ones%2 == 0 {
			h.mode, h.at = &modes[k], end
			return h, true
		}
	}
	return h, false
}

// joinBlocks is how many sync pulses in a row show a picture whose beginning was missed.
const joinBlocks = 10

// join looks for sync pulses at even distances after a position. It returns where the first of them is.
func (t *tape) join(after int) (m *mode, at float64) {
	best := 1290.0
	for k := range modes {
		one := &modes[k]
		start := float64(t.end()) - ms(one.block*(joinBlocks+1))
		if start < float64(max(t.from, after)) {
			continue
		}
		for shift := 0.0; shift < one.block; shift++ {
			sum, worst := 0.0, 0.0
			for n := range joinBlocks {
				v := t.mean(start+ms(shift+one.block*float64(n)), one.sync)
				sum += v
				worst = max(worst, v)
			}
			if sum /= joinBlocks; sum < best && worst < 1450 {
				best, m, at = sum, one, start+ms(shift)
			}
		}
	}
	return m, at
}

// pulse finds the sync pulse near a position. deep says how much lower it is than what is beside
// it, in Hz.
func (t *tape) pulse(m *mode, near, within float64) (at, deep float64) {
	low, high, where := math.Inf(1), 0.0, near
	for d := -within; d <= within; d++ {
		v := t.mean(near+d, m.sync)
		if math.IsNaN(v) {
			continue
		}
		high = max(high, v)
		if v < low {
			low, where = v, near+d
		}
	}
	if low > 1330 {
		return near, 0
	}
	// The lowest point is flat, and its middle is between the two sides.
	a, b := t.mean(where-3, m.sync), t.mean(where+3, m.sync)
	if d := a + b - 2*low; d > 1 {
		where += 1.5 * (a - b) / d
	}
	return where, high - low
}

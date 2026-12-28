package atsc

import (
	"math"
	"sync"
)

const (
	groups    = 32 // Parts of the search window, each of which has the segment sync at one place.
	each      = 40 // Segments in one part.
	fastest   = 40 // The most that the clock may be wrong, in millionths.
	strongest = 16 // Echoes that the first look at the channel tells apart.
)

// window is how many symbols the search looks at: four fields.
const window = groups * each * segment

// findPilot returns how far the pilot is from where it should be, in Hz, and how clearly it
// stands out of what is around it. x has the middle of the channel at 0 Hz.
func findPilot(x []complex64, rate float64) (off, clean float64) {
	const n = 1 << 16
	f := newFFT(n)
	sum := make([]float64, n)
	buf := make([]complex64, n)
	for ; len(x) >= n; x = x[n:] {
		copy(buf, x)
		f.forward(buf)
		for i, v := range buf {
			sum[i] += float64(square(v))
		}
	}
	hz := func(i int) float64 { return float64(i) * rate / n }
	const span = 60e3
	best, total, count := 0, 0.0, 0
	for i := int((pilotHz - span) / rate * n); hz(i) <= pilotHz+span; i++ {
		v := sum[(i+n)%n]
		total += v
		count++
		if best == 0 || v > sum[(best+n)%n] {
			best = i
		}
	}
	return hz(best) - pilotHz, sum[(best+n)%n] / total * float64(count)
}

// findClock looks for the segment sync, which comes back every 832 symbols if the clock is
// right. It returns how wrong the clock is, in millionths, and where a segment begins.
func findClock(x []complex64) (ppm float64, at int, clean float64) {
	sums := make([][]complex64, groups)
	for g := range sums {
		sums[g] = make([]complex64, segment)
		for s := range each {
			from := x[(g*each+s)*segment:]
			for i := range sums[g] {
				if (g*each+s)*segment+i+3 < len(x) {
					sums[g][i] += from[i] - from[i+1] - from[i+2] + from[i+3]
				}
			}
		}
	}
	for try := -fastest * 4.0; try <= fastest*4; try++ {
		wrong := try / 4
		all := make([]float32, segment)
		for g, p := range sums {
			slip := int(math.Round((float64(g) + 0.5) * each * segment * wrong * 1e-6))
			for i := range all {
				all[i] += square(p[((i+slip)%segment+segment)%segment])
			}
		}
		var sum float64
		best := 0
		for i, v := range all {
			sum += float64(v)
			if v > all[best] {
				best = i
			}
		}
		if c := float64(all[best]) / sum * segment; c > clean {
			ppm, at, clean = wrong, best, c
		}
	}
	return ppm, at, clean
}

// findField returns where a field sync begins: at, or some segments later.
func findField(x []complex64, at int) (start int, clean float64) {
	want := lead()[4 : 4+511]
	var sum, best float64
	n := 0
	for from := at; from+known < len(x) && n < field; from += segment {
		var v complex64
		for i, w := range want {
			v += x[from+4+i] * complex(w, 0)
		}
		p := float64(square(v))
		sum += p
		n++
		if p > best {
			best, start = p, from
		}
	}
	return start, best / (sum - best) * float64(n-1)
}

// ideal is what the receiver's own filter makes of a single symbol on a channel without echoes,
// at the symbols around it, if it is `late` symbols late. The upper sideband alone is left of
// it, so it is complex.
func ideal(late float64, r *resampler) []complex64 {
	h := make([]complex64, points)
	for i := range h {
		hz := float64((i+points/2)%points-points/2) / points * SymbolRate
		var v complex64
		for _, f := range []float64{hz, hz + SymbolRate} { // What is above the half comes back below.
			v += turn(-late*f/SymbolRate) * complex(float32(sent(f)*r.passes(f+pilotHz)/points), 0)
		}
		h[i] = v
	}
	f := newFFT(points)
	f.inverse(h)
	return h
}

// sent is how much the station sends of a frequency, counted from its pilot.
func sent(f float64) float64 {
	const edge = 0.309441e6
	var v float64
	switch {
	case f < -edge || f > SymbolRate/2+edge:
	case f < edge:
		v = (1 + math.Sin(math.Pi/2*f/edge)) / 2
	case f < SymbolRate/2-edge:
		v = 1
	default:
		v = (1 - math.Sin(math.Pi/2*(f-SymbolRate/2)/edge)) / 2
	}
	return math.Sqrt(v)
}

// compare says how much the known sequence of a field that starts at `at` is in x, at each place
// around where it should be. Place i is i-before symbols late.
func compare(x []complex64, at int) []complex64 {
	seen := make([]complex64, block)
	for i := range seen {
		for k, w := range lead()[4 : 4+511] {
			if j := at + 4 + k + i - before; j >= 0 && j < len(x) {
				seen[i] += x[j] * complex(w/25/511, 0)
			}
		}
	}
	return seen
}

// drift returns by how much the clock is still wrong, in millionths. at is the last start of a
// field in x. The carrier stands still, so what turns between two fields is the middle of the
// channel, a quarter of a turn for each symbol.
func drift(x []complex64, at int) float64 {
	first := at % (field * segment)
	if first < before {
		first += field * segment
	}
	if first >= at {
		return 0
	}
	var turned complex64
	b := compare(x, at)
	for i, a := range compare(x, first) {
		if i > before-early && i < before+latest {
			turned += mul(b[i], conj(a))
		}
	}
	late := math.Atan2(float64(imag(turned)), float64(real(turned))) / (math.Pi / 2)
	return -late / float64(at-first) * 1e6
}

// answer works out how the channel answers a single symbol, from the known starts of fields, of
// which the last is at `at`. It takes out the strongest echo that explains what is there, again and again.
func answer(x []complex64, at int, like *[parts]path) []complex64 {
	seen := make([]complex64, block)
	fields := 0
	for ; at >= before; at -= field * segment {
		fields++
		for i, v := range compare(x, at) {
			seen[i] += v
		}
	}
	for i := range seen {
		seen[i] /= complex(float32(fields), 0)
	}
	h := make([]complex64, block)
	var first float32
	for n := range strongest {
		peak := before - early
		for i, v := range seen[:before+latest] {
			if i < before-early {
				continue
			}
			if square(v) > square(seen[peak]) {
				peak = i
			}
		}
		var best float32
		var of *path
		var by complex64
		at := 0
		for try := peak - 1; try <= peak+1; try++ {
			for p := range like {
				if k := like[p].in(seen, try); square(k)*like[p].power > best {
					best, of, by, at = square(k)*like[p].power, &like[p], k, try
				}
			}
		}
		if n == 0 {
			first = best
		} else if best < first/weakest {
			break
		}
		for i := range of.seen {
			if j := at + i - around; j >= 0 && j < len(seen) {
				seen[j] -= mul(by, of.seen[i])
			}
		}
		for i := range h {
			h[i] += mul(by, of.answer[(i-at+points)%points])
		}
	}
	return h
}

const (
	parts   = 32 // Of a symbol, by which echoes can be apart.
	around  = 24 // Symbols on either side of an echo in which it is seen.
	weakest = 200
	early   = 60
	latest  = 240 // Symbols, 22 µs. Later echoes are left to the equalizer.
)

// path is what one echo that is a part of a symbol late looks like.
type path struct {
	answer []complex64
	seen   [2*around + 1]complex64 // To the comparison with the known sequence.
	power  float32
}

func newPath(alike []complex64, late float64, r *resampler) path {
	p := path{answer: ideal(late, r)}
	for i := range p.seen {
		for lag := -510; lag <= 510; lag++ {
			p.seen[i] += p.answer[(i-around-lag+points)%points] * alike[lag+510]
		}
		p.power += square(p.seen[i])
	}
	return p
}

// newPaths takes a while, and is the same for as long as the rate is.
func newPaths(r *resampler) *[parts]path {
	want := lead()[4 : 4+511]
	alike := make([]complex64, 1021) // How much the sequence looks like itself, moved.
	for i := range alike {
		alike[i] = complex(auto(want, i-510), 0)
	}
	var like [parts]path
	var all sync.WaitGroup
	for p := range like {
		all.Go(func() { like[p] = newPath(alike, float64(p)/parts-0.5, r) })
	}
	all.Wait()
	return &like
}

// in returns how much of the path is in what was seen, if it is at that place.
func (p *path) in(seen []complex64, at int) (v complex64) {
	for i, w := range p.seen {
		if j := at + i - around; j >= 0 && j < len(seen) {
			v += mul(seen[j], conj(w))
		}
	}
	return v / complex(p.power, 0)
}

// auto is how much a sequence looks like itself, moved by lag.
func auto(s []float32, lag int) float32 {
	if lag < 0 {
		lag = -lag
	}
	var v float32
	for i := lag; i < len(s); i++ {
		v += s[i] * s[i-lag]
	}
	return v / float32(len(s)) / 25
}

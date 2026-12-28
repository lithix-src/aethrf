package atsc

const (
	block  = 1024      // Symbols that the equalizer takes at a time.
	points = 2 * block // Its transform. Its filter is as long as a block.
	before = 256       // Of the filter's taps, how many see what comes later.
)

// equalizer undoes echoes. Its filter is one complex number for each frequency, first worked out
// from the known start of a field, and then improved with every block, because a decided symbol
// tells how far off the value was.
type equalizer struct {
	fft   *fft
	eye   *fft // Of look, which works at the same time.
	real  *realFFT
	line  []float32 // Of the real transforms.
	w     []complex64
	x     []complex64 // The last two blocks.
	power []float32
	by    []float32 // What weigh found.
	y, e  []complex64
	turns int
}

func newEqualizer() *equalizer {
	return &equalizer{fft: newFFT(points), eye: newFFT(points), real: newRealFFT(points), line: make([]float32, points), w: make([]complex64, points), x: make([]complex64, points),
		power: make([]float32, points), by: make([]float32, points), y: make([]complex64, points), e: make([]complex64, points)}
}

// learn works the filter out from the channel's answer to one symbol, h[i] being i-before
// symbols later. noise is its share of the power.
func (q *equalizer) learn(h []complex64, noise float32) {
	clear(q.w)
	for i, v := range h {
		q.w[(i-before+points)%points] = v
	}
	q.fft.forward(q.w)
	var all float32
	for _, v := range q.w {
		all += square(v)
	}
	floor := noise * all / points * 2
	h2 := append([]complex64(nil), q.w...)
	for f, v := range h2 {
		// Both halves of the spectrum carry the same real symbols.
		q.w[f] = conj(v) * complex(2/(square(v)+square(h2[(points-f)%points])+floor)/points, 0)
	}
	q.constrain()
	clear(q.power)
	q.turns = 0
}

func square(v complex64) float32 { return real(v)*real(v) + imag(v)*imag(v) }

// constrain cuts the filter to the taps that a block allows. Tap k sees the symbol k-before
// blocks ago.
func (q *equalizer) constrain() {
	copy(q.e, q.w)
	q.fft.inverse(q.e)
	const scale = 1.0 / points
	for i, v := range q.e {
		// Kept are the taps from -before to block-before.
		if i >= block-before && i < points-before {
			q.e[i] = 0
		} else {
			q.e[i] = v * complex(scale, 0)
		}
	}
	copy(q.w, q.e)
	q.fft.forward(q.w)
}

// look takes a block of symbols and transforms it with the one before. It does not need the filter,
// so it can be ahead of it.
func (q *equalizer) look(in, seen []complex64) {
	copy(q.x, q.x[block:])
	copy(q.x[block:], in)
	copy(seen, q.x)
	q.eye.forward(seen)
}

// run gives out the block that began `before` symbols earlier than the one that was seen.
func (q *equalizer) run(seen []complex64, out []float32) {
	for f, v := range seen {
		q.y[f] = mul(q.w[f], v)
	}
	q.real.inverse(q.y, q.line)
	copy(out, q.line[block-before:]) // What is imaginary is not the signal.
}

// improve moves the filter by the error of the block that run gave out last.
func (q *equalizer) improve(seen []complex64, wrong []float32, rate float32) {
	clear(q.line)
	copy(q.line[block-before:], wrong)
	q.real.forward(q.line, q.e)
	// How strong each frequency is changes slowly, so not every block is measured.
	if q.turns%8 == 0 {
		q.weigh(seen)
	}
	by := q.by[:len(seen)]
	for f, v := range seen {
		d, k := mul(conj(v), q.e[f]), rate*by[f]
		q.w[f] += complex(real(d)*k, imag(d)*k)
	}
	if q.turns++; q.turns%8 == 0 {
		q.constrain()
	}
}

// weigh works out how much each frequency may learn: less where there is more power.
func (q *equalizer) weigh(seen []complex64) {
	first := q.power[1] == 0
	var mean float32
	for f, v := range seen {
		p := square(v)
		if first {
			q.power[f] = p
		} else {
			q.power[f] += (p - q.power[f]) / 8
		}
		mean += q.power[f]
	}
	mean /= points * 20
	for f, p := range q.power {
		q.by[f] = 1 / ((p + mean) * points)
	}
}

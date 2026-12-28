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
	w     []complex64
	x     []complex64 // The last two blocks.
	seen  []complex64 // Their transform.
	power []float32
	y, e  []complex64
	turns int
}

func newEqualizer() *equalizer {
	return &equalizer{fft: newFFT(points), w: make([]complex64, points), x: make([]complex64, points), seen: make([]complex64, points),
		power: make([]float32, points), y: make([]complex64, points), e: make([]complex64, points)}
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

// run takes a block of symbols and gives out the one that began `before` symbols earlier.
func (q *equalizer) run(in []complex64, out []float32) {
	copy(q.x, q.x[block:])
	copy(q.x[block:], in)
	copy(q.seen, q.x)
	q.fft.forward(q.seen)
	for f, v := range q.seen {
		q.y[f] = mul(q.w[f], v)
	}
	q.fft.inverse(q.y)
	for i := range out {
		out[i] = real(q.y[block-before+i])
	}
}

// improve moves the filter by the error of the block that run gave out last.
func (q *equalizer) improve(wrong []float32, rate float32) {
	clear(q.e)
	for i, v := range wrong {
		q.e[block-before+i] = complex(v, 0)
	}
	q.fft.forward(q.e)
	first := q.power[1] == 0
	for f, v := range q.seen {
		p := square(v)
		if first {
			q.power[f] = p
		} else {
			q.power[f] += (p - q.power[f]) / 32
		}
	}
	var mean float32
	for _, p := range q.power {
		mean += p
	}
	mean /= points * 20
	for f, v := range q.seen {
		q.w[f] += mul(conj(v), q.e[f]) * complex(rate/(q.power[f]+mean)/points, 0)
	}
	if q.turns++; q.turns%8 == 0 {
		q.constrain()
	}
}

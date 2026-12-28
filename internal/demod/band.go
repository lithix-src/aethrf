package demod

// Band moves what lies around a frequency to the middle and keeps a part on either side of
// it, for a decoder that takes in everything there at once.
type Band struct {
	front  front
	third  *fir // Only for a narrow one.
	i4, q4 []float32
}

// The rates of what a Band returns. A wide one keeps 400 kHz on either side, and a narrow
// one 90 kHz.
const (
	WideRateHz   = 1_000_000
	NarrowRateHz = 250_000

	bandFirstHz = 2_000_000
)

// NewBand prepares for samples that are tuned with CenterHz of the frequency.
func NewBand(wide bool) *Band {
	b := &Band{front: newFront(offsetHz)}
	b.front.first = lowPass(47, 900_000, RateHz, RateHz/bandFirstHz)
	b.front.second = lowPass(73, 480_000, bandFirstHz, bandFirstHz/WideRateHz)
	if !wide {
		b.third = lowPass(121, 115_000, WideRateHz, WideRateHz/NarrowRateHz)
	}
	return b
}

// Add takes samples and returns the new ones. A full-scale carrier has the length 1. They
// are overwritten by the next call.
func (b *Band) Add(iq []byte) (i, q []float32) {
	i, q = b.front.add(iq)
	if b.third == nil {
		return i, q
	}
	b.i4, b.q4 = b.third.complex(i, q, b.i4[:0], b.q4[:0])
	return b.i4, b.q4
}

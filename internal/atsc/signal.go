// Package atsc turns the samples of a television channel into a transport stream. It reads
// ATSC 1.0, the American standard that cannot be encrypted, and does nothing with pictures.
//
// The samples go through four steps. The front finds the carrier and the clock and makes
// symbols. The equalizer takes echoes out of them. The trellis decoder turns symbols into
// bytes, and the packet decoder corrects these and says which packets are right.
package atsc

// Of the standard, A/53 part 2.
const (
	SymbolRate = 4_500_000.0 / 286 * 684 // Of real symbols, about 10.76 million a second.
	segment    = 832                     // Symbols, of which the first 4 are the segment sync.
	field      = 313                     // Segments, of which the first is the field sync.
	pilotLevel = 1.25                    // Added to each symbol, which makes the carrier.
	known      = 728                     // Symbols of a field sync that never change, but for the middle of 3 parts.
	pilotHz    = -(3e6 - (6e6-SymbolRate/2)/2)
)

// lead is the known start of a field sync: the segment sync, 511 pseudo-random symbols and three
// times 63, of which the second changes its sign with every field. Here it has the one of the first.
func lead() []float32 {
	out := make([]float32, 0, known)
	put := func(bits []byte) {
		for _, b := range bits {
			if b == 1 {
				out = append(out, 5)
			} else {
				out = append(out, -5)
			}
		}
	}
	short := sequence([]byte{1, 1, 1, 0, 0, 1}, 63, 5, 6)
	put([]byte{1, 0, 0, 1})
	put(sequence([]byte{0, 0, 0, 0, 0, 0, 0, 1, 0}, 511, 2, 3, 5, 6, 8, 9))
	put(short)
	put(short)
	put(short)
	return append(out, -5, -5, -5, -5, 5, -5, 5, -5, -5, 5, -5, 5, 5, -5, 5, -5, -5, 5, -5, 5, 5, -5, 5, -5)[:known]
}

// sequence continues bits, where each is the sum of those that far back.
func sequence(start []byte, n int, back ...int) []byte {
	out := append(make([]byte, 0, n), start...)
	for len(out) < n {
		var b byte
		for _, k := range back {
			b ^= out[len(out)-k]
		}
		out = append(out, b)
	}
	return out
}

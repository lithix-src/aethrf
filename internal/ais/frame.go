package ais

// Lengths in bits.
const (
	checksum = 16
	longest  = 424
	flagTail = 7 // Of a flag, by the time its last bit shows that it was one.
)

// ChecksumBits is how long the checksum of a message is.
const ChecksumBits = checksum

// framer finds messages in a row of bits: between two flags, with a checksum at the end.
type framer struct {
	bits   [longest + checksum + flagTail]byte
	n      int
	ones   int
	inside bool
}

// bit takes the next one: whether the line stayed the same, which means 1. It returns a
// message that ends here and whose checksum is right, as one bit in each byte, and otherwise
// nil.
func (f *framer) bit(one bool) []byte {
	if one {
		if f.ones++; f.ones > 6 {
			f.inside = false // No message has so many.
		}
		f.add(1)
		return nil
	}
	ones := f.ones
	f.ones = 0
	switch {
	case ones == 5:
		return nil // It was put in only so that a message never looks like a flag.
	case ones != 6:
		f.add(0)
		return nil
	}
	// A flag. It ends one message and starts the next.
	whole, n := f.inside, f.n-flagTail
	f.inside, f.n = true, 0
	if !whole || n <= checksum || n%8 != 0 || !sound(f.bits[:n]) {
		return nil
	}
	return inOrder(f.bits[:n-checksum])
}

func (f *framer) add(bit byte) {
	if !f.inside {
		return
	}
	if f.n == len(f.bits) {
		f.inside = false
		return
	}
	f.bits[f.n] = bit
	f.n++
}

// sound reports whether the checksum at the end fits what is before it.
func sound(bits []byte) bool {
	crc := uint16(0xffff)
	for _, b := range bits {
		if (crc^uint16(b))&1 != 0 {
			crc = crc>>1 ^ 0x8408
		} else {
			crc >>= 1
		}
	}
	return crc == 0xf0b8 // What always remains if nothing is wrong.
}

// inOrder turns each group of eight around, because they are sent with the last bit first.
func inOrder(bits []byte) []byte {
	out := make([]byte, len(bits))
	for k := range bits {
		out[k] = bits[k^7]
	}
	return out
}

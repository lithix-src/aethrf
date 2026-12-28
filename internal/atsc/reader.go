package atsc

// reader turns equalized symbols into packets. It follows the place in the field by itself,
// because it works on what the equalizer gave out before.
type reader struct {
	at      int       // Of the next symbol, in its field.
	part    []float32 // The segment so far.
	synced  bool      // Whether a field began.
	bytes   *bytesOf
	packets *packets
}

func newReader(at int) *reader { return &reader{at: at, bytes: newBytes(), packets: newPackets()} }

// read appends the packets that are whole with these symbols to out.
func (r *reader) read(values []float32, out []byte) []byte {
	for len(values) > 0 {
		in := r.at % segment
		n := min(segment-in, len(values))
		if len(r.part) == in { // Not in a segment whose beginning was missed.
			r.part = append(r.part, values[:n]...)
		}
		values = values[n:]
		number := r.at / segment
		r.at = (r.at + n) % (field * segment)
		if in+n < segment {
			continue
		}
		if len(r.part) == segment {
			switch {
			case number == 0:
				r.synced = true
			case r.synced:
				r.bytes.push(number-1, r.part[4:])
				if done := r.bytes.field(); done != nil {
					out = r.packets.field(done, out)
				}
			}
		}
		r.part = r.part[:0]
	}
	return out
}

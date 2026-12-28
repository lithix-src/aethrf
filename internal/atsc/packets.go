package atsc

const (
	packetSize = 188
	coded      = 207 // Bytes of a packet with its 20 for correction, and without its sync byte.
	branches   = 52
	spread     = (branches - 1) * branches * 4 // How far the sender spreads what belongs together.
	kept       = spread + coded                // Of the last field: what is still incomplete, and a packet begun before it.
)

// packets puts the bytes of fields back into order, corrects them and makes packets.
type packets struct {
	bytes []byte // In their first order. It begins `kept` bytes before the field.
	at    int    // Where the next packet begins in them.
	place int    // Its number in its field.
	noise []byte // What the sender added to make the signal look random, for a whole field.
	fresh bool   // Nothing came before the first field, so its first packets are not whole.

	Right, Wrong int
}

func newPackets() *packets {
	p := &packets{bytes: make([]byte, kept+perField), noise: make([]byte, 312*(packetSize-1)), at: kept, fresh: true}
	state := uint16(0x018f)
	for i := range p.noise {
		for bit, from := range []int{15, 13, 12, 9, 5, 4, 3, 2} {
			p.noise[i] |= byte(state>>from&1) << bit
		}
		if state&1 == 1 {
			state = (state^0xa638)>>1 | 0x8000
		} else {
			state >>= 1
		}
	}
	return p
}

// field takes the bytes of one and appends what is whole now to out, 188 bytes each. A packet
// that cannot be corrected has the bit that says so.
func (p *packets) field(in, out []byte) []byte {
	copy(p.bytes, p.bytes[perField:])
	for n, v := range in {
		p.bytes[kept+n-n%branches*branches*4] = v
	}
	if p.fresh {
		p.fresh = false
	} else {
		p.at -= perField
	}
	for ; p.at+coded <= kept+perField-spread; p.at += coded {
		word := p.bytes[p.at:][:coded]
		ok := correct(word)
		noise := p.noise[p.place*(packetSize-1):][:packetSize-1]
		if p.place++; p.place == 312 {
			p.place = 0
		}
		out = append(out, 0x47)
		for i, v := range word[:packetSize-1] {
			out = append(out, v^noise[i])
		}
		if ok {
			p.Right++
		} else {
			p.Wrong++
			out[len(out)-packetSize+1] |= 0x80
		}
	}
	return out
}

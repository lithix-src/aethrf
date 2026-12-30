package atsc

import "sync"

const (
	packetSize = 188
	coded      = 207 // Bytes of a packet with its 20 for correction, and without its sync byte.
	branches   = 52
	spread     = (branches - 1) * branches * 4 // How far the sender spreads what belongs together.
	kept       = spread + coded                // Of the last field: what is still incomplete, and a packet begun before it.
)

// packets puts the bytes of fields back into order, corrects them and makes packets.
type packets struct {
	bytes []byte    // In their first order. It begins `kept` bytes before the field.
	at    int       // Where the next packet begins in them.
	place int       // Its number in its field.
	noise []byte    // What the sender added to make the signal look random, for a whole field.
	right [312]bool // Whether each packet that is whole now is right, by its number in its field.
	fresh bool      // Nothing came before the first field, so its first packets are not whole.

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

// correct repairs every packet that is whole now. A damaged one takes long, and a whole field of them
// comes at once, so several processors share them.
func (p *packets) correct() {
	const share = 39 // An eighth of a field.
	var all sync.WaitGroup
	place := p.place
	for from := p.at; from+coded <= kept+perField-spread; from += share * coded {
		first := place
		all.Go(func() {
			for i := range share {
				if at := from + i*coded; at+coded <= kept+perField-spread {
					p.right[(first+i)%len(p.right)] = correct(p.bytes[at:][:coded])
				}
			}
		})
		place += share
	}
	all.Wait()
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
	p.correct()
	for ; p.at+coded <= kept+perField-spread; p.at += coded {
		word := p.bytes[p.at:][:coded]
		ok := p.right[p.place]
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

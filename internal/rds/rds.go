// Package rds reads the text that FM stations send beside their sound (RDS, in the form that
// the United States call RBDS): the station's name, its kind of program and what is playing.
// It is pure: the demodulated signal goes in, and what the station says comes out.
//
// Nothing is guessed. A piece whose check fails is thrown away and not repaired, and text
// counts only after each part of it came twice in the same form.
package rds

import (
	"fmt"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// The check that every block of 16 bits ends with. What is left over says which of the four
// blocks of a group it is.
const (
	blockBits = 26
	generator = 0x5B9
)

// marks are the blocks A, B, C, D and the other form of C.
var marks = [5]uint16{0x0FC, 0x198, 0x168, 0x1B4, 0x350}

func check(data uint16) uint16 {
	r := uint32(data) << 10
	for k := 25; k >= 10; k-- {
		if r&(1<<k) != 0 {
			r ^= generator << (k - 10)
		}
	}
	return uint16(r) //nolint:gosec // Ten bits are left.
}

// lostAfter is how many bad blocks in a row mean that it no longer knows where blocks begin.
const lostAfter = 12

// Decoder reads one station.
type Decoder struct {
	bits  *bits
	last  uint32 // The last 26 bits.
	count int    // Bits since the last block ended.

	known bool // Where blocks begin.
	next  int  // Which block comes, 0 to 3.
	bad   int  // Blocks in a row that failed.
	// While it is not known, the last good block, and how many bits ago it was.
	seen, ago int

	group [4]uint16
	whole bool // No block of this group failed.
	text  text
}

// New prepares to read a station.
func New() *Decoder { return &Decoder{bits: newBits(), seen: -1, text: newText()} }

// Add takes the demodulated signal at RateHz. Its strength does not matter.
func (d *Decoder) Add(freq []float32) { d.bits.add(freq, d.bit) }

// Said is what the station says about itself now.
func (d *Decoder) Said() evidence.Said { return d.text.said() }

// blockOf says which block the last 26 bits are, or -1.
func (d *Decoder) blockOf() int {
	left := uint16(d.last&0x3FF) ^ check(uint16(d.last>>10)) //nolint:gosec // The upper 16 of 26 bits.
	for k, m := range marks {
		if left == m {
			if k == 4 {
				return 2
			}
			return k
		}
	}
	return -1
}

func (d *Decoder) bit(b uint32) {
	d.last = (d.last<<1 | b) & (1<<blockBits - 1)
	if !d.known {
		d.search()
		return
	}
	if d.count++; d.count < blockBits {
		return
	}
	d.count = 0
	if d.blockOf() == d.next {
		d.bad = 0
		d.group[d.next] = uint16(d.last >> 10) //nolint:gosec // As above.
	} else {
		d.whole = false
		if d.bad++; d.bad >= lostAfter {
			d.known, d.seen = false, -1
			return
		}
	}
	if d.next = (d.next + 1) % 4; d.next == 0 {
		if d.whole {
			d.text.add(d.group)
		}
		d.whole = true
	}
}

// search looks for two good blocks at the right distance. One alone is often chance.
func (d *Decoder) search() {
	d.ago++
	k := d.blockOf()
	if k < 0 {
		return
	}
	if d.seen >= 0 && d.ago%blockBits == 0 && d.ago <= 4*blockBits && (d.seen+d.ago/blockBits)%4 == k {
		d.known, d.next, d.count, d.bad, d.whole = true, (k+1)%4, 0, 0, k == 3
		return
	}
	d.seen, d.ago = k, 0
}

// CallSign works out the call sign from a station's number, by the rule of the United
// States for four letters. It is empty for numbers that the rule does not cover.
func CallSign(id uint16) string {
	switch {
	case id>>8 == 0xAF:
		id <<= 8
	case id>>12 == 0xA:
		id = id<<4&0xF000 | id&0xFF
	}
	const each = 26 * 26 * 26
	first, n := "K", int(id)-0x1000
	if n >= each {
		first, n = "W", n-each
	}
	if n < 0 || n >= each {
		return ""
	}
	return fmt.Sprintf("%s%c%c%c", first, 'A'+n/676, 'A'+n/26%26, 'A'+n%26)
}

package atsc

import "math"

// trellis is one of the twelve decoders that take turns with the symbols. It keeps for each of
// its four states the best way there, 32 symbols long with two bits each.
type trellis struct {
	cost [4]float32
	path [4]uint64
	last byte // The upper bit of the symbol before, which the sender mixed in.
}

const depth = 32 // Symbols that a path holds. The oldest comes out.

// push takes the value of a symbol and returns the two bits of the one that came 31 earlier.
// It has no branches, because a processor cannot foresee any of them here.
func (t *trellis) push(v float32) byte {
	// The eight levels are four pairs that are far apart. The decoder picks the pair, and the
	// nearer one of it is right.
	n0, u0 := nearer(v + 3)
	n1, u1 := nearer(v + 1)
	n2, u2 := nearer(v - 1)
	n3, u3 := nearer(v - 3)
	// State s1 s0 sends s0 as the lowest bit, and becomes s0, s1^bit.
	c, p := &t.cost, &t.path
	c0, p0 := better(c[0]+n0, c[2]+n2, p[0]<<2|u0, p[2]<<2|u2|1)
	c1, p1 := better(c[0]+n2, c[2]+n0, p[0]<<2|u2|1, p[2]<<2|u0)
	c2, p2 := better(c[1]+n1, c[3]+n3, p[1]<<2|u1, p[3]<<2|u3|1)
	c3, p3 := better(c[1]+n3, c[3]+n1, p[1]<<2|u3|1, p[3]<<2|u1)
	t.cost = [4]float32{0, c1 - c0, c2 - c0, c3 - c0}
	t.path = [4]uint64{p0, p1, p2, p3}
	// After so many symbols all four paths have the same beginning.
	out := byte(p0 >> 62)
	was := out >> 1
	out = (was^t.last)<<1 | out&1
	t.last = was
	return out
}

// nearer returns how far x is from the nearer of -4 and 4, squared, and 2 if it is the upper one.
func nearer(x float32) (float32, uint64) {
	above := uint64(^math.Float32bits(x) >> 31)
	x = math.Float32frombits(math.Float32bits(x)&^(1<<31)) - 4
	return x * x, above << 1
}

func better(a, b float32, p, q uint64) (float32, uint64) {
	pick := uint64(int64(int32(math.Float32bits(b-a))) >> 31) // All ones if b is less.
	return min(a, b), p&^pick | q&pick
}

const (
	perField = 312 * 207 // Bytes in a field, before they are corrected.
	eachOf   = perField / 12
)

// bytesOf turns the equalized symbols of data into bytes. Twelve decoders share them, and each
// segment begins with the fourth decoder after the one that the last began with.
type bytesOf struct {
	of    [12]trellis
	part  [12]byte // The bits of a byte so far.
	count [12]int  // Symbols that came out of each in this field.
	now   []byte   // The field being filled, and the next one, which some decoders reach earlier.
	next  []byte
}

func newBytes() *bytesOf {
	b := &bytesOf{now: make([]byte, perField), next: make([]byte, perField)}
	for i := range b.count {
		b.count[i] = 1 - depth
	}
	return b
}

// push takes the data of segment number `at` of a field, from 0.
func (b *bytesOf) push(at int, values []float32) {
	k := at % 3 * 4
	for _, v := range values {
		two := b.of[k].push(v)
		n := b.count[k]
		b.count[k]++
		if n >= 0 {
			b.part[k] = b.part[k]<<2 | two
			if n%4 == 3 {
				if n /= 4; n < eachOf {
					b.now[placeOf(n, k)] = b.part[k]
				} else {
					b.next[placeOf(n-eachOf, k)] = b.part[k]
				}
			}
		}
		if k++; k == 12 {
			k = 0
		}
	}
}

// field returns the bytes of a field once all are there, which is a little into the next one.
func (b *bytesOf) field() []byte {
	for _, n := range b.count {
		if n < 4*eachOf {
			return nil
		}
	}
	for i := range b.count {
		b.count[i] -= 4 * eachOf
	}
	b.now, b.next = b.next, b.now
	return b.next
}

// placeOf returns where byte n of decoder k belongs. The sender deals its bytes out in turn,
// beginning with the decoder that is first in the segment where a byte starts.
func placeOf(n, k int) int {
	first := n * 4 / 69 % 3 * 4
	return 12*n + (k-first+12)%12
}

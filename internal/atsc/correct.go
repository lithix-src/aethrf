package atsc

import "encoding/binary"

// Reed and Solomon's code: 20 extra bytes find and correct up to 10 wrong ones.
const parity = 20

var (
	powers [512]byte // Of 2, in the field with 256 elements.
	logs   [256]int
	leaves [256]rest // What a byte leaves when it is divided, 20 places further on.
)

// rest is what remains of a word that is divided by the polynomial of the code: 20 bytes, the first
// one highest. A word without errors leaves nothing.
type rest struct {
	a, b uint64
	c    uint32
}

func init() {
	v := 1
	for i := range 255 {
		powers[i], powers[i+255], logs[v] = byte(v), byte(v), i
		if v <<= 1; v > 255 {
			v ^= 0x11d
		}
	}
	// The polynomial has the first 20 powers as its roots.
	of := [parity + 1]byte{1}
	for r := range parity {
		for i := r + 1; i > 0; i-- {
			of[i] ^= times(of[i-1], powers[r])
		}
	}
	for b := range leaves {
		var by [parity]byte
		for i := range by {
			by[i] = times(byte(b), of[i+1])
		}
		leaves[b] = rest{binary.BigEndian.Uint64(by[:]), binary.BigEndian.Uint64(by[8:]), binary.BigEndian.Uint32(by[16:])}
	}
}

// divide returns what a word leaves. Nearly every word has no errors, and this finds that out with one
// step for each of its bytes.
func divide(word []byte) (r rest) {
	for _, v := range word {
		by := &leaves[byte(r.a>>56)^v]
		// The word is multiplied by 20 places on the way, which does not change whether anything is left.
		r.a, r.b, r.c = (r.a<<8|r.b>>56)^by.a, (r.b<<8|uint64(r.c>>24))^by.b, r.c<<8^by.c
	}
	return r
}

func times(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return powers[logs[a]+logs[b]]
}

func over(a, b byte) byte {
	if a == 0 {
		return 0
	}
	return powers[logs[a]+255-logs[b]]
}

// syndromes are the values of the word at the roots, and all zero without errors.
func syndromes(r rest) (s [parity]byte) {
	var left [parity]byte
	binary.BigEndian.PutUint64(left[:], r.a)
	binary.BigEndian.PutUint64(left[8:], r.b)
	binary.BigEndian.PutUint32(left[16:], r.c)
	for i := range s {
		var v byte
		for _, b := range left {
			v = times(v, powers[i]) ^ b
		}
		s[i] = over(v, powers[parity*i%255]) // Back by the 20 places.
	}
	return s
}

// correct repairs word in place, and says whether it is right now.
func correct(word []byte) bool {
	left := divide(word)
	if left == (rest{}) {
		return true
	}
	s := syndromes(left)
	// Berlekamp and Massey find the polynomial whose roots are the places of the errors.
	var place, old [parity + 1]byte
	place[0], old[0] = 1, 1
	errors, gap := 0, 1
	last := byte(1)
	for n := range parity {
		d := s[n]
		for i := 1; i <= errors; i++ {
			d ^= times(place[i], s[n-i])
		}
		if d == 0 {
			gap++
			continue
		}
		before := place
		by := over(d, last)
		for i := gap; i <= parity; i++ {
			place[i] ^= times(by, old[i-gap])
		}
		if 2*errors <= n {
			errors, old, last, gap = n+1-errors, before, d, 1
		} else {
			gap++
		}
	}
	if errors > parity/2 {
		return false
	}
	// How far off each is comes from Forney's formula.
	var size [parity]byte
	for i := range size {
		for j := 0; j <= min(i, errors); j++ {
			size[i] ^= times(place[j], s[i-j])
		}
	}
	found := 0
	for i := range word {
		root := (255 - (len(word) - 1 - i)) % 255 // The inverse of the place, as a power.
		var v, slope, top byte
		for j := errors; j >= 0; j-- {
			v = times(v, powers[root]) ^ place[j]
		}
		if v != 0 {
			continue
		}
		for j := 1; j <= errors; j += 2 {
			slope ^= times(place[j], powers[root*(j-1)%255])
		}
		for j := parity - 1; j >= 0; j-- {
			top = times(top, powers[root]) ^ size[j]
		}
		if slope == 0 {
			return false
		}
		word[i] ^= times(powers[len(word)-1-i], over(top, slope))
		found++
	}
	if found != errors {
		return false
	}
	return divide(word) == rest{}
}

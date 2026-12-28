package atsc

// Reed and Solomon's code: 20 extra bytes find and correct up to 10 wrong ones.
const parity = 20

var (
	powers [512]byte // Of 2, in the field with 256 elements.
	logs   [256]int
	byRoot [parity][256]byte // Each byte times each root.
)

func init() {
	v := 1
	for i := range 255 {
		powers[i], powers[i+255], logs[v] = byte(v), byte(v), i
		if v <<= 1; v > 255 {
			v ^= 0x11d
		}
	}
	for r := range byRoot {
		for b := range 256 {
			byRoot[r][b] = times(byte(b), powers[r])
		}
	}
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

// syndromes are all zero for a word without errors.
func syndromes(word []byte) (s [parity]byte, clean bool) {
	var some byte
	for r := range s {
		var v byte
		row := &byRoot[r]
		for _, b := range word {
			v = row[v] ^ b
		}
		s[r] = v
		some |= v
	}
	return s, some == 0
}

// correct repairs word in place, and says whether it is right now.
func correct(word []byte) bool {
	s, clean := syndromes(word)
	if clean {
		return true
	}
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
	_, clean = syndromes(word)
	return clean
}

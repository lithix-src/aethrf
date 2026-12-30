package atsc

import (
	"bytes"
	"math/rand/v2"
	"testing"
)

// parityOf returns the 20 bytes that a sender adds, worked out by plain division.
func parityOf(word []byte) []byte {
	of := []byte{1}
	for r := range parity {
		next := append(bytes.Clone(of), 0)
		for i, v := range of {
			next[i+1] ^= times(v, powers[r])
		}
		of = next
	}
	left := append(bytes.Clone(word), make([]byte, parity)...)
	for i := range word {
		by := left[i]
		for k, v := range of {
			left[i+k] ^= times(by, v)
		}
	}
	return left[len(word):]
}

func TestUpToTenWrongBytesAreRepaired(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // Made-up errors.
	for try := range 400 {
		data := make([]byte, coded-parity)
		for i := range data {
			data[i] = byte(r.Uint32()) //nolint:gosec // Any byte will do.
		}
		right := append(bytes.Clone(data), parityOf(data)...)
		wrong := try % 14
		got := bytes.Clone(right)
		for _, at := range r.Perm(coded)[:wrong] {
			got[at] ^= byte(1 + r.IntN(255)) //nolint:gosec // At most 255.
		}
		switch ok := correct(got); {
		case wrong <= parity/2 && (!ok || !bytes.Equal(got, right)):
			t.Fatalf("%d wrong bytes were not repaired: %v", wrong, ok)
		case wrong > parity/2 && ok && bytes.Equal(got, right):
			t.Fatalf("%d wrong bytes cannot be repaired", wrong)
		}
	}
}

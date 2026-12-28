// Package rdstest makes the text data of an FM station, for tests. It shares nothing with the
// decoder, so that a mistake in one of them shows. The station cannot transmit.
package rdstest

import "math"

const (
	carrierHz = 57_000
	bitHz     = carrierHz / 48.0
	blockBits = 26

	nameGroup, textGroup, appGroup = 0, 2, 3
	songService                    = 0x4BD7
	markTitle, markArtist          = 1, 4
)

var marks = [4]uint32{0x0FC, 0x198, 0x168, 0x1B4}

// check multiplies the data with the matrix of the standard, one row for each bit.
func check(data uint16) (r uint32) {
	for k, row := range [16]uint32{
		0x077, 0x2E7, 0x3AF, 0x30B, 0x359, 0x370, 0x1B8, 0x0DC, 0x06E, 0x037, 0x2C7, 0x3BF, 0x303, 0x35D, 0x372, 0x1B9,
	} {
		if data>>(15-k)&1 == 1 {
			r ^= row
		}
	}
	return r
}

func group(id uint16, kind int, second, c, d uint16) [4]uint16 {
	return [4]uint16{id, second | uint16(kind)<<5, c, d} //nolint:gosec // Kinds have five bits.
}

func pad(s string, n int) []byte {
	out := append([]byte{}, s...)
	for len(out) < n {
		out = append(out, ' ')
	}
	return out
}

func pair(b []byte) uint16 { return uint16(b[0])<<8 | uint16(b[1]) }

// Name makes the groups of a name of up to 8 letters.
func Name(id uint16, kind int, name string) (out [][4]uint16) {
	b := pad(name, 8)
	for k := range uint16(4) {
		out = append(out, group(id, kind, nameGroup<<12|k, 0xE0E0, pair(b[2*k:])))
	}
	return out
}

// Text makes the groups of a text of up to 63 letters. Another one than before needs another flag.
func Text(id uint16, kind int, flag bool, s string) (out [][4]uint16) {
	b := pad(s+"\r", (len(s)+4)/4*4)
	for k := 0; k < len(b); k += 4 {
		second := uint16(textGroup<<12 | k/4)
		if flag {
			second |= 1 << 4
		}
		out = append(out, group(id, kind, second, pair(b[k:]), pair(b[k+2:])))
	}
	return out
}

// Tags makes the groups that mark title and artist in the text.
func Tags(id uint16, kind, titleAt, titleLen, artistAt, artistLen int) [][4]uint16 {
	const songs = 11
	v := uint64(1)<<35 | markTitle<<29 | uint64(titleAt)<<23 | uint64(titleLen-1)<<17 | markArtist<<11 | uint64(artistAt)<<5 | uint64(artistLen-1)
	return [][4]uint16{
		group(id, kind, appGroup<<12|songs<<1, 0, songService),
		group(id, kind, songs<<12|uint16(v>>32&31), uint16(v>>16), uint16(v)), //nolint:gosec // Its parts.
	}
}

// Wave returns the signal of some groups at a time in seconds, with a strength of 1. It is
// false after the last one.
func Wave(groups [][4]uint16) func(t float64) (float64, bool) {
	var sent []float64 // One for each bit: which way round its wave is.
	sign := 1.0
	for _, g := range groups {
		for k, data := range g {
			block := uint32(data)<<10 | check(data) ^ marks[k]
			for n := blockBits - 1; n >= 0; n-- {
				if block>>n&1 == 1 {
					sign = -sign
				}
				sent = append(sent, sign)
			}
		}
	}
	return func(t float64) (float64, bool) {
		at := t * bitHz
		if int(at) >= len(sent) {
			return 0, false
		}
		return sent[int(at)] * math.Sin(2*math.Pi*math.Mod(at, 1)) * math.Cos(2*math.Pi*carrierHz*t), true
	}
}

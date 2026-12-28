// Package mpegtstest makes the lists and packets of a television station that does not exist,
// for tests. The pictures in it are none.
package mpegtstest

import (
	"bytes"
	"unicode/utf16"
)

// Size of a packet.
const Size = 188

// Names is where a station lists its channels.
const Names = 0x1ffb

// Checksum is the one at the end of each list, bit by bit as the standard describes it.
func Checksum(b []byte) uint32 {
	sum := ^uint32(0)
	for _, v := range b {
		for bit := 7; bit >= 0; bit-- {
			top := sum>>31 ^ uint32(v>>bit&1)
			sum = sum<<1 ^ 0x04c11db7*top
		}
	}
	return sum
}

// Packets puts one list into as many packets as it needs.
func Packets(pid int, count *byte, table []byte) []byte {
	sum := Checksum(table)
	data := append([]byte{0}, append(append([]byte{}, table...), byte(sum>>24), byte(sum>>16), byte(sum>>8), byte(sum))...)
	var out []byte
	for first := true; len(data) > 0; first = false {
		p := []byte{0x47, byte(pid >> 8), byte(pid), 0x10 | *count&15}
		if first {
			p[1] |= 0x40
		}
		*count++
		n := min(len(data), Size-4)
		p = append(p, data[:n]...)
		data = data[n:]
		for len(p) < Size {
			p = append(p, 0xff)
		}
		out = append(out, p...)
	}
	return out
}

// Table is one list.
func Table(id byte, about int, body ...byte) []byte {
	n := 5 + len(body) + 4
	return append([]byte{id, 0xb0 | byte(n>>8), byte(n), byte(about >> 8), byte(about), 0xc1, 0, 0}, body...)
}

func channel(name string, major, minor, number int) []byte {
	b := make([]byte, 14)
	for i, u := range utf16.Encode([]rune(name)) {
		b[2*i], b[2*i+1] = byte(u>>8), byte(u)
	}
	b = append(b, 0xf0|byte(major>>6), byte(major<<2)|byte(minor>>8), byte(minor), 4, 0, 0, 0, 0, 0, 1, byte(number>>8), byte(number), 0x0d, 0xc2, 0, 1, 0xfc, 0)
	return b
}

func parts(picture, sound int, kind byte) []byte {
	return []byte{0xe0 | byte(picture>>8), byte(picture), 0xf0, 2, 9, 0, // Something about the program, which is skipped.
		kind, 0xe0 | byte(picture>>8), byte(picture), 0xf0, 0,
		0x81, 0xe0 | byte(sound>>8), byte(sound), 0xf0, 3, 10, 1, 0,
		0x81, 0xe1, 0xff, 0xf0, 0} // A second language.
}

// Content is one packet of a picture or of sound. 0x80 in flags means that it is encrypted.
func Content(pid int, flags byte) []byte {
	return append([]byte{0x47, byte(pid >> 8), byte(pid), 0x10 | flags}, bytes.Repeat([]byte{7}, Size-4)...)
}

// Lists is what a station says about its two programs: number 3, which is 9.1 with its picture in
// 0x31 and its sound in 0x34, and number 4, which is 9.2 with 0x41 and 0x44.
func Lists() []byte {
	var a, b, c, d byte
	names := []byte{0, 2}
	names = append(names, channel("KQED-HD", 9, 1, 3)...)
	names = append(names, channel("Kids\u0007", 9, 2, 4)...)
	for range 12 { // So long that it takes three packets.
		names = append(names, channel("", 9, 9, 99)...)
	}
	names[1] = 14
	return bytes.Join([][]byte{
		Packets(0, &a, Table(0, 0x0801, 0, 0, 0xe0, 0x10, 0, 4, 0xe0, 0x40, 0, 3, 0xe0, 0x30)),
		Packets(0x30, &b, Table(2, 3, parts(0x31, 0x34, 2)...)),
		Packets(0x40, &c, Table(2, 4, parts(0x41, 0x44, 0x1b)...)),
		Packets(Names, &d, Table(0xc8, 0x0801, names...)),
	}, nil)
}

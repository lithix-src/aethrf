package mpegts

import (
	"bytes"
	"testing"
	"unicode/utf16"
)

// packets puts one table into as many packets as it needs.
func packets(pid int, count *byte, table []byte) []byte {
	sum := checksum(table)
	data := append([]byte{0}, append(append([]byte{}, table...), byte(sum>>24), byte(sum>>16), byte(sum>>8), byte(sum))...)
	var out []byte
	for first := true; len(data) > 0; first = false {
		p := []byte{0x47, byte(pid >> 8), byte(pid), 0x10 | *count&15}
		if first {
			p[1] |= 0x40
		}
		*count++
		n := min(len(data), packetSize-4)
		p = append(p, data[:n]...)
		data = data[n:]
		for len(p) < packetSize {
			p = append(p, 0xff)
		}
		out = append(out, p...)
	}
	return out
}

func table(id byte, about int, body ...byte) []byte {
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

func content(pid int, flags byte) []byte {
	p := append([]byte{0x47, byte(pid >> 8), byte(pid), 0x10 | flags}, bytes.Repeat([]byte{7}, packetSize-4)...)
	return p
}

func sent() []byte {
	var a, b, c, d byte
	names := []byte{0, 2}
	names = append(names, channel("KQED-HD", 9, 1, 3)...)
	names = append(names, channel("Kids\u0007", 9, 2, 4)...)
	for range 12 { // So long that it takes three packets.
		names = append(names, channel("", 9, 9, 99)...)
	}
	names[1] = 14
	return bytes.Join([][]byte{
		packets(0, &a, table(0, 0x0801, 0, 0, 0xe0, 0x10, 0, 4, 0xe0, 0x40, 0, 3, 0xe0, 0x30)),
		packets(0x30, &b, table(2, 3, parts(0x31, 0x34, 2)...)),
		packets(0x40, &c, table(2, 4, parts(0x41, 0x44, 0x1b)...)),
		packets(tables, &d, table(0xc8, 0x0801, names...)),
	}, nil)
}

func TestProgramsAreFound(t *testing.T) {
	s := New()
	s.Push(sent())
	got := s.Programs()
	if len(got) != 2 || got[0] != (Program{3, 9, 1, "KQED-HD", true, false}) || got[1] != (Program{4, 9, 2, "Kids", true, false}) {
		t.Fatalf("%+v", got)
	}
}

// Encrypted programs are named as such, and nothing of them comes out.
func TestEncryptedProgramsStayClosed(t *testing.T) {
	s := New()
	s.Push(sent())
	closed := bytes.Repeat(content(0x31, 0x80), enough)
	s.Push(closed)
	if got := s.Programs(); !got[0].Encrypted || got[0].Video || got[1].Encrypted {
		t.Errorf("%+v", got)
	}
	if out := s.Take(3, closed, nil); len(out) != 0 {
		t.Errorf("%d bytes came out", len(out))
	}
}

func TestOneProgramIsTakenOut(t *testing.T) {
	s := New()
	all := sent()
	s.Push(all)
	damaged := content(0x41, 0)
	damaged[1] |= 0x80
	out := s.Take(4, bytes.Join([][]byte{all, content(0x41, 0), content(0x31, 0), content(0x44, 0), damaged, content(0x1ff, 0)}, nil), nil)
	again := New()
	again.Push(out)
	got := again.Programs()
	if len(got) != 1 || got[0].Number != 4 || !got[0].Video {
		t.Errorf("%+v", got)
	}
	var pids []int
	for ; len(out) > 0; out = out[packetSize:] {
		pids = append(pids, pidOf(out))
	}
	if want := []int{0, 0x40, 0x41, 0x44}; len(pids) != 4 || pids[0] != want[0] || pids[1] != want[1] || pids[2] != want[2] || pids[3] != want[3] {
		t.Errorf("packets of %#x", pids)
	}
	if out := s.Take(5, all, nil); len(out) != 0 {
		t.Error("a program that is not there came out")
	}
}

// A table with a mistake in it, or with a missing packet, is not believed.
func TestDamagedTablesAreNotRead(t *testing.T) {
	all := sent()
	bad := bytes.Clone(all)
	bad[20] ^= 1
	s := New()
	s.Push(bad)
	if got := s.Programs(); len(got) != 0 {
		t.Errorf("%+v", got)
	}
	s = New()
	last := len(all) - 2*packetSize
	s.Push(append(bytes.Clone(all[:last]), all[last+packetSize:]...))
	if got := s.Programs(); len(got) != 2 || got[0].Name != "" {
		t.Errorf("%+v", got)
	}
}

func FuzzPush(f *testing.F) {
	f.Add(sent())
	f.Fuzz(func(_ *testing.T, b []byte) {
		s := New()
		s.Push(b)
		for _, p := range s.Programs() {
			s.Take(p.Number, b, nil)
		}
	})
}

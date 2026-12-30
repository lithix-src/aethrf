// Package mpegts finds the programs in what a television station sends, and picks one of them
// out. It opens nothing that is encrypted, and it is pure.
package mpegts

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf16"
)

const (
	packetSize = 188
	tables     = 0x1ffb // Where stations in North America list their channels.
	maxNumbers = 32     // Programs. A channel has room for about ten.
	maxSection = 4096
)

// Program is one of the channels that a station sends at once.
type Program struct {
	Number       int
	Major, Minor int    // What a television shows, such as 11.1. Zero if the station did not say.
	Name         string // At most seven letters. The station chose it.
	Video        bool   // It has a picture that can be opened.
	Encrypted    bool
}

type stream struct {
	pid  int
	kind byte
}

type program struct {
	Program
	table   int // The packets that list its parts.
	clock   int
	picture stream
	sound   stream
}

// Station reads what one television channel sends.
type Station struct {
	id       [2]byte
	programs map[int]*program
	parts    map[int]*section
	scramble map[int]int // Packets in a row that were encrypted, by where they belong.
	next     byte        // Counts the packets of our own list of programs.
}

// New returns a Station that knows nothing yet.
func New() *Station {
	return &Station{programs: map[int]*program{}, parts: map[int]*section{0: {}, tables: {}}, scramble: map[int]int{}}
}

// Programs lists what was found, in the order of a television.
func (s *Station) Programs() []Program {
	out := make([]Program, 0, len(s.programs))
	for _, p := range s.programs {
		p.Encrypted = s.scramble[p.picture.pid] >= enough || s.scramble[p.sound.pid] >= enough
		p.Video = p.picture.pid != 0 && !p.Encrypted
		out = append(out, p.Program)
	}
	slices.SortFunc(out, func(a, b Program) int {
		return cmp.Or(cmp.Compare(a.Major, b.Major), cmp.Compare(a.Minor, b.Minor), cmp.Compare(a.Number, b.Number))
	})
	return out
}

// enough encrypted packets say that a program is encrypted. One can be a mistake.
const enough = 5

// Push reads whole packets.
func (s *Station) Push(ts []byte) {
	for ; len(ts) >= packetSize; ts = ts[packetSize:] {
		p := ts[:packetSize]
		if p[0] != 0x47 || p[1]&0x80 != 0 {
			continue
		}
		pid := pidOf(p)
		if p[3]&0xc0 != 0 {
			s.scramble[pid]++
			continue
		}
		delete(s.scramble, pid)
		part := s.parts[pid]
		data := payload(p)
		if part == nil || data == nil {
			continue
		}
		part.push(p[3]&15, p[1]&0x40 != 0, data, func(b []byte) { s.read(pid, b) })
	}
}

func pidOf(p []byte) int { return int(p[1]&0x1f)<<8 | int(p[2]) }

func payload(p []byte) []byte {
	at := 4
	if p[3]&0x20 != 0 {
		at += 1 + int(p[4])
	}
	if p[3]&0x10 == 0 || at >= packetSize {
		return nil
	}
	return p[at:]
}

// read takes a whole table whose checksum is right.
func (s *Station) read(pid int, b []byte) {
	if b[5]&1 == 0 {
		return // It is not in force yet.
	}
	body := b[8 : len(b)-4]
	switch {
	case pid == 0 && b[0] == 0:
		s.id = [2]byte{b[3], b[4]}
		s.list(body)
	case pid == tables && b[0] == 0xc8:
		s.names(body)
	case b[0] == 2:
		if p := s.programs[int(b[3])<<8|int(b[4])]; p != nil && p.table == pid {
			p.contents(body)
		}
	}
}

func (s *Station) list(body []byte) {
	there := map[int]bool{}
	for ; len(body) >= 4; body = body[4:] {
		n, pid := int(body[0])<<8|int(body[1]), int(body[2]&0x1f)<<8|int(body[3])
		if n == 0 || pid < 0x10 || pid >= tables || len(there) == maxNumbers {
			continue
		}
		there[n] = true
		if p := s.programs[n]; p == nil || p.table != pid {
			s.programs[n] = &program{Program: Program{Number: n}, table: pid}
			s.parts[pid] = &section{}
		}
	}
	for n, p := range s.programs {
		if !there[n] {
			delete(s.programs, n)
			delete(s.parts, p.table)
		}
	}
}

// contents reads which streams a program has.
func (p *program) contents(body []byte) {
	if len(body) < 4 {
		return
	}
	p.clock = int(body[0]&0x1f)<<8 | int(body[1])
	p.picture, p.sound = stream{}, stream{}
	info := int(body[2]&15)<<8 | int(body[3])
	for body = body[min(len(body), 4+info):]; len(body) >= 5; {
		one := stream{int(body[1]&0x1f)<<8 | int(body[2]), body[0]}
		switch one.kind {
		case 0x02, 0x1b, 0x80: // MPEG-2, H.264, and MPEG-2 as cable networks call it.
			if p.picture.pid == 0 {
				p.picture = one
			}
		case 0x81: // AC-3. The first is the main language.
			if p.sound.pid == 0 {
				p.sound = one
			}
		}
		body = body[min(len(body), 5+(int(body[3]&15)<<8|int(body[4]))):]
	}
}

func (s *Station) names(body []byte) {
	if len(body) < 2 {
		return
	}
	n := int(body[1])
	for body = body[2:]; n > 0 && len(body) >= 32; n-- {
		if p := s.programs[int(body[24])<<8|int(body[25])]; p != nil {
			letters := make([]uint16, 7)
			for i := range letters {
				letters[i] = uint16(body[2*i])<<8 | uint16(body[2*i+1])
			}
			p.Name = plain(string(utf16.Decode(letters)))
			p.Major, p.Minor = int(body[14]&15)<<6|int(body[15]>>2), int(body[15]&3)<<8|int(body[16])
		}
		body = body[min(len(body), 32+(int(body[30]&3)<<8|int(body[31]))):]
	}
}

// plain keeps what can be shown on one line.
func plain(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) || r == unicode.ReplacementChar {
			return -1
		}
		return r
	}, s))
}

// Take appends the packets of one program to out, with a list of programs that has no other.
// Damaged and encrypted packets stay behind.
func (s *Station) Take(number int, ts, out []byte) []byte { return s.TakeFor(&s.next, number, ts, out) }

// TakeFor is Take for one of several who want programs of the same station. Each has a count of its
// own, which TakeFor moves on. It changes nothing else, so all of them can call it at once.
func (s *Station) TakeFor(count *byte, number int, ts, out []byte) []byte {
	p := s.programs[number]
	if p == nil || p.picture.pid == 0 {
		return out
	}
	for ; len(ts) >= packetSize; ts = ts[packetSize:] {
		one := ts[:packetSize]
		if one[0] != 0x47 || one[1]&0x80 != 0 || one[3]&0xc0 != 0 {
			continue
		}
		switch pid := pidOf(one); pid {
		case 0:
			if one[1]&0x40 != 0 {
				out = s.only(count, p, out)
			}
		case p.table, p.clock, p.picture.pid, p.sound.pid:
			out = append(out, one...)
		}
	}
	return out
}

// only appends a list of programs with one entry.
func (s *Station) only(count *byte, p *program, out []byte) []byte {
	from := len(out)
	table := []byte{0, 0xb0, 13, s.id[0], s.id[1], 0xc1, 0, 0, byte(p.Number >> 8), byte(p.Number), 0xe0 | byte(p.table>>8), byte(p.table)}
	sum := checksum(table)
	out = append(out, 0x47, 0x40, 0, 0x10|*count&15, 0)
	*count++
	out = append(append(out, table...), byte(sum>>24), byte(sum>>16), byte(sum>>8), byte(sum))
	for len(out)-from < packetSize {
		out = append(out, 0xff)
	}
	return out
}

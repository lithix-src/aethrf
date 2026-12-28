package rds

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// Kinds of program, as the United States number them.
var programs = [32]string{
	"", "News", "Information", "Sports", "Talk", "Rock", "Classic rock", "Adult hits", "Soft rock", "Top 40", "Country",
	"Oldies", "Soft", "Nostalgia", "Jazz", "Classical", "Rhythm and blues", "Soft rhythm and blues", "Foreign language",
	"Religious music", "Religious talk", "Personality", "Public", "College", "Spanish talk", "Spanish music", "Hip hop",
	"", "", "Weather", "Emergency test", "Emergency",
}

// letters above the usual ones, from 0x80. Stations of the United States send $ and ^ as they
// are, although the standard has other signs there.
var letters = []rune("áàéèíìóòúùÑÇŞßiĲ" + "âäêëîïôöûüñçşǧıĳ" + "ªα©‰Ǧěňőπ€£$←↑→↓" + "º¹²³±İńűµ¿÷°¼½¾§" +
	"ÁÀÉÈÍÌÓÒÚÙŘČŠŽÐĿ" + "ÂÄÊËÎÏÔÖÛÜřčšžđŀ" + "ÃÅÆŒŷÝÕØÞŊŔĆŚŹŦð" + "ãåæœŵýõøþŋŕćśźŧ ")

// plain returns letters without anything that a display or a terminal could obey.
func plain(raw []byte) string {
	var b strings.Builder
	for _, c := range raw {
		switch {
		case c >= 0x80:
			b.WriteRune(letters[c-0x80])
		case c >= ' ' && c < 0x7F:
			b.WriteByte(c)
		case c == 0 || c == '\n':
			b.WriteByte(' ')
		}
	}
	return strings.Join(strings.FieldsFunc(b.String(), unicode.IsSpace), " ")
}

// pieces is a text that comes in parts. A part counts once it came twice the same.
type pieces struct {
	size  int
	raw   []byte
	seen  uint32 // Parts that came once.
	sure  uint32 // Parts that came twice.
	whole []byte // The last complete text.
}

func newPieces(size, parts int) pieces { return pieces{size: size, raw: make([]byte, size*parts)} }

func (p *pieces) clear() { p.seen, p.sure = 0, 0 }

// add takes a part and reports whether the text is complete now.
func (p *pieces) add(part int, data ...byte) bool {
	old, bit := p.raw[part*p.size:][:p.size], uint32(1)<<part
	switch {
	case p.seen&bit != 0 && string(old) == string(data):
		p.sure |= bit
	default:
		if p.sure&bit != 0 {
			p.clear() // It is another text now, and its other parts do not belong to it.
		}
		copy(old, data)
		p.seen |= bit
		p.sure &^= bit
	}
	// A text ends at a line end, or fills all parts.
	need, end := len(p.raw)/p.size, len(p.raw)
	for k := range need {
		if p.sure&(1<<k) == 0 {
			return false
		}
		if n := strings.IndexByte(string(p.raw[k*p.size:][:p.size]), '\r'); n >= 0 {
			end = k*p.size + n
			break
		}
	}
	p.whole = append(p.whole[:0], p.raw[:end]...)
	return true
}

// Which groups carry what, and the number of the service that marks title and artist.
const (
	nameGroup   = 0x0
	textGroup   = 0x2
	appGroup    = 0x3
	songService = 0x4BD7

	markTitle, markArtist = 1, 4
)

// text puts together what a station says.
type text struct {
	out       evidence.Said
	id        uint16 // The number of the last group, so that a wrong one alone changes nothing.
	kind      uint16
	name      pieces
	radio     pieces
	letter    int    // Whether the text is A or B. A change means that it is a new one.
	raw       []byte // The complete text, in which title and artist are marked.
	songGroup int    // The group with the marks, or -1.
	marked    [2]uint32
}

func newText() text {
	return text{name: newPieces(2, 4), radio: newPieces(4, 16), letter: -1, songGroup: -1}
}

func (t *text) said() evidence.Said { return t.out }

func (t *text) add(g [4]uint16) {
	t.out.Groups++
	if g[0] == t.id {
		t.out.ProgramID, t.out.CallSign = fmt.Sprintf("%04X", g[0]), CallSign(g[0])
	}
	t.id = g[0]
	kind := g[1] >> 5 & 31
	if kind == t.kind && t.out.Groups > 1 {
		t.out.ProgramType = programs[kind]
	}
	t.kind = kind
	group, second := int(g[1]>>12), g[1]>>11&1 == 1
	hi, lo := func(v uint16) byte { return byte(v >> 8) }, func(v uint16) byte { return byte(v) } //nolint:gosec // One half each.
	switch {
	case group == nameGroup:
		if t.name.add(int(g[1]&3), hi(g[3]), lo(g[3])) {
			t.out.Name = plain(t.name.whole)
		}
	case group == textGroup && !second:
		if letter := int(g[1] >> 4 & 1); letter != t.letter {
			t.letter = letter
			t.radio.clear()
		}
		if t.radio.add(int(g[1]&15), hi(g[2]), lo(g[2]), hi(g[3]), lo(g[3])) {
			t.play(t.radio.whole)
		}
	case group == appGroup && !second && g[3] == songService:
		if g[1]&1 == 0 { // The marks are in the first form of a group.
			t.songGroup = int(g[1] >> 1 & 15)
		}
	case group == t.songGroup && !second:
		marks := uint32(g[2])<<16 | uint32(g[3])
		if t.marked[0] == marks && t.marked[1] == uint32(g[1]&31) {
			t.mark(uint64(g[1]&31)<<32 | uint64(marks))
		}
		t.marked = [2]uint32{marks, uint32(g[1] & 31)}
	}
}

// play takes a complete text. What was marked in another one no longer applies.
func (t *text) play(raw []byte) {
	if string(t.raw) == string(raw) && t.out.Text != "" {
		return
	}
	t.raw = append(t.raw[:0], raw...)
	t.out.Text, t.out.Title, t.out.Artist = plain(raw), "", ""
	t.marked = [2]uint32{}
}

// mark takes two marks, each with a kind, where it starts and how long it is.
func (t *text) mark(v uint64) {
	if v>>35&1 == 0 {
		return // Nothing is playing.
	}
	for _, m := range [2][3]int{
		{int(v >> 29 & 63), int(v >> 23 & 63), int(v >> 17 & 63)},
		{int(v >> 11 & 63), int(v >> 5 & 63), int(v & 31)},
	} {
		from, to := m[1], m[1]+m[2]+1
		if to > len(t.raw) {
			continue
		}
		switch part := plain(t.raw[from:to]); m[0] {
		case markTitle:
			t.out.Title = part
		case markArtist:
			t.out.Artist = part
		}
	}
}

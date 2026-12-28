// Package same reads the digital header that NOAA weather radio sends before a warning
// (Specific Area Message Encoding, 47 CFR 11.31): what it is, for which counties, and until when.
// It is pure: sound goes in, and messages come out.
//
// A header has no checksum. It is sent three times instead, and a character counts as confirmed
// when two copies have the same one. What was heard only once is given out too, marked as that.
package same

import (
	"encoding/binary"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

const (
	preamble = 0xAB
	started  = "ZCZC"
	ended    = "NNNN"
	copies   = 3
	// afterPlus is how long the rest of a header is: how long it holds, when it was issued, and by whom.
	afterPlus = len("0100-3621900-KLOX/NWS-")
	longest   = len("ZCZC-WXR-RWT") + 7*MostAreas + 1 + afterPlus
	// silent is how little of the sound is one of the tones when a copy has ended early. Noise
	// alone has about 0.05.
	silent = 0.12
	// apart is the longest pause between two copies, in bits: 2.5 s. The rule is one second.
	apart = 1300
)

// Decoder listens to one station.
type Decoder struct {
	bits  *bits
	last  uint32 // The last 32 bits, the newest on top.
	clear float64
	total int // Bits so far.

	reading bool
	count   int // Bits of the next character.
	text    []byte

	number int // Of the message that is being sent.
	open   bool
	until  int // The bit by which the next copy has to be there.
	heard  [][]byte
	news   []evidence.HeardAlert
}

// New prepares to listen.
func New() *Decoder { return &Decoder{bits: newBits()} }

// Add takes sound at RateHz. Its strength does not matter.
func (d *Decoder) Add(sound []float32) { d.bits.add(sound, d.bit) }

// Heard returns what is new since the last time. A message that is already known comes again,
// with its number, when another copy of it or its end was heard.
func (d *Decoder) Heard() []evidence.HeardAlert {
	out := d.news
	d.news = nil
	return out
}

func (d *Decoder) bit(one bool, tone float64) {
	d.total++
	d.clear += (tone - d.clear) / 16
	d.last >>= 1
	if one {
		d.last |= 1 << 31
	}
	if d.last>>8 == preamble<<16|preamble<<8|preamble {
		d.reading, d.count, d.text = true, 0, d.text[:0]
		return
	}
	if d.last == word(started) {
		// Whatever noise made of the characters before it is not a part of the text.
		d.reading, d.count, d.text = true, 0, append(d.text[:0], started...)
		return
	}
	if !d.reading {
		return
	}
	if d.count++; d.count == 8 {
		d.count = 0
		d.text = append(d.text, byte(d.last>>24))
	}
	switch {
	case near(d.text, ended, 1):
		d.reading = false
		d.end()
	case whole(d.text), len(d.text) > longest, d.clear < silent:
		d.reading = false
		if near(d.text, started, 2) {
			d.copy(append([]byte(nil), d.text...))
		}
	}
}

// word is what the last 32 bits are after four characters.
func word(s string) uint32 { return binary.LittleEndian.Uint32([]byte(s)) }

// near reports whether a text begins with a word, with at most so many wrong letters.
func near(text []byte, word string, most int) bool {
	if len(text) < len(word) {
		return false
	}
	wrong := 0
	for k := range len(word) {
		if text[k] != word[k] {
			wrong++
		}
	}
	return wrong <= most
}

// whole reports whether a header is complete.
func whole(text []byte) bool {
	at := len(text) - afterPlus - 1
	return at > 0 && text[at] == '+'
}

func (d *Decoder) copy(text []byte) {
	if len(d.heard) == copies || len(d.heard) > 0 && d.total-(len(text)+16)*8 > d.until {
		d.heard = nil
	}
	if len(d.heard) == 0 {
		d.open = false
	}
	d.heard, d.until = append(d.heard, text), d.total+apart
	header, sure := agree(d.heard)
	if header == "" {
		return
	}
	if !d.open {
		d.open = true
		d.number++
	}
	d.tell(evidence.HeardAlert{Number: d.number, Header: header, Copies: len(d.heard), Confirmed: sure})
}

func (d *Decoder) end() {
	d.heard = nil
	if d.open {
		d.open = false
		d.tell(evidence.HeardAlert{Number: d.number, Ended: true})
	}
}

// tell keeps the newest word on each message, and that it ended.
func (d *Decoder) tell(a evidence.HeardAlert) {
	if n := len(d.news); n > 0 && d.news[n-1].Number == a.Number {
		if a.Ended {
			d.news[n-1].Ended = true
			return
		}
		d.news[n-1] = a
		return
	}
	d.news = append(d.news, a)
}

// agree puts a header together from its copies, each character as most of them have it. sure
// means that at least two copies had the same one everywhere. It is empty if nothing of the
// right form comes out.
func agree(heard [][]byte) (header string, sure bool) {
	length := 0
	for k, h := range heard {
		if whole(h) && (length == 0 || k == len(heard)-1 && len(heard) == copies && len(heard[1]) == len(h)) {
			length = len(h)
		}
	}
	if length == 0 {
		return "", false
	}
	out, sure := make([]byte, length), true
	for k := range out {
		most := 0
		for i, h := range heard {
			votes := 0
			for _, other := range heard[i:] {
				if k < len(h) && k < len(other) && other[k] == h[k] && h[k] < 0x80 {
					votes++
				}
			}
			if votes > most {
				most, out[k] = votes, h[k]
			}
		}
		sure = sure && most >= 2
	}
	if valid(string(out)) {
		return string(out), sure
	}
	for _, h := range heard {
		if valid(string(h)) {
			return string(h), false
		}
	}
	return "", false
}

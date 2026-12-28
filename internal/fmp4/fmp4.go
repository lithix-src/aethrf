// Package fmp4 takes the pieces of a video apart that a browser plays while they come, and
// makes one file of those that are kept. It is pure and never looks at the picture.
package fmp4

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

// sample is how many bytes describe a picture before its codec does.
const sample = 86

// maxBox is far more than two seconds of video.
const maxBox = 32 << 20

// ErrBroken means that the bytes are no such video.
var ErrBroken = errors.New("this is not a video in pieces")

// Splitter turns a stream of bytes into pieces.
type Splitter struct {
	buf   []byte
	piece []byte
}

// Push takes any number of bytes and calls whole with each piece. The first one says what is in
// the video, and each of the others can be played after it.
func (s *Splitter) Push(b []byte, whole func(piece []byte)) error {
	s.buf = append(s.buf, b...)
	for len(s.buf) >= 8 {
		size, kind := int(binary.BigEndian.Uint32(s.buf)), string(s.buf[4:8])
		if size < 8 || size > maxBox {
			return ErrBroken
		}
		if len(s.buf) < size {
			return nil
		}
		s.piece = append(s.piece, s.buf[:size]...)
		s.buf = s.buf[:copy(s.buf, s.buf[size:])]
		if kind == "moov" || kind == "mdat" {
			whole(s.piece)
			s.piece = nil
		}
	}
	return nil
}

// boxes calls each with every box in b, and the ones inside of the containers of them.
func boxes(b []byte, each func(kind string, body []byte)) {
	for len(b) >= 8 {
		size := int(binary.BigEndian.Uint32(b))
		if size < 8 || size > len(b) {
			return
		}
		kind := string(b[4:8])
		each(kind, b[8:size])
		switch kind {
		case "moov", "trak", "mdia", "minf", "stbl", "mvex", "moof", "traf":
			boxes(b[8:size], each)
		}
		b = b[size:]
	}
}

// track is one of the parts of a video.
type track struct {
	id    uint32
	scale uint32 // Units in a second.
}

// About is what the first piece says.
type About struct {
	Width, Height int
	Codecs        string // As a browser wants to know them.
	tracks        []track
}

// Read reads the first piece.
func Read(first []byte) (About, error) {
	var a About
	var id uint32
	boxes(first, func(kind string, b []byte) {
		switch {
		case kind == "tkhd" && len(b) >= 84 && b[0] == 0:
			id = binary.BigEndian.Uint32(b[12:])
			if w, h := binary.BigEndian.Uint16(b[76:]), binary.BigEndian.Uint16(b[80:]); w > 0 {
				a.Width, a.Height = int(w), int(h)
			}
		case kind == "mdhd" && len(b) >= 16 && b[0] == 0:
			a.tracks = append(a.tracks, track{id, binary.BigEndian.Uint32(b[12:])})
		case kind == "stsd" && len(b) >= 16:
			a.codec(b[8:])
		}
	})
	if a.Width == 0 || len(a.tracks) == 0 || a.Codecs == "" {
		return a, ErrBroken
	}
	return a, nil
}

func (a *About) codec(b []byte) {
	name := ""
	switch string(b[4:8]) {
	case "avc1":
		if len(b) >= sample+12 && string(b[sample+4:sample+8]) == "avcC" {
			name = fmt.Sprintf("avc1.%02x%02x%02x", b[sample+9], b[sample+10], b[sample+11])
		}
	case "mp4a":
		name = "mp4a.40.2"
	}
	if name != "" && a.Codecs != "" {
		name = "," + name
	}
	a.Codecs += name
}

// Seconds returns when a piece begins and ends, by its longest track.
func (a About) Seconds(piece []byte) (from, to float64) {
	from = math.Inf(1)
	var scale, start float64
	var each uint32
	boxes(piece, func(kind string, b []byte) {
		switch {
		case kind == "tfhd" && len(b) >= 8:
			scale, each = a.scale(binary.BigEndian.Uint32(b[4:])), usual(b)
		case kind == "tfdt" && scale > 0:
			start = float64(decodeTime(b)) / scale
			from = min(from, start)
		case kind == "trun" && scale > 0:
			to = max(to, start+float64(length(b, each))/scale)
		}
	})
	if math.IsInf(from, 1) {
		from = 0
	}
	return from, max(from, to)
}

func (a About) scale(id uint32) float64 {
	for _, t := range a.tracks {
		if t.id == id {
			return float64(t.scale)
		}
	}
	return 0
}

func decodeTime(b []byte) uint64 {
	switch {
	case len(b) >= 12 && b[0] == 1:
		return binary.BigEndian.Uint64(b[4:])
	case len(b) >= 8:
		return uint64(binary.BigEndian.Uint32(b[4:]))
	}
	return 0
}

// usual returns how long a sample lasts that does not say so itself.
func usual(tfhd []byte) uint32 {
	flags, at := binary.BigEndian.Uint32(tfhd)&0xffffff, 8
	if flags&1 != 0 {
		at += 8
	}
	if flags&2 != 0 {
		at += 4
	}
	if flags&8 == 0 || len(tfhd) < at+4 {
		return 0
	}
	return binary.BigEndian.Uint32(tfhd[at:])
}

func length(trun []byte, each uint32) (sum uint64) {
	if len(trun) < 8 {
		return 0
	}
	flags, n, at := binary.BigEndian.Uint32(trun)&0xffffff, int(binary.BigEndian.Uint32(trun[4:])), 8
	if flags&0x100 == 0 {
		return uint64(n) * uint64(each) //nolint:gosec // A count.
	}
	for _, bit := range []uint32{1, 4} {
		if flags&bit != 0 {
			at += 4
		}
	}
	size := 0
	for _, bit := range []uint32{0x100, 0x200, 0x400, 0x800} {
		if flags&bit != 0 {
			size += 4
		}
	}
	for ; n > 0 && at+size <= len(trun); n, at = n-1, at+size {
		sum += uint64(binary.BigEndian.Uint32(trun[at:]))
	}
	return sum
}

// Move makes a piece begin earlier, by whole seconds of video, in place.
func (a About) Move(piece []byte, earlier float64) {
	var scale float64
	boxes(piece, func(kind string, b []byte) {
		switch {
		case kind == "tfhd" && len(b) >= 8:
			scale = a.scale(binary.BigEndian.Uint32(b[4:]))
		case kind == "tfdt" && len(b) >= 8:
			at := max(0, int64(decodeTime(b))-int64(math.Round(earlier*scale))) //nolint:gosec // Days of video fit.
			switch {
			case b[0] == 1 && len(b) >= 12:
				binary.BigEndian.PutUint64(b[4:], uint64(at)) //nolint:gosec // Not negative.
			case b[0] == 0:
				binary.BigEndian.PutUint32(b[4:], uint32(at)) //nolint:gosec // It was that small before.
			}
		}
	})
}

// Last writes into a first piece how long the whole video is, so that a player can show it.
func (a About) Last(first []byte, seconds float64) {
	put := func(b []byte, at int, scale uint32) {
		if len(b) >= at+4 && b[0] == 0 {
			binary.BigEndian.PutUint32(b[at:], uint32(math.Round(seconds*float64(scale))))
		}
	}
	var movie uint32
	boxes(first, func(kind string, b []byte) {
		switch {
		case kind == "mvhd" && len(b) >= 20 && b[0] == 0:
			movie = binary.BigEndian.Uint32(b[12:])
			put(b, 16, movie)
		case kind == "tkhd":
			put(b, 20, movie)
		case kind == "mdhd" && len(b) >= 16:
			put(b, 16, binary.BigEndian.Uint32(b[12:]))
		}
	})
}

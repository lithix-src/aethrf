package live

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/fmp4"
)

// Television is kept in memory until the session ends, like sound. A timed recording has the
// usual length as its most, and videoRate is the highest that is expected, in bytes a second.
const (
	usualVideo = 5 * time.Minute
	videoRate  = (200 << 20) / 300
)

// mostVideo is how many seconds of television the session can keep.
func (s *Session) mostVideo() float64 {
	if !s.o.Open {
		return usualVideo.Seconds()
	}
	return s.o.MostVideo.Seconds()
}

// tube is the television part of a session.
type tube struct {
	now   *evidence.Television
	first []byte // The piece that a player needs before any other.
	about fmp4.About
	reels []*reel
	bytes int
	kept  float64 // Seconds, of everything that is recorded.
}

// reel is one recording.
type reel struct {
	evidence.Video
	about  fmp4.About
	first  []byte
	pieces [][]byte
	from   float64 // When its first piece began.
	closed bool
}

type videoMessage struct {
	Type      string `json:"type"`
	First     bool   `json:"first"`
	MediaType string `json:"media_type,omitempty"`
	Data      []byte `json:"data"`
}

func mediaType(a fmp4.About) string { return fmt.Sprintf(`video/mp4; codecs="%s"`, a.Codecs) }

// opening is what a player needs before any other piece. It is nil if there is none yet.
func (t *tube) opening() []byte {
	if t.first == nil {
		return nil
	}
	return encode(videoMessage{"video", true, mediaType(t.about), t.first})
}

// Television implements receiver.Stream.
func (s *Session) Television(t evidence.Television) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t.Programs = slices.Clone(t.Programs)
	s.tv.now = &t
}

// Video implements receiver.Stream.
func (s *Session) Video(piece []byte, first bool) {
	piece = bytes.Clone(piece)
	s.mu.Lock()
	defer s.mu.Unlock()
	t := &s.tv
	if first {
		about, err := fmp4.Read(piece)
		if err != nil {
			return
		}
		t.first, t.about = piece, about
		t.cut()
		s.send(videoMessage{"video", true, mediaType(about), piece})
		return
	}
	if t.first == nil {
		return
	}
	s.send(videoMessage{Type: "video", Data: piece})
	if s.recording {
		t.record(piece, s)
		if s.full() {
			s.stop()
		}
	}
}

func (t *tube) record(piece []byte, s *Session) {
	from, to := t.about.Seconds(piece)
	n := len(t.reels)
	if n == 0 || t.reels[n-1].closed {
		v := evidence.Video{
			FrequencyHz: s.o.TelevisionHz, StartedAt: s.o.Now().Add(-time.Duration((to - from) * float64(time.Second))),
			Width: t.about.Width, Height: t.about.Height, MediaType: mediaType(t.about),
		}
		if v.StartedAt.Before(s.started) {
			v.StartedAt = s.started
		}
		if p, ok := t.now.Shown(); ok {
			v.Program = p.Number
		}
		t.reels = append(t.reels, &reel{Video: v, about: t.about, first: bytes.Clone(t.first), from: from})
		n++
	}
	r := t.reels[n-1]
	piece = bytes.Clone(piece) // Watchers have it as it came.
	r.about.Move(piece, r.from)
	r.pieces = append(r.pieces, piece)
	t.bytes += len(piece)
	t.kept += to - r.from - r.Seconds
	r.Seconds = to - r.from
}

func (t *tube) cut() {
	if n := len(t.reels); n > 0 {
		t.reels[n-1].closed = true
	}
}

// Videos stops recording and returns everything that was kept, each as a whole file.
func (s *Session) Videos() []evidence.Video {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stop()
	var out []evidence.Video
	for _, r := range s.tv.reels {
		r.about.Last(r.first, r.Seconds)
		v := r.Video
		v.Seconds = math.Round(v.Seconds*1000) / 1000
		v.Data = slices.Concat(append([][]byte{r.first}, r.pieces...)...)
		out = append(out, v)
	}
	s.tv.reels = nil
	return out
}

// Watched returns what the channel sent. It is nil if nobody looked for television.
func (s *Session) Watched() *evidence.Television {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tv.now != nil {
		s.tv.now.NothingKept = s.asked && len(s.tv.reels) == 0 && s.tv.kept == 0
	}
	return s.tv.now
}

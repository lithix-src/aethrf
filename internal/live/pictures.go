package live

import (
	"bytes"
	"image"
	"image/png"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// MaxPictures is how many one session keeps. At one every two and a half minutes these take
// longer than any session.
const MaxPictures = 100

// album is what a session has of pictures.
type album struct {
	kept []evidence.Picture // Those that are done. Without Pix.
	now  *evidence.Picture  // The one that is being received, or the last one.
	came int
}

type pictureMessage struct {
	Type        string `json:"type"`
	Number      int    `json:"number"`
	Mode        string `json:"mode"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	StartedAt   string `json:"started_at"`
	FromLine    int    `json:"from_line"`
	Received    int    `json:"lines_received"`
	StartMissed bool   `json:"start_missed"`
	Done        bool   `json:"done"`
	Data        []byte `json:"data"`
}

// lines packs some lines of a picture as a PNG file.
func lines(p *evidence.Picture, from, to int) []byte {
	i := &image.NRGBA{Pix: p.Pix[4*p.Width*from : 4*p.Width*to], Stride: 4 * p.Width, Rect: image.Rect(0, 0, p.Width, to-from)}
	var out bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&out, i); err != nil {
		panic("live: " + err.Error()) // A buffer takes everything, and no picture is empty.
	}
	return out.Bytes()
}

func messageOf(p *evidence.Picture, from int, data []byte) pictureMessage {
	return pictureMessage{"picture", p.Number, p.Mode, p.Width, p.Height, stamp(p.StartedAt), from, p.Received, p.StartMissed, p.Done, data}
}

// opening is what there is of the newest picture. It is nil if there is none.
func (a *album) opening() []byte {
	switch p := a.now; {
	case p == nil:
		return nil
	case p.Done:
		return encode(messageOf(p, 0, p.PNG))
	default:
		return encode(messageOf(p, 0, lines(p, 0, p.Lines)))
	}
}

// Picture implements receiver.Stream.
func (s *Session) Picture(p evidence.Picture, from int) {
	if p.Lines <= from && !p.Done || p.Height == 0 {
		return
	}
	p.FrequencyHz = s.o.PicturesHz
	if p.StartedAt.Before(s.started) {
		p.StartedAt = s.started
	}
	p.StartedAt = p.StartedAt.Truncate(time.Millisecond)
	p.Pix = bytes.Clone(p.Pix)
	// This takes some milliseconds, so nobody waits for it.
	var data []byte
	if p.Done {
		from = 0
		p.PNG = lines(&p, 0, p.Height)
		p.Pix, data = nil, p.PNG
	} else {
		data = lines(&p, from, p.Lines)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.album.now, s.album.came = &p, max(s.album.came, p.Number)
	if p.Done && len(s.album.kept) < MaxPictures {
		s.album.kept = append(s.album.kept, p)
	}
	s.send(messageOf(&p, from, data))
}

// Pictures returns those that came.
func (s *Session) Pictures() []evidence.Picture {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.album.kept
}

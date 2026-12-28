package simulated

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

const (
	pictureWide = 320
	pictureHigh = 240
	// A picture takes 36 s, as with Robot 36, and the next one follows after 10 s.
	pictureSeconds = 36
	pauseSeconds   = 10
)

// Space sends invented pictures, one after the other, on the newer frequency of the space
// station. The other one is empty.
type Space struct {
	now     func() time.Time
	seconds int
	drawn   int // Lines of the picture now.
	started time.Time
	number  int
	pix     []byte
}

// NewSpace begins before the first picture.
func NewSpace(now func() time.Time) *Space { return &Space{now: now} }

// Second gives out one more second.
func (s *Space) Second(to receiver.Stream, hz int64) {
	on := hz == bands.PicturesHz[0]
	to.Reception(evidence.Reception{Heard: on})
	if !on {
		return
	}
	at := s.seconds % (pictureSeconds + pauseSeconds)
	s.seconds++
	if at >= pictureSeconds {
		return
	}
	if at == 0 {
		s.number++
		s.started, s.drawn, s.pix = s.now().Add(-time.Second), 0, make([]byte, 4*pictureWide*pictureHigh)
	}
	from := s.drawn
	s.drawn = pictureHigh * (at + 1) / pictureSeconds
	draw(s.pix, from, s.drawn, s.number)
	if s.drawn < pictureHigh {
		to.Picture(s.picture(), from)
		return
	}
	s.End(to)
}

// End finishes a picture that is still on its way.
func (s *Space) End(to receiver.Stream) {
	if s.drawn == 0 {
		return
	}
	p := s.picture()
	p.Done = true
	to.Picture(p, 0)
	s.drawn = 0
}

func (s *Space) picture() evidence.Picture {
	return evidence.Picture{
		Number: s.number, Mode: "Robot 36", Width: pictureWide, Height: pictureHigh, StartedAt: s.started,
		Seconds: float64(pictureSeconds*s.drawn) / pictureHigh, Lines: s.drawn, Received: s.drawn, Pix: s.pix,
	}
}

// letters say that a picture is made up, a row of dots each.
var letters = []string{
	"#...# .###. ####. #####   #...# ####.",
	"##.## #...# #...# #....   #...# #...#",
	"#.#.# ##### #...# ####.   #...# ####.",
	"#...# #...# #...# #....   #...# #....",
	"#...# #...# ####. #####   .###. #....",
}

// draw invents some lines: a planet below a dark sky, and what it is.
func draw(pix []byte, from, to, number int) {
	const dot = 6
	left, top := (pictureWide-dot*len(letters[0]))/2, 40
	for y := from; y < to; y++ {
		for x := range pictureWide {
			r, g, b := 8, 10, 30
			dx, dy := x-pictureWide/2, y-460
			switch d := dx*dx + dy*dy; {
			case d < 320*320:
				r, g, b = 20, 90+y/4, 190
				if (x/23+y/17+number)%5 == 0 {
					r, g, b = 60, 140, 70
				}
			case d < 326*326:
				r, g, b = 150, 200, 255
			case (x*37+y*101+number*13)%997 == 0:
				r, g, b = 240, 240, 220
			}
			if row, col := (y-top)/dot, (x-left)/dot; y >= top && x >= left && row < len(letters) && col < len(letters[0]) && letters[row][col] == '#' {
				r, g, b = 255, 200, 60
			}
			copy(pix[4*(y*pictureWide+x):], []byte{byte(r), byte(g), byte(b), 255})
		}
	}
}

func (r *Receiver) lookForPictures(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
	hz, n, space := req.Profile.SSTV.FrequencyHz, 0, NewSpace(r.now)
	e, err := r.stream(ctx, req, hz-aroundHz/2, liveBinHz, aroundHz/liveBinHz, func() {
		if n++; n%int(time.Second/frame) == 0 {
			space.Second(req.Stream, hz)
		}
	})
	if err == nil {
		space.End(req.Stream)
	}
	e.Sweeps, e.Dropouts = 0, new(int)
	return e, err
}

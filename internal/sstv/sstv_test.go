package sstv

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/sstv/sstvtest"
)

func size(mode string) (width, height int) {
	if mode == "Robot 36" {
		return 320, 240
	}
	return 640, 496
}

// receive gives the signal of a test card to a decoder, and returns the pictures that came of it.
func receive(t *testing.T, s sstvtest.Signal) (out []evidence.Picture) {
	t.Helper()
	if s.Silence == 0 {
		s.Silence = 1
	}
	w, h := size(s.Mode)
	i, q := s.Send(sstvtest.Card(w, h))
	lines := 0
	d := New(time.Now, func(p evidence.Picture, from int) {
		switch {
		case p.Done:
			out = append(out, p)
		case from != lines:
			t.Errorf("it tells of line %d after line %d", from, lines)
		default:
			lines = p.Lines
		}
	})
	for at := 0; at < len(i); at += 640 {
		to := min(at+640, len(i))
		d.Add(i[at:to], q[at:to])
	}
	d.Flush()
	return out
}

// off is the mean difference to the test card in one color, over the lines that arrived. shift is
// which line of the card is the first one.
func off(p evidence.Picture, card *image.RGBA, shift int) float64 {
	sum, n := 0.0, 0
	for y := range p.Height {
		if y+shift >= card.Rect.Dy() {
			break
		}
		for x := range p.Width {
			at := 4 * (y*p.Width + x)
			if p.Pix[at+3] == 0 {
				continue
			}
			c := card.RGBAAt(x, y+shift)
			sum += math.Abs(float64(p.Pix[at])-float64(c.R)) + math.Abs(float64(p.Pix[at+1])-float64(c.G)) + math.Abs(float64(p.Pix[at+2])-float64(c.B))
			n += 3
		}
	}
	return sum / float64(max(1, n))
}

func TestPicturesArrive(t *testing.T) {
	for _, c := range []struct {
		name   string
		signal sstvtest.Signal
		lines  int // That have to arrive.
		off    float64
	}{
		{"strong", sstvtest.Signal{Mode: "Robot 36", SNRDB: 40}, 240, 4},
		{"weaker", sstvtest.Signal{Mode: "Robot 36", SNRDB: 15}, 240, 11},
		{"weak", sstvtest.Signal{Mode: "Robot 36", SNRDB: 10}, 236, 18},
		{"at the edge", sstvtest.Signal{Mode: "Robot 36", SNRDB: 6}, 200, 40},
		{"passing at 437 MHz", sstvtest.Signal{Mode: "Robot 36", SNRDB: 20, OffsetHz: 9_500, DriftHz: -150}, 240, 8},
		{"a wrong clock", sstvtest.Signal{Mode: "Robot 36", SNRDB: 20, ClockPPM: 40}, 240, 8},
		{"PD 120", sstvtest.Signal{Mode: "PD 120", SNRDB: 25, OffsetHz: 3_000, DriftHz: -30, ClockPPM: -20}, 496, 6},
		{"PD 180", sstvtest.Signal{Mode: "PD 180", SNRDB: 25}, 496, 6},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := receive(t, c.signal)
			if len(got) != 1 {
				t.Fatalf("%d pictures", len(got))
			}
			p := got[0]
			w, h := size(c.signal.Mode)
			if p.Mode != c.signal.Mode || p.Width != w || p.Height != h || p.Lines != h || p.StartMissed || p.Number != 1 {
				t.Errorf("%s, %d by %d, %d lines, number %d", p.Mode, p.Width, p.Height, p.Lines, p.Number)
			}
			d := off(p, sstvtest.Card(w, h), 0)
			t.Logf("%d lines arrived, off by %.1f", p.Received, d)
			if p.Received < c.lines || d > c.off {
				t.Errorf("only %d lines arrived, off by %.1f", p.Received, d)
			}
		})
	}
}

// Lines that did not arrive stay empty, and those after them are where they belong.
func TestAFadeLeavesAGap(t *testing.T) {
	got := receive(t, sstvtest.Signal{Mode: "Robot 36", SNRDB: 25, Fade: func(s float64) float64 {
		if s > 15 && s < 20 {
			return 0
		}
		return 1
	}})
	if len(got) != 1 || got[0].Lines != 240 || got[0].Received < 200 || got[0].Received > 212 {
		t.Fatalf("%d pictures, %d lines, %d arrived", len(got), got[0].Lines, got[0].Received)
	}
	if p := got[0]; p.Pix[4*320*110+3] != 0 || p.Pix[4*320*30+3] != 255 || p.Pix[4*320*200+3] != 255 {
		t.Error("the gap is not where nothing arrived")
	}
	if d := off(got[0], sstvtest.Card(320, 240), 0); d > 6 {
		t.Errorf("off by %.1f", d)
	}
}

// A picture that was being sent already is shown from there on, and says so.
func TestTheBeginningWasMissed(t *testing.T) {
	for mode, skip := range map[string]float64{"Robot 36": 10.95, "PD 120": 40} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			got := receive(t, sstvtest.Signal{Mode: mode, SNRDB: 20, Skip: skip})
			if len(got) != 1 || !got[0].StartMissed || got[0].Mode != mode {
				t.Fatalf("%d pictures", len(got))
			}
			w, h := size(mode)
			p := got[0]
			d := off(p, sstvtest.Card(w, h), h-p.Height)
			t.Logf("%d lines, %d arrived, off by %.1f", p.Lines, p.Received, d)
			if p.Height != p.Lines || p.Lines < h/2 || d > 8 {
				t.Errorf("%d by %d, %d lines, off by %.1f", p.Width, p.Height, p.Lines, d)
			}
		})
	}
}

// Noise, a carrier without a picture and a voice are no pictures.
func TestNothingElseIsAPicture(t *testing.T) {
	for name, tone := range map[string]func(at float64) float64{
		"noise": nil, "a carrier": func(float64) float64 { return 0 },
		"a voice": func(at float64) float64 {
			return 1500 * (1 + math.Sin(2*math.Pi*3*at)) * (math.Sin(2*math.Pi*180*at) + math.Sin(2*math.Pi*1250*at+3*math.Sin(2*math.Pi*2.2*at)) + math.Sin(2*math.Pi*2100*at)) / 2
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			quiet := sstvtest.Signal{Mode: "Robot 36", SNRDB: 20, Fade: func(float64) float64 { return 0 }}
			i, q := quiet.Send(sstvtest.Card(320, 240))
			phase := 0.0
			for k := range i {
				if tone != nil {
					phase += 2 * math.Pi * tone(float64(k)/RateHz) / RateHz
					i[k] += float32(math.Cos(phase))
					q[k] += float32(math.Sin(phase))
				}
			}
			d := New(time.Now, func(p evidence.Picture, _ int) {
				if p.Done {
					t.Errorf("a picture of %d lines", p.Received)
				}
			})
			d.Add(i, q)
			d.Flush()
		})
	}
}

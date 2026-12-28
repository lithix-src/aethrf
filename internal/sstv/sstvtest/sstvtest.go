// Package sstvtest makes the signal of a picture as the space station sends it, for tests. It
// shares nothing with the decoder, so that a mistake in one of them shows. The station cannot
// transmit.
package sstvtest

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"
)

// RateHz is the rate of the samples.
const RateHz = 64_000

// Signal is what happens to a picture on its way.
type Signal struct {
	Mode string // Robot 36, PD 120 or PD 180.
	// SNRDB is the carrier over the noise in 16 kHz.
	SNRDB float64
	// The frequency is off by OffsetHz at first, and moves by DriftHz each second.
	OffsetHz, DriftHz float64
	// ClockPPM is how much too fast the receiver counts.
	ClockPPM float64
	// Skip leaves out the first seconds, and Fade gives how strong the signal is at a time: 1 is all.
	Skip float64
	Fade func(second float64) float64
	// Silence comes before and after.
	Silence float64
}

// tones collects how long each tone is sent.
type tones struct {
	at   float64
	ends []float64
	hz   []float64
}

func (t *tones) add(ms, hz float64) {
	t.at += ms / 1000
	t.ends, t.hz = append(t.ends, t.at), append(t.hz, hz)
}

func (t *tones) scan(ms float64, line []float64) {
	for _, v := range line {
		t.add(ms/float64(len(line)), 1500+v*800/255)
	}
}

func ycc(c color.Color) (y, ry, by float64) {
	r16, g16, b16, _ := c.RGBA()
	r, g, b := float64(r16>>8), float64(g16>>8), float64(b16>>8)
	return 16 + (65.738*r+129.057*g+25.064*b)/256, 128 + (112.439*r-94.154*g-18.285*b)/256, 128 + (-37.945*r-74.494*g+112.439*b)/256
}

func row(m image.Image, line, width int) (y, ry, by []float64) {
	for x := range width {
		a, b, c := ycc(m.At(x, line))
		y, ry, by = append(y, a), append(ry, b), append(by, c)
	}
	return y, ry, by
}

func mean(a, b []float64) []float64 {
	out := make([]float64, len(a))
	for k := range a {
		out[k] = (a[k] + b[k]) / 2
	}
	return out
}

func header(t *tones, code int) {
	t.add(300, 1900)
	t.add(10, 1200)
	t.add(300, 1900)
	t.add(30, 1200)
	ones := 0
	for k := range 7 {
		if code>>k&1 == 1 {
			t.add(30, 1100)
			ones++
		} else {
			t.add(30, 1300)
		}
	}
	t.add(30, []float64{1300, 1100}[ones%2])
	t.add(30, 1200)
}

func draw(t *tones, mode string, m image.Image) {
	if mode == "Robot 36" {
		header(t, 8)
		for l := range 240 {
			y, ry, by := row(m, l, 320)
			t.add(9, 1200)
			t.add(3, 1500)
			t.scan(88, y)
			if l%2 == 0 {
				t.add(4.5, 1500)
				t.add(1.5, 1900)
				t.scan(44, ry)
			} else {
				t.add(4.5, 2300)
				t.add(1.5, 1900)
				t.scan(44, by)
			}
		}
		return
	}
	code, each := 95, 121.6
	if mode == "PD 180" {
		code, each = 96, 183.04
	}
	header(t, code)
	for l := 0; l < 496; l += 2 {
		y1, ry1, by1 := row(m, l, 640)
		y2, ry2, by2 := row(m, l+1, 640)
		t.add(20, 1200)
		t.add(2.08, 1500)
		t.scan(each, y1)
		t.scan(each, mean(ry1, ry2))
		t.scan(each, mean(by1, by2))
		t.scan(each, y2)
	}
}

// Send returns I and Q of the picture. A full signal has the length 1.
func (s Signal) Send(m image.Image) (i, q []float32) {
	var t tones
	draw(&t, s.Mode, m)
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // Noise needs no secrecy.
	noise := math.Pow(10, -s.SNRDB/20) * math.Sqrt(RateHz/16_000.0/2)
	const deviation = 3_000.0
	k, tone, phase := 0, 0.0, 0.0
	step := (1 - s.ClockPPM/1e6) / RateHz
	for n := 0; ; n++ {
		now := float64(n) * step
		if now > t.at+2*s.Silence-s.Skip {
			return i, q
		}
		sent, on := now-s.Silence+s.Skip, 0.0
		if sent >= s.Skip && sent < t.at {
			on = 1
			if s.Fade != nil {
				on = s.Fade(sent)
			}
			for t.ends[k] < sent {
				k++
			}
			tone += 2 * math.Pi * t.hz[k] * step
			phase += 2 * math.Pi * (s.OffsetHz + s.DriftHz*now + deviation*math.Sin(tone)) * step
		}
		i = append(i, float32(on*math.Cos(phase)+noise*rng.NormFloat64()))
		q = append(q, float32(on*math.Sin(phase)+noise*rng.NormFloat64()))
	}
}

// Card is a picture to send: colored bars, a slope and a line that shows whether it leans.
func Card(width, height int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, width, height))
	bars := []color.RGBA{{230, 230, 230, 255}, {220, 210, 40, 255}, {40, 200, 210, 255}, {40, 180, 60, 255}, {200, 50, 190, 255}, {200, 40, 40, 255}, {40, 60, 200, 255}, {20, 20, 20, 255}}
	for y := range height {
		for x := range width {
			c := bars[x*len(bars)/width]
			switch {
			case y > height*3/4:
				v := uint8(x * 255 / width) //nolint:gosec // At most 255.
				c = color.RGBA{v, v, v, 255}
			case x >= width/2-2 && x < width/2+2:
				c = color.RGBA{255, 255, 255, 255}
			}
			m.SetRGBA(x, y, c)
		}
	}
	return m
}

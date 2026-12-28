// Package sstv reads the pictures that the space station sends to everyone by radio, one line
// after the other, as tones on an FM signal. It is pure: samples go in, and pictures come out.
//
// It gives out no sound, and nothing of what else is on the frequency. A line that did not
// arrive stays empty, and is never made up from the lines beside it.
package sstv

// RateHz is the rate of the samples that a Decoder takes.
const RateHz = 64_000

// toneHz is the rate at which the tone is measured.
const toneHz = RateHz / 4

// What the tones mean.
const (
	syncHz  = 1200
	blackHz = 1500
	whiteHz = 2300
	callHz  = 1900
)

// scan is one color of a line, in milliseconds from the start of the sync pulse.
type scan struct{ from, ms float64 }

// mode is one way to send a picture. All times are from the paper that defined them:
// https://www.darc.de/fileadmin/filemounts/distrikte/q/ortsverbaende/01/images/SSTV/Dayton_Paper.pdf
type mode struct {
	name          string
	code          int // In the header.
	width, height int
	sync          float64 // ms.
	block         float64 // ms from one sync pulse to the next.
	lines         int     // Lines in such a block.
	seconds       float64
	y             []scan // One for each line of the block.
	red, blue     scan
	// Robot 36 sends red with one line and blue with the next. The tone between says which.
	turns   bool
	between float64
}

func pd(name string, code int, each float64) mode {
	const start = 22.08
	return mode{
		name: name, code: code, width: 640, height: 496, sync: 20, block: start + 4*each, lines: 2, seconds: (start + 4*each) * 248 / 1000,
		y: []scan{{start, each}, {start + 3*each, each}}, red: scan{start + each, each}, blue: scan{start + 2*each, each},
	}
}

// modes are the ones that the space station has used.
var modes = []mode{
	{
		name: "Robot 36", code: 8, width: 320, height: 240, sync: 9, block: 150, lines: 1, seconds: 36,
		y: []scan{{12, 88}}, red: scan{106, 44}, blue: scan{106, 44}, turns: true, between: 100,
	},
	pd("PD 120", 95, 121.6),
	pd("PD 180", 96, 183.04),
}

func (m *mode) blocks() int { return m.height / m.lines }

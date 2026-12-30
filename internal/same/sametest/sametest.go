// Package sametest makes the sound of messages as NOAA weather radio sends them. It is only for
// tests.
package sametest

import (
	"math"
	"strings"
)

// Test is a header that is sent every week: Los Angeles and Ventura, for an hour, on the 362nd day.
const Test = "ZCZC-WXR-RWT-006037-006111+0100-3621900-KLOX/NWS-"

const (
	markHz  = 6250.0 / 3
	spaceHz = 1562.5
	bitHz   = 3125.0 / 6
)

// Sound puts a transmission together.
type Sound struct {
	RateHz float64
	// Fast is how much faster the sender's clock is than ours.
	Fast  float64
	PCM   []float32
	phase float64
	due   float64 // Of a sample, that the last bit left over.
}

// Silence adds a pause.
func (s *Sound) Silence(seconds float64) *Sound {
	s.PCM = append(s.PCM, make([]float32, int(seconds*s.RateHz))...)
	return s
}

// Tone adds the 1050 Hz that wake up receivers.
func (s *Sound) Tone(seconds float64) *Sound {
	for range int(seconds * s.RateHz) {
		s.next(1050)
	}
	return s
}

// Burst adds one copy of a text, with its preamble.
func (s *Sound) Burst(text string) *Sound {
	for _, c := range []byte(strings.Repeat("\xab", 16) + text) {
		for k := range 8 {
			hz := spaceHz
			if c>>k&1 == 1 {
				hz = markHz
			}
			s.due += s.RateHz / bitHz / (1 + s.Fast)
			for ; s.due >= 1; s.due-- {
				s.next(hz * (1 + s.Fast))
			}
		}
	}
	return s
}

// Message adds a whole one: the header three times, the tone, a voice that is only silence
// here, and the end three times.
func (s *Sound) Message(header string) *Sound {
	for range 3 {
		s.Burst(header).Silence(1)
	}
	s.Tone(1).Silence(1)
	for range 3 {
		s.Burst("NNNN").Silence(1)
	}
	return s
}

func (s *Sound) next(hz float64) {
	s.phase += 2 * math.Pi * hz / s.RateHz
	s.PCM = append(s.PCM, float32(0.5*math.Sin(s.phase)))
}

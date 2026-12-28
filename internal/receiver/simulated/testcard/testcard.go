// Package testcard holds four seconds of a made-up television program. The picture says that it
// is simulated. It was made with FFmpeg from its own test source.
package testcard

import (
	_ "embed" // For the video.
	"slices"

	"github.com/lithix-src/aetherrf/internal/fmp4"
)

//go:embed testcard.mp4
var video []byte

// seconds is how long the video is.
const seconds = 4.004

// Card gives out the pieces of an endless video, a second each.
type Card struct {
	First  []byte // What a player needs before any other piece.
	about  fmp4.About
	pieces [][]byte
	next   int
}

// New returns a video from its start on.
func New() *Card {
	c := &Card{}
	var split fmp4.Splitter
	err := split.Push(video, func(p []byte) {
		if c.First == nil {
			c.First = p
		} else {
			c.pieces = append(c.pieces, p)
		}
	})
	if err == nil {
		c.about, err = fmp4.Read(c.First)
	}
	if err != nil {
		panic("testcard: " + err.Error()) // It is part of the program.
	}
	return c
}

// Next returns the next second.
func (c *Card) Next() []byte {
	n := len(c.pieces)
	p := slices.Clone(c.pieces[c.next%n])
	c.about.Move(p, -seconds*float64(c.next/n))
	c.next++
	return p
}

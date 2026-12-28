package profile

import (
	"errors"
	"fmt"
)

// LookCloser is the ID of the one recipe whose range comes with the job. Every other recipe
// covers what it says, and nothing else.
const LookCloser = "look-closer"

const (
	mostCloserHz = 200 * megahertz
	aroundHz     = 5 * megahertz
)

// Range is where LookCloser looks.
type Range struct {
	FromHz int64 `json:"from_hz"`
	ToHz   int64 `json:"to_hz"`
}

// Around returns the range that shows one signal best.
func Around(hz int64) Range {
	mid := min(max((hz+megahertz/2)/megahertz*megahertz, MinHz+aroundHz), MaxHz-aroundHz)
	return Range{mid - aroundHz, mid + aroundHz}
}

// Sweep returns how r is measured. It depends on the width alone, so that two looks at the
// same range can be compared. Every choice takes about a second of measuring.
func (r Range) Sweep(g Gains) Sweep {
	s := Sweep{StartHz: r.FromHz, StopHz: r.ToHz, BinWidthHz: 50_000, Sweeps: 40, Gains: g}
	switch width := r.ToHz - r.FromHz; {
	case width <= 20*megahertz:
		s.BinWidthHz, s.Sweeps = MinBinWidthHz, 200
	case width <= 60*megahertz:
		s.BinWidthHz, s.Sweeps = 25_000, 100
	}
	return s
}

// at puts the range of a job into the recipe, if it is the one that takes it.
func (p Profile) at(o Overrides) (Profile, error) {
	switch r := o.Range; {
	case p.ID != LookCloser && r != nil:
		return p, errors.New("range is only for the recipe " + LookCloser + ". Every other one has its own")
	case p.ID != LookCloser:
		return p, nil
	case r == nil:
		return p, errors.New(LookCloser + " needs a range: from_hz and to_hz")
	case o.Live:
		return p, errors.New("live does not go together with " + LookCloser + ", which is one scan")
	case r.ToHz-r.FromHz > mostCloserHz:
		return p, fmt.Errorf("range is %d MHz wide, and %s looks at most at 200 MHz", (r.ToHz-r.FromHz)/megahertz, LookCloser)
	default:
		s := r.Sweep(p.Sweep.Gains)
		p.Sweep = &s
		return p, nil
	}
}

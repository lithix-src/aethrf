package hackrf

import (
	"sync/atomic"
	"time"
)

// A radio sends as many samples as time passes. Whoever got fewer has lost some, or is about to:
// what cannot be read at once waits in aetherrf-rx for up to 4 seconds, and then is thrown away.
const (
	paceOver  = 10 * time.Second
	paceLeast = 0.95 // Of the time that passed. USB and clocks are never off by that much.
)

// pace says whether a computer keeps up with the radio.
type pace struct {
	marks []mark
	ever  atomic.Bool
}

type mark struct {
	at       time.Time
	received float64
}

// slow is told how many seconds of samples were received by now, and looks at the last 10.
func (p *pace) slow(now time.Time, received float64) bool {
	if n := len(p.marks); n == 0 || now.Sub(p.marks[n-1].at) >= time.Second {
		p.marks = append(p.marks, mark{now, received})
	}
	for len(p.marks) > 1 && now.Sub(p.marks[1].at) >= paceOver {
		p.marks = p.marks[1:]
	}
	first := p.marks[0]
	passed := now.Sub(first.at)
	if passed < paceOver || received-first.received >= paceLeast*passed.Seconds() {
		return false
	}
	p.ever.Store(true)
	return true
}

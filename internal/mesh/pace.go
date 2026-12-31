package mesh

import "time"

// A login may send one report a second for as long as it likes, and as many at once as wait after a time
// without a network.
const (
	reportEvery   = time.Second
	reportsAtOnce = 1000
)

// Pace says whether a login reports too often. Its zero value is ready. Only one goroutine may use it.
type Pace struct {
	// full is when each login could send all at once again. Who is not in it can.
	full map[string]time.Time
}

// Take counts one report, unless it is one too many.
func (p *Pace) Take(login string, now time.Time) bool {
	for one, at := range p.full {
		if !at.After(now) || at.Sub(now) > reportsAtOnce*reportEvery { // The second is a clock that went back.
			delete(p.full, one)
		}
	}
	at, busy := p.full[login]
	if !busy {
		at = now
	}
	if at.Add(reportEvery).Sub(now) > reportsAtOnce*reportEvery {
		return false
	}
	if p.full == nil {
		p.full = map[string]time.Time{}
	}
	p.full[login] = at.Add(reportEvery)
	return true
}

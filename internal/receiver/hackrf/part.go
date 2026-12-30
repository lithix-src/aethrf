package hackrf

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/demod"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// part is one broadcast of a reception. It has a length, an end and a watcher of its own.
type part struct {
	req     receiver.Request
	seconds int
	sink    sink
	channel *channel // For television.
	waits   bool     // The radio is about to be tuned anew for it. reception.mu is for that one.

	done chan struct{} // Closed when it has what it wanted, or failed.

	mu           sync.Mutex
	stopped      bool // It takes no more samples.
	enough       bool // It has what it wanted.
	err          error
	first        bool // It was there from the first sample.
	began, until time.Time
	centerHz     int64
}

// newPart prepares a broadcast. set is how the radio has to be tuned.
func (a *Adapter) newPart(ctx context.Context, req receiver.Request) (_ *part, set setting, err error) {
	p := &part{req: req, done: make(chan struct{})}
	if s := req.Profile.Audio; s != nil {
		centerHz := req.CenterHz
		if centerHz == 0 {
			centerHz = demod.CenterHz(s.FrequencyHz)
		}
		p.centerHz = centerHz
		p.seconds, p.sink = s.Seconds, demod.NewAt(s.FrequencyHz, centerHz, a.shown(req, centerHz).Stream)
		return p, setting{centerHz: centerHz, rateHz: demod.RateHz, filterHz: demod.FilterHz}, nil
	}
	tool, err := a.tool(videoTool)
	if err != nil {
		return nil, set, err
	}
	tv := req.Profile.TV
	c, _ := bands.TelevisionAt(tv.FrequencyHz)
	if set = oneOrTwo(c, req.CenterHz); !set.holds(c) {
		return nil, set, fmt.Errorf("channel %d is not taken in at %d Hz", c.Number, set.centerHz)
	}
	p.centerHz, p.channel = set.centerHz, newChannel(c, set)
	p.seconds, p.sink = tv.Seconds, newTelevision(c, set, tv.Program, req.Stream, func() (*converter, error) {
		return convert(ctx, tool, req.Stream.Video)
	})
	return p, set, nil
}

// take makes something of samples, the first of which came after from.
func (p *part) take(iq []byte, from time.Time, first bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stopped {
		return
	}
	if p.began.IsZero() {
		p.began, p.first = from, first
	}
	if _, err := p.sink.Write(iq); err != nil {
		p.err, p.stopped = err, true
		close(p.done)
		return
	}
	p.until = time.Now()
	heard := p.sink.Seconds()
	if p.req.Live {
		select {
		case <-p.req.Finish:
			p.enough = heard >= 0.2 // There was a spectrum by then.
		default:
		}
	} else {
		p.enough = heard >= float64(p.seconds)
	}
	if p.enough {
		p.stopped = true
		close(p.done)
	}
}

// stop returns when the part is not working on samples, and will not again.
func (p *part) stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stopped = true
}

// over says whether it has what it wanted.
func (p *part) over() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.enough
}

// tune prepares for samples of another setting. The caller holds reception.mu.
func (p *part) tune(s setting) {
	p.waits = false
	p.mu.Lock()
	defer p.mu.Unlock()
	if t, ok := p.sink.(*television); ok && !p.stopped && p.centerHz != s.centerHz {
		p.centerHz = s.centerHz
		t.tune(s)
	}
}

// interrupted is told when nothing came for a moment.
func (p *part) interrupted(from, to time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if t, ok := p.sink.(*television); ok && !p.stopped && !p.began.IsZero() {
		t.interrupted(from, to)
	}
}

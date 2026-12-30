package hackrf

import (
	"slices"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/atsc"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/mpegts"
)

// channel reads one television channel, once for everybody who watches it. It works in three
// steps at the same time: taking samples in, reading packets, and making the videos. So a moment
// in which one of them takes long does not hold up the others.
type channel struct {
	is      bands.Television
	decoder *atsc.Decoder
	station *mpegts.Station

	// Of the first step.
	tuned   *setting // New, and not told to the second step yet.
	total   int      // Blocks.
	pace    pace
	samples chan block
	free    chan []byte // Blocks whose samples were read.
	ended   chan struct{}
}

// block is a hundredth of a second: first its samples, and then the packets in them.
type block struct {
	tuned         *setting // Before these samples the radio was tuned anew.
	iq, ts        []byte
	to            []*television // Who watched then.
	before, after atsc.State
	programs      []mpegts.Program
	slow          bool
	rest          bool // It has no samples, only the last packets.
}

const waiting = 50 // Blocks between two steps. More of them wait in aetherrf-rx.

func newChannel(c bands.Television, s setting) *channel {
	return &channel{
		is: c, station: mpegts.New(), decoder: atsc.New(float64(s.rateHz), float64(c.MiddleHz-s.centerHz)),
		samples: make(chan block, waiting), free: make(chan []byte, waiting+2), ended: make(chan struct{}),
	}
}

// begin starts the two later steps.
func (c *channel) begin() {
	packets := make(chan block, waiting)
	go func() {
		defer close(packets)
		var last block
		for next := range c.samples {
			iq := next.iq
			next.before, next.iq = last.after, nil
			next.after = next.before
			if s := next.tuned; s != nil {
				next.ts = c.decoder.Flush(nil)
				c.decoder = c.decoder.Again(float64(s.rateHz), float64(c.is.MiddleHz-s.centerHz))
			}
			if slices.ContainsFunc(next.to, func(t *television) bool { return !t.gone.Load() }) {
				next.ts = c.decoder.Push(iq, next.ts)
				next.after = c.decoder.State()
			}
			c.free <- iq[:0]
			last = next
			packets <- next
		}
		// What is left belongs to those who watched to the end.
		last.before, last.ts = last.after, c.decoder.Flush(nil)
		last.after, last.rest = c.decoder.State(), true
		packets <- last
	}()
	go func() {
		defer close(c.ended)
		for b := range packets {
			c.station.Push(b.ts)
			b.programs = c.station.Programs()
			var all sync.WaitGroup
			for _, t := range b.to {
				all.Go(func() { t.packets(c.station, b) })
			}
			all.Wait()
		}
	}()
}

// tune prepares for samples of another setting. Nothing is pushed meanwhile.
func (c *channel) tune(s setting) {
	c.tuned = &s
	c.pace.marks = nil // Nothing comes while the radio is set, and the computer is not the cause.
}

// push takes whole blocks, and says for how many of them each one watched.
func (c *channel) push(iq []byte, s setting, watched map[*television]int) {
	size := s.chunk()
	for n := 0; len(iq) >= size; n, iq = n+1, iq[size:] {
		c.total++
		b := block{slow: c.pace.slow(time.Now(), float64(c.total)/100)}
		for t, blocks := range watched {
			if n < blocks {
				b.to = append(b.to, t)
			}
		}
		if len(b.to) == 0 {
			continue
		}
		select {
		case b.iq = <-c.free:
		default: // At most as many are made as can wait.
		}
		b.iq = append(b.iq, iq[:size]...)
		b.tuned, c.tuned = c.tuned, nil
		c.samples <- b
	}
}

// end returns when everything that was pushed is read. Nothing can be pushed after it.
func (c *channel) end() {
	close(c.samples)
	<-c.ended
}

// watched says whether any of them watches this channel.
func (c *channel) watched(parts []*part) bool {
	return slices.ContainsFunc(parts, func(p *part) bool { return p.channel == c })
}

// viewers says how many blocks each one took that the channel did not get yet.
func (c *channel) viewers(parts []*part) map[*television]int {
	watched := map[*television]int{}
	for _, p := range parts {
		if t, ok := p.sink.(*television); ok && p.channel == c && t.fresh > 0 {
			watched[t], t.fresh = t.fresh, 0
		}
	}
	return watched
}

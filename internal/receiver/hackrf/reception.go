package hackrf

import (
	"context"
	"errors"
	"io"
	"slices"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// reception is one run of the program that passes samples on, and the broadcasts that are made of
// them. The first one starts it, others can join, and it ends with the last. Nothing but their
// sound, video and spectra leaves it.
type reception struct {
	a      *Adapter
	req    receiver.Request // Of the first one. The radio is set as it says.
	stderr tail

	mu       sync.Mutex
	parts    []*part
	closing  bool // The last one left. Nobody can join any more.
	set      setting
	move     move
	channels []*channel // Only for television, and at most two that are watched.

	cancel context.CancelFunc
	finish chan struct{} // Closed when the last one has what it wanted.
	ended  chan struct{} // Closed when the program is gone. After that, these are set:
	serial string        // Set before the first sample already.
	out    output
	err    error

	rest  []byte    // Samples that do not fill a block yet.
	upTo  time.Time // When the samples before those had come.
	more  bool      // Some were passed on.
	since time.Time // When the last ones came before the radio was tuned anew. Zero if it was not.
}

// receive is Observe for a public broadcast.
func (a *Adapter) receive(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
	p, set, err := a.newPart(ctx, req)
	if err != nil {
		return evidence.Evidence{}, err
	}
	r, err := a.join(ctx, p, set)
	if err != nil {
		return evidence.Evidence{}, err
	}
	select {
	case <-p.done:
	case <-ctx.Done():
	case <-r.ended:
	}
	last := r.leave(p)
	if t, ok := p.sink.(*television); ok {
		if ctx.Err() != nil {
			t.gone.Store(true)
		}
		defer t.Flush() // In any case, because it still works on what it got.
	}
	switch {
	case ctx.Err() != nil:
		if last {
			r.cancel()
			<-r.ended
		}
		return evidence.Evidence{}, ctx.Err()
	case p.err != nil:
		if last {
			r.cancel()
			<-r.ended
		}
		return evidence.Evidence{}, alone(p.err, !last)
	case !p.over():
		return evidence.Evidence{}, alone(r.err, false) // The program ended before it.
	}
	said := output{r.stderr.String()}
	if last {
		<-r.ended
		if said = r.out; r.err != nil {
			return evidence.Evidence{}, alone(r.err, false)
		}
	}
	p.sink.Flush()
	return r.evidence(p, said, last)
}

// evidence is what one broadcast has, while others may go on.
func (r *reception) evidence(p *part, said output, last bool) (evidence.Evidence, error) {
	gains, err := r.a.applied(p.req.Profile.Gains(), said)
	if err != nil {
		return evidence.Evidence{}, alone(err, !last)
	}
	e := evidence.Evidence{Mode: evidence.ModeHackRF, HardwareSerial: r.serial, AppliedGains: gains, StartedAt: p.began, EndedAt: p.until}
	if last && p.first {
		e.Dropouts = said.lost() // The program counts from its start to its end, and says it only then.
	} else if n := said.lost(); last && n != nil && *n == 0 {
		e.Dropouts = n
	}
	e.Summary, e.Spectrum = r.a.seen(p.sink, p.centerHz)
	return e, nil
}

// alone is a fault for one broadcast. Without others it is one of the radio.
func alone(err error, others bool) error {
	var f *evidence.Fault
	if errors.As(err, &f) {
		own := *f
		own.Alone = others
		return &own
	}
	if others {
		return &evidence.Fault{Kind: evidence.ReceiverUnavailable, Reason: evidence.ReasonAdapterError, Detail: err.Error(), Alone: true}
	}
	return err
}

// join adds a broadcast to what is received now, or starts to receive.
func (a *Adapter) join(ctx context.Context, p *part, set setting) (*reception, error) {
	for {
		a.mu.Lock()
		r := a.on
		if r == nil {
			r = &reception{a: a, req: p.req, set: set, move: move{told: make(chan struct{})}, finish: make(chan struct{}), ended: make(chan struct{}), parts: []*part{p}}
			r.tuneIn(p)
			// It goes on when the one that started it leaves.
			var own context.Context
			own, r.cancel = context.WithCancel(context.WithoutCancel(ctx))
			a.on = r
			a.mu.Unlock()
			go r.run(own)
			return r, nil
		}
		joined, err := r.add(p, set)
		a.mu.Unlock()
		if joined || err != nil {
			return r, err
		}
		select {
		case <-r.ended:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// add returns false if it has to wait until this reception has ended.
func (r *reception) add(p *part, set setting) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case r.closing:
		return false, nil
	case p.req.Profile.Gains() != r.req.Profile.Gains():
		return false, alone(errors.New("the radio is set for other broadcasts"), true)
	case r.move.to == set:
		p.waits = true // It comes with the one that the radio moves for.
	case set != r.set:
		if err := r.ask(p, set); err != nil {
			return false, err
		}
	}
	r.tuneIn(p)
	r.parts = append(r.parts, p)
	return true, nil
}

// tuneIn gives a viewer the channel that is read for all who watch it.
func (r *reception) tuneIn(p *part) {
	if p.channel == nil {
		return
	}
	for _, c := range r.channels {
		if c.is == p.channel.is {
			p.channel = c
			return
		}
	}
	p.channel.begin()
	r.channels = append(r.channels, p.channel)
}

// leave returns true for the last one. Then the program is told to stop.
func (r *reception) leave(p *part) (last bool) {
	p.stop()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.parts = slices.DeleteFunc(slices.Clone(r.parts), func(o *part) bool { return o == p })
	if len(r.parts) > 0 || r.closing {
		return false
	}
	r.closing = true
	close(r.finish)
	return true
}

func (r *reception) run(ctx context.Context) {
	defer close(r.ended)
	defer func() {
		r.mu.Lock()
		r.closing = true
		r.mu.Unlock()
		r.a.mu.Lock()
		r.a.on = nil
		r.a.mu.Unlock()
	}()
	defer r.cancel()
	defer func() {
		for _, c := range r.channels { // Nobody can join any more.
			c.end()
		}
	}()
	for r.out, r.err = r.start(ctx); r.err == nil && r.moved(); {
		r.out, r.err = r.start(ctx)
	}
	if r.err != nil {
		if r.more {
			r.err = &startedError{r.err}
		}
		r.err = r.a.failed(ctx, r.req, r.err)
	}
}

func (r *reception) start(ctx context.Context) (output, error) {
	what, err := r.a.ready(ctx, listenTool, r.req)
	if err != nil {
		return output{}, err
	}
	defer what.done()
	if r.serial == "" { // Others may read it by now.
		r.serial = r.a.board
	}
	hz, to := r.a.widened(r.set.centerHz, samples{r: r})
	read, closed, err := r.a.gate.open(ctx, func(from io.Reader) error { return r.read(from, to) })
	if err != nil {
		return output{}, err
	}
	defer closed()
	args := r.a.samplesArgs(r.serial, r.req.Profile.Gains(), hz, r.set.rateHz, r.set.filterHz)
	if r.set.tv {
		args = append(args, "-u", "tv")
	}
	ended := make(chan struct{})
	defer close(ended)
	stop := r.until(ended)
	out, err := endlessSaying(ctx, stop, stop, &r.stderr, what, read, args...)
	if err == nil {
		_, err = r.a.applied(r.req.Profile.Gains(), out)
	}
	return out, err
}

// read passes on what the program sends, after the receiver settled.
func (r *reception) read(from io.Reader, to io.Writer) error {
	rateHz := r.a.rateHz()
	if r.set.tv {
		rateHz = int64(r.set.rateHz)
	}
	if _, err := io.CopyN(io.Discard, from, 2*rateHz*int64(settle/time.Millisecond)/1000); err != nil {
		return nil //nolint:nilerr // It ended early, and its exit says why.
	}
	r.upTo = time.Now()
	r.again()
	buf := make([]byte, 256<<10)
	for {
		n, err := from.Read(buf)
		if _, err := to.Write(buf[:n]); err != nil {
			return err
		}
		if errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return err
		}
	}
}

// samples is the reception as the place where samples go.
type samples struct {
	sink // Never used: a reception has no sound and no spectrum of its own.
	r    *reception
}

// Write takes any number of bytes and gives whole chunks to every broadcast at once.
func (s samples) Write(iq []byte) (int, error) {
	r := s.r
	r.rest = append(r.rest, iq...)
	whole := r.rest[:len(r.rest)/r.set.chunk()*r.set.chunk()]
	if len(whole) == 0 {
		return len(iq), nil
	}
	now := time.Now()
	r.mu.Lock()
	parts := slices.DeleteFunc(slices.Clone(r.parts), func(p *part) bool { return p.waits })
	channels := slices.Clone(r.channels)
	r.mu.Unlock()
	var all sync.WaitGroup
	for _, p := range parts {
		all.Go(func() { p.take(whole, r.upTo, !r.more) })
	}
	all.Wait()
	for _, c := range channels {
		c.push(whole, r.set, c.viewers(parts))
	}
	r.upTo, r.more = now, true
	r.rest = r.rest[:copy(r.rest, r.rest[len(whole):])]
	return len(iq), nil
}

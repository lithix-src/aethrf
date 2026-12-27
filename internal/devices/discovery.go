package devices

import (
	"cmp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

const (
	// Needed is how many times in a row the same remote has to be heard. Someone else's
	// remote is hardly ever pressed like that while one listens.
	Needed = 3
	// Window is how much time all of these presses have.
	Window = 20 * time.Second
	// together is how far apart two readings of the same press can be.
	together = 500 * time.Millisecond
	// mostHeard bounds the memory of one discovery.
	mostHeard = 200
)

// States of a discovery.
const (
	Listening = "listening"
	Found     = "found"
	Several   = "several" // More than one remote was pressed like that, so none is offered.
	NoCode    = "no_code" // Only a remote was heard that sends nothing of its own.
	Nothing   = "nothing"
)

// Discovery finds the remote that an owner presses. It holds codes in memory, and gives one
// away only as the Candidate, which is meant for registering it.
type Discovery struct {
	mu    sync.Mutex
	heard []*pressed
	ended bool
}

type pressed struct {
	id   string // What has to be the same each time.
	last Press
	at   []time.Time
	code []Part // What was the same each time.
}

// Candidate is the remote that was pressed often enough.
type Candidate struct {
	Device evidence.Device
	Secret Secret
	At     time.Time // Of the last press, on the clock of the samples.
}

// Hear takes one transmission.
func (d *Discovery) Hear(p Press) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.ended || d.state() == Found {
		return
	}
	id := p.Device.Model + "\x00" + p.Secret.Key
	if p.Device.CodeType != evidence.UnknownCode {
		for _, part := range p.Secret.Code {
			id += "\x00" + part.Name + "=" + part.Value
		}
	}
	i := slices.IndexFunc(d.heard, func(h *pressed) bool { return h.id == id })
	if i < 0 {
		if len(d.heard) == mostHeard {
			return
		}
		d.heard, i = append(d.heard, &pressed{id: id, code: p.Secret.Code}), len(d.heard)
	}
	h := d.heard[i]
	h.last, h.at = p, append(h.at, p.At)
	h.code = slices.DeleteFunc(slices.Clone(h.code), func(old Part) bool { return !slices.Contains(p.Secret.Code, old) })
	h.at = slices.DeleteFunc(h.at, func(t time.Time) bool { return p.At.Sub(t) > Window })
}

// End says that nothing more comes.
func (d *Discovery) End() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.ended = true
}

// distinct returns the remotes that were pressed at least twice lately, most presses first.
// Several readings of the same presses count as one remote, and the surest one is taken.
func (d *Discovery) distinct() []*pressed {
	var latest time.Time
	for _, h := range d.heard {
		if h.last.At.After(latest) {
			latest = h.last.At
		}
	}
	var some []*pressed
	for _, h := range d.heard {
		if len(h.at) > 1 && latest.Sub(h.last.At) <= Window {
			some = append(some, h)
		}
	}
	slices.SortStableFunc(some, func(a, b *pressed) int {
		return cmp.Or(cmp.Compare(len(b.at), len(a.at)), cmp.Compare(b.last.surer, a.last.surer), strings.Compare(a.last.Device.Model, b.last.Device.Model))
	})
	var out []*pressed
	for _, h := range some {
		if !slices.ContainsFunc(out, func(o *pressed) bool { return h.within(o) }) {
			out = append(out, h)
		}
	}
	return out
}

// within reports whether every press of h is also one of o.
func (h *pressed) within(o *pressed) bool {
	return !slices.ContainsFunc(h.at, func(t time.Time) bool {
		return !slices.ContainsFunc(o.at, func(u time.Time) bool { return u.Sub(t).Abs() <= together })
	})
}

func (d *Discovery) state() string {
	some := d.distinct()
	switch {
	case len(some) == 0 || len(some[0].at) < Needed:
		if d.ended {
			return Nothing
		}
		return Listening
	case len(some) > 1:
		return Several
	case some[0].last.Secret.Key == "":
		return NoCode
	}
	return Found
}

// State says how far it is, and how many of the presses that are needed were heard.
func (d *Discovery) State() (state string, presses int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, h := range d.heard {
		presses = max(presses, len(h.at))
	}
	return d.state(), min(presses, Needed)
}

// Candidate returns the remote that was found.
func (d *Discovery) Candidate() (c Candidate, ok bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.state() != Found {
		return c, false
	}
	h := d.distinct()[0]
	c = Candidate{h.last.Device, Secret{h.last.Secret.Key, h.code}, h.last.At}
	c.Device.Messages = len(h.at)
	return c, true
}

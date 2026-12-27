// Package devices makes sense of what rtl_433 says about wireless sensors, car keys and other
// remotes. It is pure: lines go in, and results come out.
//
// The fixed code of a remote opens what it belongs to. So nothing that comes out of here
// contains the code of a remote, or of anything that could be one, except in a Secret. That is
// given to nobody but the caller who asked for presses, which is an owner registering a
// remote of their own. What else is let through is listed by name: a field or a model that is
// not known here is left out.
package devices

import (
	"cmp"
	"encoding/json"
	"log/slog"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

const (
	// Apart separates two transmissions of one sender. One transmission repeats its message
	// several times within less.
	Apart = 700 * time.Millisecond
	// settled is how long the decoder waits for other readings of the same transmission.
	settled = 100 * time.Millisecond
	// recently is how long a device stays in the live list. Many sensors send once a minute or less.
	recently = 10 * time.Minute
	// mostDevices bounds the memory of a long session.
	mostDevices = 5_000
)

// WideAboveHz is from where on sensors use more bandwidth than the narrow band has. Below it,
// rtl_433 reads more of its own test recordings at the lower rate.
const WideAboveHz = 800_000_000

// Registered is a remote that an owner registered as their own.
type Registered struct {
	ID, Name string
	Key      string // As Secret has it.
}

// Press is one transmission of a remote, or of something that may be one.
type Press struct {
	At     time.Time // On the clock of the samples.
	Device evidence.Device
	Secret Secret
	// surer orders several readings of one transmission. The highest is taken.
	surer int
}

// Secret is what makes a remote the one it is. It never prints itself.
type Secret struct {
	Key  string // The model, and what stays the same whichever button is pressed. Empty if it has nothing of its own.
	Code []Part // The whole fixed code. Empty for a code that changes.
}

// Part is one part of a code, as the decoder names it.
type Part struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

const hidden = "[code withheld]"

func (Secret) String() string { return hidden }

// GoString hides it from %#v.
func (Secret) GoString() string { return hidden }

// MarshalJSON hides it from every kind of message.
func (Secret) MarshalJSON() ([]byte, error) { return json.Marshal(hidden) }

// LogValue hides it from the log.
func (Secret) LogValue() slog.Value { return slog.StringValue(hidden) }

// Decoder is one session. Its methods can be called from several goroutines.
type Decoder struct {
	now     func() time.Time
	mine    []Registered
	pressed func(Press)

	mu       sync.Mutex
	messages int
	seen     map[string]*sender
	// Readings of one transmission: several decoders often take it for their own.
	stamp   string
	waiting []reading
	since   time.Time
}

// reading is one line that made sense.
type reading struct {
	Press
	identity string // Within this session only.
}

type sender struct {
	device evidence.Device
	last   time.Time // On the clock of the samples.
}

// New returns a decoder. pressed, if set, is told about every remote. It must return at once.
func New(now func() time.Time, mine []Registered, pressed func(Press)) *Decoder {
	return &Decoder{now: now, mine: mine, pressed: pressed, seen: map[string]*sender{}}
}

// Line takes one line of JSON. What is not a message is ignored.
func (d *Decoder) Line(line []byte) {
	var f fields
	if json.Unmarshal(line, &f) != nil {
		return
	}
	r, ok := read(f)
	if !ok {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	stamp := f.text("time")
	if stamp != d.stamp {
		d.settle()
	}
	if r.At = d.now(); stamp != "" {
		if at, err := time.ParseInLocation("2006-01-02 15:04:05", stamp, time.UTC); err == nil {
			r.At = at
		}
	}
	if len(d.waiting) == 0 {
		d.stamp, d.since = stamp, d.now()
	}
	d.waiting = append(d.waiting, r)
}

// settle takes the surest reading of a transmission. Whether it is a remote decides first, so
// that a remote that also looks like a sensor stays a remote.
func (d *Decoder) settle() {
	if len(d.waiting) == 0 {
		return
	}
	best := slices.MaxFunc(d.waiting, func(a, b reading) int {
		return cmp.Or(cmp.Compare(a.surer, b.surer), cmp.Compare(b.Device.Model, a.Device.Model))
	})
	d.waiting = d.waiting[:0]
	d.hear(best)
}

func (d *Decoder) hear(r reading) {
	now := evidence.At(d.now())
	s := d.seen[r.identity]
	if s == nil {
		d.messages++
		if len(d.seen) >= mostDevices {
			return
		}
		s = &sender{device: r.Device}
		s.device.Number, s.device.FirstHeard = len(d.seen)+1, now
		if i := slices.IndexFunc(d.mine, func(m Registered) bool { return r.Secret.Key != "" && m.Key == r.Secret.Key }); i >= 0 {
			s.device.RegisteredID, s.device.Name, s.device.Withheld = d.mine[i].ID, d.mine[i].Name, ""
		}
		d.seen[r.identity] = s
	} else if gap := r.At.Sub(s.last); gap < Apart && gap > -Apart {
		s.last = r.At // The same transmission goes on.
		s.device.LastHeard = now
		return
	} else {
		d.messages++
		learn(&s.device, r.Device)
	}
	s.last = r.At
	s.device.Messages++
	s.device.LastHeard, s.device.LevelDB = now, max(s.device.LevelDB, r.Device.LevelDB)
	if d.pressed != nil && (s.device.Group != evidence.Sensor || r.Secret.Key != "") {
		d.pressed(r.Press)
	}
}

// learn takes over what a later message says. Slices are replaced and never written to, so
// a copy that was handed out stays as it is.
func learn(old *evidence.Device, now evidence.Device) {
	old.Checked = old.Checked || now.Checked
	old.Button = now.Button
	old.States = now.States
	values := slices.Clone(now.Values)
	for _, v := range old.Values {
		// A weather station sends its values in turns.
		if !slices.ContainsFunc(values, func(n evidence.Value) bool { return n.Quantity == v.Quantity && n.Number == v.Number }) {
			values = append(values, v)
		}
	}
	slices.SortStableFunc(values, order)
	old.Values = values
}

// listed says whether something is sure enough to be shown. Noise can look like a message by
// chance, but hardly one that has a checksum, or like a known remote.
func listed(v evidence.Device) bool {
	return v.Messages > 1 || v.Checked || v.Group == evidence.Remote
}

// Decoded returns everything that was read.
func (d *Decoder) Decoded() evidence.Decoded { return d.decoded(time.Time{}, 0) }

// Recent returns what was read, with only the devices that were heard lately.
func (d *Decoder) Recent(now time.Time) evidence.Decoded {
	return d.decoded(now.Add(-recently), settled)
}

func (d *Decoder) decoded(since time.Time, wait time.Duration) evidence.Decoded {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.now().Sub(d.since) >= wait {
		d.settle()
	}
	out := evidence.Decoded{Messages: d.messages}
	for _, s := range d.seen {
		switch {
		case !listed(s.device):
			out.HeardOnce++
		case since.IsZero() || s.device.LastHeard >= evidence.At(since):
			one := s.device
			one.LevelDB = math.Round(one.LevelDB*10) / 10
			out.Devices = append(out.Devices, one)
		}
	}
	slices.SortFunc(out.Devices, func(a, b evidence.Device) int {
		return cmp.Or(cmp.Compare(groups[a.Group], groups[b.Group]), cmp.Compare(b.LastHeard, a.LastHeard), cmp.Compare(a.Number, b.Number))
	})
	return out
}

var groups = map[string]int{evidence.Sensor: 0, evidence.Remote: 1, evidence.OtherDevice: 2}

// fields are what one line says. Values keep the form in which the decoder wrote them.
type fields map[string]json.RawMessage

func (f fields) text(name string) string {
	raw, ok := f[name]
	if !ok {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	return string(raw)
}

func (f fields) number(name string) (float64, bool) {
	var v float64
	raw, ok := f[name]
	return v, ok && json.Unmarshal(raw, &v) == nil
}

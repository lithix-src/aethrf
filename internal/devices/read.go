package devices

import (
	"cmp"
	"slices"
	"strings"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// How sure a reading of a transmission is, compared with others of the same one.
const (
	surerOther = iota
	surerUnchecked
	surerChecked
	surerRemote
)

// about are fields that describe the reception, and not the sender.
var about = []string{"time", "model", "mod", "freq", "freq1", "freq2", "rssi", "snr", "noise", "mic", "battery_ok", "repeat", "protocol"}

// never are fields that nobody gets to see, also not the owner of a registered remote: a PIN
// that someone typed in, and what only looks like a code because it is encrypted.
var never = []string{"pin", "extradata", "encrypted", "encrypted_id", "encrypted_status", "rolling", "counter", "sequence", "seq", "secret_knock"}

// checksums are the integrity checks that chance does not easily pass. Parity is not one.
var checksums = []string{"CRC", "CHECKSUM", "DIGEST", "CMAC"}

// read turns a line into what may be said about it. ok is false if it is no message.
func read(f fields) (r reading, ok bool) {
	model := clean(f.text("model"), 40)
	if model == "" {
		return r, false
	}
	level, _ := f.number("rssi")
	checked := slices.Contains(checksums, strings.ToUpper(f.text("mic")))
	r.Device = evidence.Device{Model: model, Checked: checked, LevelDB: level}
	if m, known := remotes[model]; known || remoteEvent(f, model) {
		if !known {
			m = remote{kind: "alarm_remote", code: evidence.FixedCode}
		}
		if f.text("id") == "0" {
			return r, false // No remote has this. Other protocols look like it.
		}
		r.remote(f, model, m)
		return r, true
	}
	values, kind := measure(f)
	switch named, known := sensors[model]; {
	case f.text("type") == "TPMS":
		kind = "tire"
	case known && (checked || model == "Interlogix-Security"):
		kind = named
	case len(values) == 0:
		r.other(f, model)
		return r, true
	}
	r.surer = surerUnchecked
	if checked {
		r.surer = surerChecked
	}
	d := &r.Device
	d.Group, d.Kind, d.Values, d.States, d.Channel = evidence.Sensor, kind, values, states(f), clean(f.text("channel"), 8)
	id := clean(f.text("id"), 24)
	r.identity = strings.Join([]string{model, id, d.Channel}, "\x00")
	switch {
	case id == "":
	case slices.Contains(shared, model):
		// Arm and disarm buttons use the same protocol, so this may be one.
		d.Withheld = evidence.MayBeRemote
		r.Secret = secret(f, model, remote{code: evidence.FixedCode})
	case !checked:
		d.Withheld = evidence.Unchecked
	default:
		d.ID = id
	}
	return r, true
}

func (r *reading) remote(f fields, model string, m remote) {
	r.surer = surerRemote
	d := &r.Device
	d.Group, d.Kind, d.CodeType, d.Withheld = evidence.Remote, m.kind, m.code, evidence.IsRemote
	d.Button, d.States = button(f, m), battery(f)
	r.Secret = secret(f, model, m)
	r.identity = cmp.Or(r.Secret.Key, model)
	if r.Secret.Key == "" {
		d.Withheld = ""
	}
}

// other is something that the station cannot place. Its model is a guess: cheap remotes are
// often taken for something else, so nothing of what they sent is passed on.
func (r *reading) other(f fields, model string) {
	r.surer = surerOther
	d := &r.Device
	d.Group, d.Kind, d.CodeType, d.Withheld = evidence.OtherDevice, "unknown", evidence.UnknownCode, evidence.MayBeRemote
	r.Secret = secret(f, model, remote{code: evidence.UnknownCode})
	r.identity = cmp.Or(r.Secret.Key, model)
	if r.Secret.Key == "" {
		d.Withheld = ""
	}
}

// secret collects what identifies a remote, and its code if that is always the same.
func secret(f fields, model string, m remote) (s Secret) {
	id := m.id
	if len(id) == 0 {
		id = []string{"id", "house_id", "housecode", "dipswitch", "address"}
	}
	for _, name := range id {
		if v := f.text(name); v != "" {
			s.Key += "\x00" + name + "=" + v
		}
	}
	if s.Key == "" && m.code == evidence.UnknownCode && f.text("code") != "" {
		s.Key = "\x00code=" + f.text("code")
	}
	if s.Key == "" {
		return s
	}
	s.Key = model + s.Key
	if m.code == evidence.RollingCode {
		return s
	}
	for name := range f {
		if !slices.Contains(about, name) && !slices.Contains(never, name) {
			s.Code = append(s.Code, Part{name, f.text(name)})
		}
	}
	slices.SortFunc(s.Code, func(a, b Part) int { return cmp.Compare(a.Name, b.Name) })
	return s
}

// button returns the name or number of a button if the model has one that can be read.
func button(f fields, m remote) string {
	switch {
	case m.button == "":
		return ""
	case m.button == "button1": // One field for each button.
		var on []string
		for _, n := range []string{"1", "2", "3", "4"} {
			if f.text("button"+n) == "PRESSED" {
				on = append(on, n)
			}
		}
		return strings.Join(on, " and ")
	}
	v := clean(f.text(m.button), 24)
	if strings.HasPrefix(strings.ToLower(v), "unknown") || v == "?" {
		return ""
	}
	return v
}

// remoteEvent reports whether a security system's message came from a button.
func remoteEvent(f fields, model string) bool {
	switch model {
	case "Interlogix-Security":
		return !slices.Contains([]string{"contact", "motion", "heat", "glass", "freeze", "smoke"}, f.text("subtype"))
	case "X10-Security":
		e := strings.ToUpper(f.text("event"))
		return !strings.Contains(e, "DOOR") && !strings.Contains(e, "MOTION")
	}
	return false
}

// clean keeps what can be shown in one short line.
func clean(s string, most int) string {
	s = strings.Map(func(c rune) rune {
		if c < ' ' || c > '~' {
			return -1
		}
		return c
	}, s)
	return strings.TrimSpace(s[:min(len(s), most)])
}

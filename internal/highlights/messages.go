package highlights

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
)

const unchecked = "Whether it is true. The station cannot check what a sender says."

func (f *finder) messages() {
	if f.Read.Count() == 0 {
		about, _ := bands.ReadingOf(f.ReadingKind)
		f.add(Highlight{
			Kind: "none_heard", Weight: Context, Basis: Decoded, Sources: []Source{f.own("/decoded")},
			Title:      about.None,
			Plain:      "The station listened, and read nothing that is sure enough to list.",
			Technical:  fmt.Sprintf("%s with a correct checksum or format, and %s heard only once.", count(f.Read.Messages, "message", "messages"), count(f.Read.HeardOnce, "sender", "senders")),
			CannotTell: "Whether nothing was near. The antenna, its place and the time all matter.",
			Actions:    []string{scanAgain, antenna},
		}, "")
		return
	}
	f.aircraft(f.Read.Aircraft)
	f.ships(f.Read.Ships)
	f.devices(f.Read.Devices)
}

// from completes a highlight about one sender.
func (f *finder) from(i int, h Highlight) Highlight {
	h.Sender = &Sender{f.ReadingKind, i}
	h.Sources = []Source{{f.path + "/" + f.ReadingKind, "/" + f.ReadingKind + "/" + strconv.Itoa(i)}}
	return h
}

// some adds how many senders have something in common.
func (f *finder) some(n int, h Highlight) {
	if n > 0 {
		h.Weight, h.Sources = Context, []Source{{f.path + "/" + f.ReadingKind, "/" + f.ReadingKind}}
		f.add(h, "")
	}
}

func (f *finder) aircraft(all []evidence.Aircraft) {
	noPosition, others := 0, 0
	for i, a := range all {
		if a.Latitude == nil {
			noPosition++
		}
		if a.AddressKind == evidence.AddressOther {
			others++
		}
		if a.Category == "emergency_vehicle" {
			f.add(f.from(i, Highlight{
				Kind: "emergency_vehicle", Weight: Notable, Basis: SenderSaid, Subject: a.Address,
				Title:      "An emergency vehicle: " + cmp.Or(a.Callsign, a.Address),
				Plain:      "A vehicle on the ground of an airport says that it is one for emergencies.",
				Technical:  "Emitter category: surface emergency vehicle. Address " + a.Address + ".",
				CannotTell: "Whether there is an emergency. Such vehicles also drive on ordinary days.",
			}), strconv.Itoa(i))
		}
	}
	extreme := func(kind, title, unit string, value func(evidence.Aircraft) (float64, bool), sign float64) {
		best, n := -1, 0
		for i, a := range all {
			v, ok := value(a)
			if !ok {
				continue
			}
			n++
			if best >= 0 {
				if b, _ := value(all[best]); sign*v <= sign*b {
					continue
				}
			}
			best = i
		}
		if n < 2 {
			return
		}
		a := all[best]
		v, _ := value(a)
		f.add(f.from(best, Highlight{
			Kind: kind, Weight: Notable, Basis: SenderSaid, Subject: a.Address,
			Title:      title + ": " + cmp.Or(a.Callsign, a.Address),
			Plain:      fmt.Sprintf("It said %s %s, more than any other here.", strconv.FormatFloat(v, 'f', -1, 64), unit),
			Technical:  fmt.Sprintf("%s %s, among %d aircraft that sent this. Address %s. The last value of each counts.", strconv.FormatFloat(v, 'f', -1, 64), unit, n, a.Address),
			CannotTell: unchecked,
		}), "")
		if sign < 0 {
			last := &f.out[len(f.out)-1]
			last.Plain = strings.Replace(last.Plain, "more", "less", 1)
		}
	}
	altitude := func(a evidence.Aircraft) (float64, bool) {
		if a.AltitudeFt == nil || a.OnGround != nil && *a.OnGround {
			return 0, false
		}
		return float64(*a.AltitudeFt), true
	}
	extreme("highest_aircraft", "Highest", "ft", altitude, 1)
	extreme("lowest_aircraft", "Lowest in the air", "ft", altitude, -1)
	extreme("fastest_aircraft", "Fastest", "kt", func(a evidence.Aircraft) (float64, bool) {
		if a.SpeedKt == nil {
			return 0, false
		}
		return *a.SpeedKt, true
	}, 1)
	f.some(noPosition, Highlight{
		Kind: "no_position", Basis: Decoded,
		Title:      fmt.Sprintf("%d of %d gave no position", noPosition, len(all)),
		Plain:      "They were heard, and the station did not receive where they are.",
		Technical:  "A position takes two messages of different format, close together. The value is absent, and not estimated.",
		CannotTell: "Where they are.",
	})
	f.some(others, Highlight{
		Kind: "other_addresses", Basis: Decoded,
		Title:      count(others, "address was chosen by its sender", "addresses were chosen by their senders"),
		Plain:      "These do not use the fixed address of an aircraft, so the same one can have another address next time.",
		Technical:  "address_kind is other: not an address that ICAO assigned.",
		CannotTell: "Which aircraft it is, or whether two records show the same one.",
	})
}

func (f *finder) ships(all []evidence.Ship) {
	marks := 0
	for i, s := range all {
		name := cmp.Or(s.Name, s.MMSI)
		if s.Virtual {
			marks++
		}
		switch {
		case s.Kind == evidence.EmergencyDevice:
			f.add(f.from(i, Highlight{
				Kind: "emergency_beacon", Weight: Look, Basis: Decoded, Subject: s.MMSI,
				Title:      "An emergency beacon, or a test of one",
				Plain:      "A beacon for emergencies at sea was heard. They are also switched on for tests.",
				Technical:  "MMSI " + s.MMSI + ". Its first digits mark a search and rescue transmitter, a man-overboard device or an EPIRB.",
				CannotTell: "Whether anyone is in danger. This station is no rescue service, and does not watch for one.",
				Actions:    []string{scanAgain},
			}), strconv.Itoa(i))
		case s.Status == "aground" || s.Status == "not_under_command":
			f.add(f.from(i, Highlight{
				Kind: "ship_in_trouble", Weight: Look, Basis: SenderSaid, Subject: s.MMSI + " " + s.Status,
				Title:      name + " says it is " + strings.ReplaceAll(s.Status, "_", " "),
				Plain:      "The crew sets this by hand, and often forgets to change it.",
				Technical:  "Navigational status " + s.Status + ", from the position report of MMSI " + s.MMSI + ".",
				CannotTell: unchecked,
				Actions:    []string{scanAgain},
			}), strconv.Itoa(i))
		}
	}
	f.some(marks, Highlight{
		Kind: "chart_marks", Basis: Decoded,
		Title:      count(marks, "mark exists only on charts", "marks exist only on charts"),
		Plain:      "A station on land sends these positions for the maps of ships. Nothing floats there.",
		Technical:  "Aid to navigation with the virtual flag.",
		CannotTell: "Why the place is marked.",
	})
}

// warnings are the states of a sensor that people want to know about.
var warnings = map[string]string{"leak": "a leak", "smoke": "smoke", "carbon_monoxide": "carbon monoxide", "alarm": "an alarm"}

func (f *finder) devices(all []evidence.Device) {
	hidden, doubtful, unknown := map[string]int{}, 0, 0
	for i, d := range all {
		if d.Withheld != "" {
			hidden[d.Withheld]++
		}
		if d.Group == evidence.OtherDevice {
			unknown++
			continue // Whatever it seems to say is only a guess.
		}
		if d.Group == evidence.Sensor && !d.Checked {
			doubtful++
		}
		f.device(i, d)
	}
	withheld := 0
	var why []string
	for _, r := range []struct{ reason, words string }{
		{evidence.IsRemote, "a remote"}, {evidence.MayBeRemote, "may be a remote"}, {evidence.Unchecked, "no checksum, so it may be a remote"},
	} {
		if n := hidden[r.reason]; n > 0 {
			withheld += n
			why = append(why, fmt.Sprintf("%d: %s", n, r.words))
		}
	}
	f.some(withheld, Highlight{
		Kind: "codes_withheld", Basis: Recorded,
		Title:      count(withheld, "code was left out", "codes were left out"),
		Plain:      "The code of a remote can open a door, so the station does not keep it, and nobody can ask for it.",
		Technical:  "withheld, by reason. " + strings.Join(why, ". ") + ".",
		CannotTell: "Whose they are.",
	})
	f.some(doubtful, Highlight{
		Kind: "unchecked_senders", Basis: Decoded,
		Title:      count(doubtful, "sensor could not be checked", "sensors could not be checked"),
		Plain:      "Nothing in such messages shows whether they arrived whole, so the values can be wrong.",
		Technical:  "checked is false: the protocol has no checksum, or the decoder does not check it.",
		CannotTell: "Whether it is a sensor at all.",
	})
	f.some(unknown, Highlight{
		Kind: "not_recognized", Basis: Decoded,
		Title:      count(unknown, "sender was not recognized", "senders were not recognized"),
		Plain:      "Something was sent that the station could not place. Many cheap remotes end up here.",
		Technical:  "The group is other. The model is only a guess of the decoder.",
		CannotTell: "What it is.",
	})
}

func (f *finder) device(i int, d evidence.Device) {
	place := strconv.Itoa(i)
	who := d.RegisteredID
	if who == "" && d.ID != "" {
		who = d.Model + " " + d.ID + " " + d.Channel
	}
	if who == "" {
		// It cannot be told apart from others of its model, so nothing said about it holds elsewhere.
		who = f.ID + " " + place
	}
	name := cmp.Or(d.Name, strings.ReplaceAll(d.Kind, "_", " ")+" ("+d.Model+")")
	if d.RegisteredID != "" {
		f.add(f.from(i, Highlight{
			Kind: "own_remote", Weight: Notable, Basis: Decoded, Subject: who,
			Title:      "Your own: " + name,
			Plain:      "A remote that an owner registered was used, " + count(d.Messages, "time", "times") + ".",
			Technical:  "Registered as " + d.RegisteredID + ". It is recognized by what stays the same in its messages.",
			CannotTell: "Who pressed it.",
		}), place)
	}
	for _, s := range d.States {
		what, warned := warnings[s]
		h := Highlight{Weight: Notable, Basis: SenderSaid, Subject: who + " " + s, CannotTell: unchecked}
		switch {
		case warned && d.Group == evidence.Sensor:
			h.Kind, h.Title = "sensor_warning", "A sensor reports "+what+": "+name
			h.Plain = "It can be yours or a neighbor's, and it can be a test."
			h.CannotTell = "Whether it is true, and where the sensor is. This station does not replace an alarm."
			if d.Checked {
				h.Weight = Look
			}
			h.Actions = []string{scanAgain}
		case s == "battery_low":
			h.Kind, h.Title = s, "Low battery: "+name
			h.Plain = "It says that its battery is running out."
		case s == "tampered":
			h.Kind, h.Title = s, "Opened or moved: "+name
			h.Plain = "It says that someone opened or moved it."
		default:
			continue
		}
		h.Technical = fmt.Sprintf("State %s, model %s, checksum right: %t.", s, d.Model, d.Checked)
		if slices.Contains(d.States, "test") {
			h.Technical += " It also reports a test."
		}
		f.add(f.from(i, h), place+"-"+s)
	}
}

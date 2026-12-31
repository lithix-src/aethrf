package api

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/channels"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/mesh"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// report is the newest thing that a source said about a channel.
type report struct {
	source mesh.Source
	mesh.Kept
}

// reports has them for each channel, the newest first. None of it is evidence of the station.
type reports map[int64][]report

func (s *Server) reportedChannels() reports {
	out := reports{}
	for _, one := range s.source.Sources() {
		for _, k := range one.Findings { // Newest first.
			_, at, ok := channels.Of(k.Finding.FrequencyHz)
			if !ok || k.Finding.Kind != mesh.Signal || slices.ContainsFunc(out[at], func(r report) bool { return r.source.ID == one.ID }) {
				continue
			}
			out[at] = append(out[at], report{one, k})
		}
	}
	for _, all := range out {
		slices.SortStableFunc(all, func(a, b report) int { return b.FoundAt.Compare(a.FoundAt) })
	}
	return out
}

func (r reports) found(hz int64) bool {
	return slices.ContainsFunc(r[hz], func(one report) bool { return one.Finding.State == mesh.Found })
}

// with adds the channels that a source found to those that someone keeps, so that the list has both.
func (r reports) with(k channels.Kind, kept []channels.Kept) []channels.Kept {
	out := slices.Clone(kept)
	for hz := range r {
		if _, ok := k.At(hz); ok && r.found(hz) && !slices.ContainsFunc(kept, func(c channels.Kept) bool { return c.Hz == hz }) {
			out = append(out, channels.Kept{Hz: hz})
		}
	}
	return out
}

// on says who looked for a channel, the station first.
func (r reports) on(c channels.Channel, l Live) []object {
	own := object{"by": "station", "name": "This station", "state": mesh.Found, "basis": "measured"}
	switch c.State {
	case channels.Gone:
		own["state"] = mesh.Nothing
	case channels.NotChecked:
		own["state"] = mesh.NotLooked
		delete(own, "basis")
	case channels.Here, channels.Missed, channels.Old, channels.Unreadable:
		if i := slices.IndexFunc(l.Radios, func(one Radio) bool { return one.ID == c.ReceiverID }); i >= 0 {
			own["receiver_id"] = c.ReceiverID
			if len(l.Radios) > 1 {
				own["name"] = "This station, " + l.Radios[i].Name
			}
		}
	}
	if c.SeenAt != 0 {
		own["found_at"] = journal.Stamp(c.SeenAt)
	}
	out := []object{own}
	for _, one := range r[c.Hz] {
		out = append(out, object{
			"by": "source", "source_id": one.source.ID, "name": one.source.Name, "state": one.Finding.State, "basis": one.Finding.Basis,
			"found_at": journal.Stamp(one.FoundAt.UnixMilli()),
		})
	}
	return out
}

func classOf(k channels.Kind) profile.Class {
	if k.Type == bands.TVBroadcast {
		return profile.BroadcastTV
	}
	return profile.BroadcastAudio
}

func playersOf(k channels.Kind, l Live) []object {
	out := []object{}
	for _, one := range l.Radios {
		if slices.Contains(one.Classes, classOf(k)) {
			out = append(out, object{"receiver_id": one.ID, "name": one.Name})
		}
	}
	return out
}

// match is a channel of the list, and the program that was meant.
type match struct {
	channels.Channel
	program int
}

func matching(all map[bands.Type][]channels.Channel, is func(name string, p *string) bool) []match {
	out := []match{}
	for _, k := range channels.Kinds {
		for _, c := range all[k.Type] {
			program, found := 0, is(c.Name, nil) || is(c.SentName, nil)
			for _, p := range c.Programs {
				if is(p.Name, &p.Channel) {
					program, found = p.Number, true
					break
				}
			}
			if found {
				out = append(out, match{c, program})
			}
		}
	}
	return out
}

const examples = "Type a television channel from 2 to 36, a frequency such as 98.5 or 162.55, or the name of a station in the list."

// asked says what someone means, and what the station can do with it. all is the whole list, also what is not offered.
func (s *Server) asked(q string, l Live, all map[bands.Type][]channels.Channel, by reports) object {
	shows := func(number string) []match {
		return matching(all, func(_ string, p *string) bool { return p != nil && *p == number })
	}
	a := channels.Understand(q, func(number string) bool { return len(shows(number)) > 0 })
	no := func(detail string) object {
		return object{"q": q, "read_as": a.As, "possible": false, "detail": detail}
	}
	switch a.As {
	case channels.AsChannel:
		c, ok := bands.TelevisionChannel(a.Number)
		if !ok {
			return no(fmt.Sprintf("There is no television channel %d. They are 2 to %d.", a.Number, bands.LastTelevisionChannel))
		}
		return s.playing(q, a.As, match{Channel: channels.Channel{Hz: c.MiddleHz}}, "", l, all, by)
	case channels.AsNumber:
		found := shows(a.Shown)
		if len(found) == 0 {
			return no(a.Shown + " is a number that a television shows, and no channel that was watched here in the last 7 days sent it. Type the channel on the air instead, 2 to 36. It is often another number.")
		}
		return s.playing(q, a.As, found[0], "It shows "+a.Shown+" on a television.", l, all, by)
	case channels.AsName:
		found := matching(all, func(name string, _ *string) bool { return strings.Contains(strings.ToLower(name), a.Name) })
		if len(found) == 1 {
			return s.playing(q, a.As, found[0], "", l, all, by)
		}
		a.As = channels.Unclear
		if len(found) > 1 {
			names := []string{}
			for _, one := range found[:min(len(found), 5)] {
				names = append(names, s.titleOf(one.Hz))
			}
			return no("Several have that in their name: " + strings.Join(names, ", ") + ". Type the channel or the frequency.")
		}
		return no("No station in the list is called that. " + examples)
	case channels.AsFrequency:
		if _, at, ok := channels.Of(a.Hz); ok {
			said := ""
			if t := bands.At(at).Type; t != bands.TVBroadcast && away(a.Hz, at) > 0 {
				said = "The nearest station can be at " + mhz(at) + " MHz."
			}
			return s.playing(q, a.As, match{Channel: channels.Channel{Hz: at}}, said, l, all, by)
		}
		return s.silent(q, a.Hz)
	case channels.Unclear:
	}
	return no("That is no channel and no frequency. " + examples)
}

// playing is about a public broadcast.
func (s *Server) playing(q string, as channels.Reading, m match, said string, l Live, all map[bands.Type][]channels.Channel, by reports) object {
	k, hz, _ := channels.Of(m.Hz)
	action, words := "listen", "The station can play it if something is on the air there."
	if k.Type == bands.TVBroadcast {
		action, words = "watch", "The station can show it if something is on the air there that is not encrypted."
	}
	out := object{"q": q, "read_as": as, "action": action, "type": k.Type, "title": s.titleOf(hz), "frequency_hz": hz, "possible": len(playersOf(k, l)) > 0}
	if out["possible"] == false {
		words = "No radio of this station can play " + map[bool]string{true: "television now. It takes a HackRF.", false: "sound now."}[k.Type == bands.TVBroadcast]
	}
	out["detail"] = strings.TrimSpace(said + " " + words)
	if m.program > 0 {
		out["program"] = m.program
	}
	if i := slices.IndexFunc(s.recipes(), func(p profile.Profile) bool { return p.Class == classOf(k) }); i >= 0 {
		out["profile_id"] = s.recipes()[i].ID
	}
	if i := slices.IndexFunc(all[k.Type], func(c channels.Channel) bool { return c.Hz == hz }); i >= 0 {
		c := channelJSON(k, all[k.Type][i])
		c["detected_by"] = by.on(all[k.Type][i], l)
		out["channel"] = c
	}
	return out
}

// silent is about what can never be played, and says why.
func (s *Server) silent(q string, hz int64) object {
	out := object{"q": q, "read_as": channels.AsFrequency, "possible": false, "title": mhz(hz) + " MHz", "frequency_hz": hz}
	if hz < profile.MinHz || hz >= profile.MaxHz {
		out["detail"] = "The station works from " + mhz(profile.MinHz) + " to " + mhz(profile.MaxHz) + " MHz."
		return out
	}
	b := bands.At(hz)
	kind := bands.Kinds[slices.IndexFunc(bands.Kinds, func(k bands.Kind) bool { return k.Type == b.Type })]
	words := []string{kind.Sound}
	if b.Type != bands.Unknown {
		words = []string{"This is normally " + strconv.Quote(b.Title) + ".", kind.Sound}
	}
	if reads, _ := s.readingAt(hz); reads["possible"] == true {
		words = append(words, "It can read the messages there.")
	} else {
		words = append(words, "It can measure how strong it is.")
	}
	out["type"], out["detail"] = b.Type, strings.Join(words, " ")
	return out
}

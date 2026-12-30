package api

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/signals"
)

// How sure the station is about a signal's type.
const (
	basisBandPlan = "band_plan" // Likely, from the frequency alone.
	basisReceived = "received"  // Recognized while listening.
	basisDecoded  = "decoded"   // Whole messages were read there.
	basisReceiver = "receiver"  // The receiver probably made it itself.
)

// sameStation is how far a peak in the spectrum can be from the station it belongs to.
const sameStation = 100_000

// mostListenTo bounds the suggestions in one record.
const mostListenTo = 20

func mhz(hz int64) string { return strconv.FormatFloat(float64(hz)/1e6, 'f', -1, 64) }

func recordingsJSON(o journal.Observation) []object {
	out := []object{}
	for _, r := range o.Recordings {
		out = append(out, object{
			"id": r.ID, "frequency_hz": r.FrequencyHz, "started_at": journal.Stamp(r.StartedAt), "sample_rate_hz": r.RateHz, "bytes": r.Bytes,
			"seconds": float64(r.Bytes) / 2 / float64(r.RateHz), "state": mediaState(r.Expired, r.Deleted),
			"station_heard": r.Reception.Heard, "snr_db": r.Reception.SNRDB, "stereo_pilot": r.Reception.StereoPilot,
		})
	}
	return out
}

// read reports whether messages of anyone are in the record.
func read(o journal.Observation) bool { return o.Decoded != nil && o.Decoded.Count > 0 }

func signalsJSON(o journal.Observation) []object {
	out := []object{}
	var messages bands.Reading
	if read(o) {
		messages, _ = bands.ReadingOf(o.Decoded.Kind)
	}
	for _, f := range o.Signals {
		t, basis := bands.At(f.Hz).Type, basisBandPlan
		_, playable := bands.Channel(f.Hz)
		for _, r := range o.Recordings {
			// Only an FM station sends the pilot tone, so then it is more than a guess.
			if d := f.Hz - r.FrequencyHz; r.Reception.StereoPilot && d > -sameStation && d < sameStation {
				basis = basisReceived
			}
		}
		if c, ok := bands.TelevisionAt(f.Hz); ok && o.Television != nil && o.Television.Received && c.MiddleHz == o.Television.FrequencyHz {
			basis = basisReceived
		}
		if at, ok := bands.PicturesAt(f.Hz); ok && slices.ContainsFunc(o.Pictures, func(p journal.Picture) bool { return p.FrequencyHz == at }) {
			basis = basisReceived
		}
		if messages.Near(f.Hz) {
			basis = basisDecoded
		}
		if f.Own {
			t, basis = bands.Unknown, basisReceiver
		}
		out = append(out, object{
			"frequency_hz": f.Hz, "level_db": f.LevelDB, "above_noise_db": f.AboveDB,
			"type": t, "title": t.Title(), "basis": basis, "playable": playable,
		})
	}
	return out
}

// holds lists what can still be opened.
func holds(o journal.Observation) []string {
	out := []string{}
	if o.SpectrumState == "available" {
		out = append(out, "spectrum")
	}
	if slices.ContainsFunc(o.Recordings, func(r journal.Recording) bool { return !r.Expired }) {
		out = append(out, "audio")
	}
	if slices.ContainsFunc(o.Videos, func(v journal.Video) bool { return !v.Expired }) {
		out = append(out, "video")
	}
	if len(o.Pictures) > 0 {
		out = append(out, "pictures")
	}
	if o.StationText.Any() {
		out = append(out, "station_text")
	}
	if len(o.Alerts) > 0 {
		out = append(out, "alerts")
	}
	if read(o) {
		out = append(out, o.Decoded.Kind)
	}
	return out
}

// playback says whether there is sound or video, and if not, why.
func playback(o journal.Observation, p profile.Profile) object {
	if p.TV != nil {
		return playbackTV(o)
	}
	kept := slices.DeleteFunc(slices.Clone(o.Recordings), func(r journal.Recording) bool { return r.Expired })
	out := object{"available": len(kept) > 0}
	switch {
	case len(kept) > 0:
		out["detail"] = "This record has sound that can be played."
	case slices.ContainsFunc(o.Recordings, func(r journal.Recording) bool { return r.Deleted }):
		out["reason"], out["detail"] = "audio_deleted", "An owner deleted the sound. The rest of the record is kept."
	case len(o.Recordings) > 0:
		out["reason"], out["detail"] = "audio_expired", "The sound was removed by retention. The rest of the record is kept."
	case p.Audio != nil:
		out["reason"], out["detail"] = "nothing_recorded", "Someone listened live, and recorded nothing."
	case p.SSTV != nil:
		out["reason"], out["detail"] = "data_only", "This record was made to look for pictures. There is no sound in it, and what is spoken on this frequency stays closed."
	case p.Reading() != nil:
		out["reason"], out["detail"] = "data_only", "This record was made to read messages. They are data, with no sound in them."
	default:
		out["reason"] = "power_only"
		out["detail"] = "This record holds how strong each frequency was, and no sound. A sweep looks at each frequency for a fraction of a second."
	}
	if to := listenTo(o); len(to) > 0 && len(kept) == 0 {
		out["listen_to"] = to
	}
	if to := toWatch(o); len(to) > 0 {
		out["watch"] = to
	}
	return out
}

// listenTo returns the public broadcasts seen in a record, strongest first.
func listenTo(o journal.Observation) []int64 {
	found := slices.Clone(o.Signals)
	slices.SortStableFunc(found, func(a, b signals.Signal) int { return cmp.Compare(b.LevelDB, a.LevelDB) })
	var out []int64
	for _, r := range o.Recordings {
		out = append(out, r.FrequencyHz)
	}
	for _, f := range found {
		if hz, ok := bands.Channel(f.Hz); ok && !slices.Contains(out, hz) && len(out) < mostListenTo {
			out = append(out, hz)
		}
	}
	return out
}

// describe says in a few plain sentences what a record is.
func describe(o journal.Observation, p profile.Profile) string {
	var out []string
	say := func(format string, args ...any) { out = append(out, fmt.Sprintf(format, args...)) }
	if o.Mode == evidence.ModeSimulation {
		say("Made up by the simulated receiver.")
	}
	took := time.Duration(o.EndedAt-o.StartedAt) * time.Millisecond
	switch {
	case p.Audio != nil:
		describeSound(o, p, took, say)
		return strings.Join(out, " ")
	case p.TV != nil:
		describeTelevision(o, p, took, say)
		return strings.Join(out, " ")
	case p.SSTV != nil:
		describePictures(o, p, took, say)
		return strings.Join(out, " ")
	case o.Decoded != nil:
		describeMessages(o, p, took, say)
		return strings.Join(out, " ")
	case p.Sweep == nil:
		say("An observation of the class %s.", p.Class)
		return strings.Join(out, " ")
	case o.Capture == evidence.Live:
		say("A live look at %s, %s to %s MHz, that lasted %s. It holds the average strength of each frequency, and no sound.",
			bands.Mostly(p.Sweep.StartHz, p.Sweep.StopHz), mhz(p.Sweep.StartHz), mhz(p.Sweep.StopHz), length(took))
	default:
		say("A scan of %s, %s to %s MHz. It holds how strong each frequency was, and no sound.",
			bands.Mostly(p.Sweep.StartHz, p.Sweep.StopHz), mhz(p.Sweep.StartHz), mhz(p.Sweep.StopHz))
	}
	switch {
	case !o.Examined:
		say("It was not examined for signals before its spectrum expired.")
	case len(o.Signals) == 0:
		say("Nothing stands out from the noise. Short or weak signals can still have been there.")
	default:
		say("%s.", stoodOut(o))
	}
	return strings.Join(out, " ")
}

func describeMessages(o journal.Observation, p profile.Profile, took time.Duration, say func(string, ...any)) {
	how, d := "%s on %s MHz, read for %s.", o.Decoded
	if o.Capture == evidence.Live {
		how = "%s on %s MHz, read live for %s."
	}
	about, _ := bands.ReadingOf(d.Kind)
	if d.Kind == bands.ReadDevices {
		about.Hz = []int64{p.Reading().FrequencyHz}
	}
	var where []string
	for _, hz := range about.Hz {
		where = append(where, mhz(hz))
	}
	say(how, about.Title, strings.Join(where, " and "), length(took))
	switch {
	case d.Kind == bands.ReadDevices && d.Count > 0:
		say("%s, in %d messages.", grouped(d.Groups), d.Messages)
		if d.Groups[evidence.Remote]+d.Groups[evidence.OtherDevice] > 0 {
			say("Codes of remotes are not kept.")
		}
	case d.Count > 0:
		say("%d %s in %d messages.", d.Count, about.Many, d.Messages)
	case d.Messages > 0:
		say("%s more than once, so none is listed. %d messages came in.", about.None, d.Messages)
	default:
		say("%s. That does not mean that none was near.", about.None)
	}
	if d.Count > 0 && d.HeardOnce > 0 {
		say("Not listed, because they were heard only once: %d.", d.HeardOnce)
	}
	if o.Dropouts != nil && *o.Dropouts > 0 {
		say("Samples were lost %d times, so some messages were missed.", *o.Dropouts)
	}
}

// grouped says how many sensors and remotes there are.
func grouped(n map[string]int) string {
	var out []string
	for _, g := range []struct{ group, one, many string }{
		{evidence.Sensor, "sensor", "sensors"}, {evidence.Remote, "remote", "remotes"}, {evidence.OtherDevice, "not recognized", "not recognized"},
	} {
		if n[g.group] == 1 {
			out = append(out, "1 "+g.one)
		} else if n[g.group] > 1 {
			out = append(out, fmt.Sprintf("%d %s", n[g.group], g.many))
		}
	}
	return strings.Join(out, ", ")
}

func describeSound(o journal.Observation, p profile.Profile, took time.Duration, say func(string, ...any)) {
	station := mhz(p.Audio.FrequencyHz) + " MHz (" + bands.At(p.Audio.FrequencyHz).Title + ")"
	calls := func() {
		if t := o.StationText; t != nil && t.Name != "" {
			say("The station calls itself “%s”.", t.Name)
		}
		if o.Alerts != nil {
			say("%s", warned(o.Alerts))
		}
	}
	if len(o.Recordings) == 0 {
		say("Someone listened live to %s for %s. No sound was recorded.", station, length(took))
		calls()
		return
	}
	total, heard := 0.0, false
	for _, r := range o.Recordings {
		total += float64(r.Bytes) / 2 / float64(r.RateHz)
		heard = heard || r.Reception.Heard
	}
	parts := ""
	if n := len(o.Recordings); n > 1 {
		parts = fmt.Sprintf(" in %d parts", n)
	}
	say("A recording of %s, %s long%s.", station, length(time.Duration(total*float64(time.Second))), parts)
	if heard {
		say("A station was heard.")
	} else {
		say("No station was heard, so it is probably only static.")
	}
	calls()
	if o.Dropouts != nil && *o.Dropouts > 0 {
		say("Samples were lost %d times, so parts of the sound are missing.", *o.Dropouts)
	}
}

func length(d time.Duration) string {
	s := int(d.Round(time.Second) / time.Second)
	if s < 120 {
		return fmt.Sprintf("%d s", s)
	}
	return fmt.Sprintf("%d min %d s", s/60, s%60)
}

// stoodOut counts the signals by what they probably are, most common first.
func stoodOut(o journal.Observation) string {
	count := map[bands.Type]int{}
	for _, f := range o.Signals {
		count[bands.At(f.Hz).Type]++
	}
	types := make([]bands.Type, 0, len(count))
	for t := range count {
		types = append(types, t)
	}
	slices.SortFunc(types, func(a, b bands.Type) int { return cmp.Or(count[b]-count[a], cmp.Compare(a, b)) })
	var parts []string
	for _, t := range types {
		if t == bands.Unknown {
			parts = append(parts, fmt.Sprintf("%d unknown", count[t]))
			continue
		}
		parts = append(parts, fmt.Sprintf("%d probably %s", count[t], t.Title()))
	}
	verb := "signals stand"
	if len(o.Signals) == 1 {
		verb = "signal stands"
	}
	return fmt.Sprintf("%d %s out: %s", len(o.Signals), verb, strings.Join(parts, ", "))
}

// recipeOf reads the profile that an observation was made with.
func recipeOf(o journal.Observation) (p profile.Profile) {
	if json.Unmarshal(o.Profile, &p) != nil {
		return profile.Profile{}
	}
	return p
}

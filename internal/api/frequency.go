package api

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/processing"
	"github.com/lithix-src/aetherrf/internal/profile"
)

const (
	recordsFor  = 7 * 24 * time.Hour
	mostRecords = 5
	mostEntries = 5
)

func away(a, b int64) int64 { return max(a-b, b-a) }

// explain says what is known about one frequency, from the tables and the records alone.
func (s *Server) explain(r *http.Request) (any, error) {
	p := query(r)
	hz := frequencyIn(r, p)
	if p.err != nil {
		return nil, p.err
	}
	out := object{"frequency_hz": hz, "region": bands.Region, "processing": []string{}, "entries": []object{}, "records": []object{}}
	if hz < profile.MinHz || hz >= profile.MaxHz {
		no := fmt.Sprintf("The station works from %s to %s MHz.", mhz(profile.MinHz), mhz(profile.MaxHz))
		out["case"] = "out_of_range"
		out["summary"] = mhz(hz) + " MHz is outside of what the station can receive. " + no
		out["abilities"] = []object{ability("measure", no), ability("read_messages", no), ability("listen", no)}
		return out, nil
	}
	b := bands.At(hz)
	kind := bands.Kinds[slices.IndexFunc(bands.Kinds, func(k bands.Kind) bool { return k.Type == b.Type })]
	reads, readsClass := s.readingAt(hz)
	plays := s.listeningAt(hz, kind)
	shows, television := s.watchingAt(hz)
	pictures, sent := s.picturesAt(hz)
	applies := []string{string(profile.SpectrumSweep), processing.Changes}
	what := "At " + mhz(hz) + " MHz is normally: " + b.Title + "."
	switch {
	case reads["possible"] == true:
		out["case"], out["summary"] = "messages", what+" The station can read messages here."
		applies = append(applies, readsClass)
	case plays["possible"] == true:
		out["case"], out["summary"] = "sound", what+" The station can play it."
		applies = append(applies, string(profile.BroadcastAudio))
	case shows["possible"] == true:
		out["case"], out["summary"] = "video", what+" The station can show it."
		applies = append(applies, string(profile.BroadcastTV))
	case pictures["possible"] == true:
		out["case"], out["summary"] = "pictures", what+" On some days the space station sends pictures here, which the station can receive."
		applies = append(applies, string(profile.ISSPictures))
	case b.Type == bands.Unknown:
		out["case"], out["summary"] = "unknown", "The band table has no entry for "+mhz(hz)+" MHz, so the station does not know what is normally here. It can measure how strong it is."
	default:
		out["case"], out["summary"] = "levels", what+" The station can measure how strong it is, and neither read nor play it."
	}
	if b.Type != bands.Unknown {
		out["band"] = b
	}
	out["guide"], out["processing"] = kind.Guide, applies
	abilities := []object{s.measuringAt(hz), reads, plays}
	if television {
		abilities = append(abilities, shows)
	}
	if sent {
		abilities = append(abilities, pictures)
	}
	out["abilities"] = abilities
	out["entries"] = entriesAt(hz)
	records, err := s.recordsAt(r.Context(), hz, b)
	out["records"] = records
	return out, err
}

func ability(what, detail string) object {
	return object{"what": what, "possible": false, "detail": detail}
}

// able marks something as possible, and says if this station lacks the program for it.
func (s *Server) able(what, detail string, hz int64, class profile.Class) object {
	if !slices.Contains(s.source.Live().Classes(), class) {
		detail += " This station does not have the program for it now."
	}
	return object{"what": what, "possible": true, "detail": detail, "frequency_hz": hz}
}

func (s *Server) recipes() []profile.Profile {
	return slices.Concat(s.cfg.Profiles, s.source.Live().Recipes, finder.Recipes())
}

// wide is a range in which one frequency gets little attention.
const wide = 100_000_000

// measuringAt names the recipe with the narrowest range that covers a frequency, or the one
// that looks anywhere if none comes close.
func (s *Server) measuringAt(hz int64) object {
	var best *profile.Profile
	for _, p := range s.recipes() {
		if w := p.Sweep; w != nil && w.StartHz <= hz && w.StopHz > hz && (best == nil || w.StopHz-w.StartHz < best.Sweep.StopHz-best.Sweep.StartHz) {
			best = &p
		}
	}
	if best == nil || best.Sweep.StopHz-best.Sweep.StartHz > wide {
		around := profile.Around(hz)
		out := s.able("measure", fmt.Sprintf("No recipe is made for this frequency. A scan with %s and this range measures how strong it is, in relative dB.", profile.LookCloser), hz, profile.SpectrumSweep)
		out["profile_id"], out["range"] = profile.LookCloser, around
		return out
	}
	out := s.able("measure", fmt.Sprintf("A scan with the recipe %s measures how strong it is, in relative dB.", best.ID), hz, profile.SpectrumSweep)
	out["profile_id"] = best.ID
	return out
}

// readingAt says whether messages can be read, and with which class.
func (s *Server) readingAt(hz int64) (out object, class string) {
	for _, about := range bands.Readings {
		if !about.Near(hz) {
			continue
		}
		at := slices.MinFunc(about.Hz, func(a, b int64) int { return int(away(a, hz) - away(b, hz)) })
		for _, e := range finder.Entries {
			p, ok := e.Decoder()
			if !ok || p.Reads() != about.Kind || about.Kind == bands.ReadDevices && p.Reading().FrequencyHz != at {
				continue
			}
			out = s.able("read_messages", e.Output(true), at, p.Class)
			out["profile_id"] = p.ID
			return out, string(p.Class)
		}
	}
	return ability("read_messages", "The station has no decoder for this frequency. It reads aircraft, ships, and sensors and remotes, each on their own frequencies."), ""
}

// listeningAt says whether a frequency can be played. Only bands decides that.
func (s *Server) listeningAt(hz int64, kind bands.Kind) object {
	channel, ok := bands.Channel(hz)
	if !ok {
		return ability("listen", kind.Sound)
	}
	out := s.able("listen", kind.Sound+" Tune to "+mhz(channel)+" MHz.", channel, profile.BroadcastAudio)
	for _, p := range s.recipes() {
		if p.Audio != nil {
			out["profile_id"] = p.ID
			break
		}
	}
	return out
}

// watchingAt says whether a frequency can be watched. ok is false where nothing is television.
func (s *Server) watchingAt(hz int64) (o object, ok bool) {
	c, ok := bands.TelevisionAt(hz)
	if !ok || bands.At(hz).Type != bands.TVBroadcast { // The end of channel 6 is FM radio, too.
		return ability("watch", "Only television channels can be watched."), false
	}
	detail := fmt.Sprintf("Television channel %d. Tune to %s MHz. A station that sends in ATSC 3.0 or encrypted cannot be shown.", c.Number, mhz(c.MiddleHz))
	if !slices.Contains(s.source.Live().Classes(), profile.BroadcastTV) {
		// A radio that is too slow for a whole channel cannot get faster, so this is not possible here.
		return ability("watch", detail+" No radio of this station can do that now: it takes a HackRF, aetherrf-rx and FFmpeg."), true
	}
	o = s.able("watch", detail, c.MiddleHz, profile.BroadcastTV)
	for _, p := range s.recipes() {
		if p.TV != nil {
			o["profile_id"] = p.ID
			break
		}
	}
	return o, true
}

func entriesAt(hz int64) []object {
	found := slices.DeleteFunc(slices.Clone(finder.Entries), func(e finder.Entry) bool { return hz < e.FromHz || hz >= e.ToHz })
	slices.SortStableFunc(found, func(a, b finder.Entry) int { return int((a.ToHz - a.FromHz) - (b.ToHz - b.FromHz)) })
	out := []object{}
	for _, e := range found[:min(len(found), mostEntries)] {
		out = append(out, object{"id": e.ID, "title": e.Title, "from_hz": e.FromHz, "to_hz": e.ToHz, "profile_id": e.Recipe().ID})
	}
	return out
}

func (s *Server) recordsAt(ctx context.Context, hz int64, b bands.Band) ([]object, error) {
	found, err := s.journal.Covering(ctx, hz, s.source.Live().NowMS-recordsFor.Milliseconds(), mostRecords)
	out := []object{}
	for _, o := range found {
		recipe := recipeOf(o)
		one := object{
			"observation_id": o.ID, "profile_id": recipe.ID, "started_at": journal.Stamp(o.StartedAt),
			"description": describe(o, recipe),
		}
		if o.Examined {
			here, above := false, 0.0
			for _, f := range o.Signals {
				if !f.Own && away(f.Hz, hz) <= b.ApartHz/2 {
					here, above = true, max(above, f.AboveDB)
				}
			}
			if one["signal_here"] = here; here {
				one["above_noise_db"] = above
			}
		}
		out = append(out, one)
	}
	return out, err
}

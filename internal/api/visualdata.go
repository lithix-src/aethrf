package api

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// positions is for the map: those in the record, or everyone's last one.
func (q *seeing) positions(out object) (string, error) {
	if q.kind != "" {
		out["kind"] = q.kind
	}
	if q.o != nil {
		q.showing(*q.o, out)
		items, err := q.journal.DecodedItems(q.ctx, q.o.ID, q.kind)
		if err != nil {
			return "", err
		}
		for _, raw := range items {
			var at struct {
				Latitude *float64 `json:"latitude"`
			}
			if json.Unmarshal(raw, &at) == nil && at.Latitude != nil {
				return "", nil
			}
		}
		if len(items) == 0 {
			return "Nobody was heard in this record. That does not mean that nobody was near.", nil
		}
		return "Nobody in this record said where they were. A position needs a few more messages than a name does.", nil
	}
	out["hours"] = q.hours
	kinds := []string{bands.ReadAircraft, bands.ReadShips}
	if q.kind != "" {
		kinds = []string{q.kind}
	}
	found, looked, err := q.journal.Positions(q.ctx, kinds, q.since(), q.now+1)
	if err != nil {
		return "", err
	}
	records, senders, last := 0, 0, int64(0)
	for _, l := range looked {
		records, senders, last = records+l.Records, senders+l.Senders, max(last, l.LastEnded)
	}
	switch {
	case len(found) > 0:
		out["newest_at"] = journal.Stamp(last)
		return "", nil
	case records == 0:
		return q.looked(kinds...), nil
	case senders == 0:
		return "The station looked " + lastHours(q.hours) + " and heard nobody. That does not mean that nobody was near.", nil
	}
	return "Some were heard " + lastHours(q.hours) + ", and none said where it was.", nil
}

// messages is for who was heard: in the record, or in the newest one that has something.
func (q *seeing) messages(hz int64, out object) (string, error) {
	if q.o != nil {
		out["kind"] = q.kind
		q.showing(*q.o, out)
		if !read(*q.o) {
			return "Nobody was heard in this record. That does not mean that nobody was near.", nil
		}
		return "", nil
	}
	kinds := []string{bands.ReadAircraft, bands.ReadShips, bands.ReadDevices}
	if q.kind != "" {
		kinds, out["kind"] = []string{q.kind}, q.kind
	}
	since := []journal.Since{{MS: q.now - recordsFor.Milliseconds()}}
	var best, empty journal.Reading
	for _, kind := range kinds {
		about, _ := bands.ReadingOf(kind)
		at := []int64{0} // Only sensors and remotes are read on several frequencies.
		if kind == bands.ReadDevices {
			if at = about.Hz; hz > 0 {
				at = []int64{slices.MinFunc(at, func(a, b int64) int { return cmp.Compare(away(a, hz), away(b, hz)) })}
			}
		}
		for _, one := range at {
			newest, full, err := q.journal.Readings(q.ctx, kind, one, since)
			if err != nil {
				return "", err
			}
			if full.At > best.At {
				best = full
			}
			if newest.At > empty.At {
				empty = newest
			}
		}
	}
	if best.ObservationID != "" {
		o, err := q.journal.Observation(q.ctx, best.ObservationID)
		if err != nil {
			return "", err
		}
		out["kind"] = o.Decoded.Kind
		q.showing(o, out)
		return "", nil
	}
	if empty.ObservationID != "" {
		return "The station listened for messages in the last 7 days and heard nobody. That does not mean that nobody was near.", nil
	}
	where := "for messages in the last 7 days"
	if of, ok := bands.ReadingOf(q.kind); ok {
		where = "for messages of " + of.Many + " in the last 7 days"
	}
	return nobodyLooked(where), nil
}

func kept(o journal.Observation, channel int64) bool {
	return slices.ContainsFunc(o.Recordings, func(r journal.Recording) bool { return !r.Expired && (channel == 0 || r.FrequencyHz == channel) })
}

func (q *seeing) sound(hz int64, out object) (string, error) {
	channel, _ := bands.Channel(hz)
	if q.o != nil {
		q.showing(*q.o, out)
		if kept(*q.o, 0) {
			return "", nil
		}
		if len(q.o.Recordings) > 0 {
			return "The sound of this record was removed by retention.", nil
		}
		return "This record has no sound.", nil
	}
	if channel == 0 {
		return "Nothing was recorded yet.", nil
	}
	o, there, err := q.newest(journal.ObservationFilter{Audio: true}, func(o journal.Observation) bool { return kept(o, channel) })
	if err != nil || !there {
		return "There is no recording of " + mhz(channel) + " MHz. Only a person or a request can start one.", err
	}
	q.showing(o, out)
	return "", nil
}

// newest finds the newest record that passes, and whether there is one.
func (q *seeing) newest(f journal.ObservationFilter, passes func(journal.Observation) bool) (journal.Observation, bool, error) {
	page := journal.Page{Limit: 200}
	for {
		found, more, err := q.journal.Observations(q.ctx, f, page)
		if err != nil {
			return journal.Observation{}, false, err
		}
		if i := slices.IndexFunc(found, passes); i >= 0 {
			return found[i], true, nil
		}
		if !more {
			return journal.Observation{}, false, nil
		}
		page.Before = &found[len(found)-1].Position
	}
}

// recorded finds the newest video of the television channel at a frequency.
func (q *seeing) recorded(hz int64) (journal.Observation, bool, error) {
	c, _ := bands.TelevisionAt(hz)
	return q.newest(journal.ObservationFilter{Video: true}, func(o journal.Observation) bool { return hasVideo(o, c.MiddleHz) })
}

// hasVideo reports whether a record can still show a channel. 0 is any.
func hasVideo(o journal.Observation, middleHz int64) bool {
	return slices.ContainsFunc(o.Videos, func(v journal.Video) bool { return !v.Expired && (middleHz == 0 || v.FrequencyHz == middleHz) })
}

func (q *seeing) video(hz int64, out object) (string, error) {
	c, ok := bands.TelevisionAt(hz)
	if q.o != nil {
		q.showing(*q.o, out)
		if hasVideo(*q.o, 0) {
			return "", nil
		}
		if recipe := recipeOf(*q.o); recipe.TV != nil {
			return playbackTV(*q.o)["detail"].(string), nil
		}
		return "This record has no video.", nil
	}
	if !ok {
		return "Nothing was recorded yet.", nil
	}
	o, there, err := q.recorded(hz)
	if err != nil || !there {
		return fmt.Sprintf("There is no recording of television channel %d. Only a person or a request can start one.", c.Number), err
	}
	q.showing(o, out)
	return "", nil
}

// levels is for a spectrum and a waterfall: the record, or the newest one with the frequency.
func (q *seeing) levels(hz int64, out object) (string, error) {
	if q.o != nil {
		q.showing(*q.o, out)
		switch q.o.SpectrumState {
		case "available":
			return "", nil
		case "expired":
			return "Retention removed the levels of this record. The rest of it is kept.", nil
		}
		return "This record holds no levels.", nil
	}
	if hz == 0 {
		return "Nothing was recorded yet.", nil
	}
	found, err := q.journal.Covering(q.ctx, hz, q.now-recordsFor.Milliseconds(), 100)
	if err != nil {
		return "", err
	}
	best := -1
	for i, o := range found {
		if o.SpectrumState != "available" {
			continue
		}
		if from, to := covers(o, recipeOf(o)); to-from <= wide {
			best = i
			break
		} else if best < 0 {
			best = i // One of everything shows little of one signal, so it is the last choice.
		}
	}
	if best < 0 {
		return nobodyLooked("at " + mhz(hz) + " MHz in the last 7 days"), nil
	}
	q.showing(found[best], out)
	return "", nil
}

// overTime is for the level of one frequency, and for when it was on. With a record it ends
// there.
func (q *seeing) overTime(hz int64, out object) (string, error) {
	out["hours"] = q.hours
	if hz == 0 {
		return "Nothing was recorded yet.", nil
	}
	to, recipe := q.now+1, ""
	if q.o != nil {
		if q.o.SpectrumState == "available" && q.o.Capture == "scan" {
			recipe = recipeOf(*q.o).ID
		}
		to = q.o.EndedAt + 1
	}
	found, err := q.journal.LevelsOf(q.ctx, hz, to-(time.Duration(q.hours)*time.Hour).Milliseconds(), to, recipe)
	if err != nil {
		return "", err
	}
	if len(found.Levels) == 0 {
		return nobodyLooked("at " + mhz(hz) + " MHz " + lastHours(q.hours)), nil
	}
	last := found.Levels[len(found.Levels)-1]
	out["observation_id"], out["profile_id"], out["newest_at"] = last.ObservationID, found.ProfileID, journal.Stamp(last.To)
	return "", nil
}

// covers returns the frequencies that a record is about.
func covers(o journal.Observation, p profile.Profile) (from, to int64) {
	switch {
	case p.Sweep != nil:
		return p.Sweep.StartHz, p.Sweep.StopHz
	case p.Audio != nil:
		return p.Audio.FrequencyHz - sameStation, p.Audio.FrequencyHz + sameStation
	case p.SSTV != nil:
		return p.SSTV.FrequencyHz - bands.PicturesWidthHz, p.SSTV.FrequencyHz + bands.PicturesWidthHz
	case p.TV != nil:
		return p.TV.FrequencyHz - bands.WidthTelevisionHz/2, p.TV.FrequencyHz + bands.WidthTelevisionHz/2
	case o.Decoded != nil && p.Reading() != nil:
		about, _ := bands.ReadingOf(o.Decoded.Kind)
		low, high := slices.Min(about.Hz), slices.Max(about.Hz)
		if hz := p.Reading().FrequencyHz; hz > 0 {
			low, high = hz, hz
		}
		return low - about.Width, high + about.Width
	}
	return 0, 0
}

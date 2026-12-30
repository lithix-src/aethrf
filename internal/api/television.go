package api

import (
	"cmp"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/signals"
)

// video sends recorded television as an MP4 file. A player may ask for any part of it.
func (s *Server) video(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	id := r.PathValue("video_id")
	// Opened again below, because the reader belongs to one request.
	if _, _, err := s.journal.Video(r.Context(), id); err != nil {
		return nil, err
	}
	return raw(func(w http.ResponseWriter, r *http.Request) {
		v, file, err := s.journal.Video(r.Context(), id)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		// Recordings never change, but whoever may watch them can.
		w.Header().Set("Cache-Control", "private, no-cache")
		w.Header().Set("Content-Type", "video/mp4")
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(10 * time.Minute))
		http.ServeContent(w, r, "", time.UnixMilli(v.StartedAt), file)
	}), nil
}

func videosJSON(o journal.Observation) []object {
	out := []object{}
	for _, v := range o.Videos {
		one := object{
			"id": v.ID, "frequency_hz": v.FrequencyHz, "started_at": journal.Stamp(v.StartedAt), "seconds": float64(v.DurationMS) / 1000,
			"width": v.Width, "height": v.Height, "media_type": v.MediaType, "bytes": v.Bytes, "state": mediaState(v.Expired, v.Deleted),
		}
		set(one, "program", v.Program)
		out = append(out, one)
	}
	return out
}

// playbackTV says whether there is video, and if not, why.
func playbackTV(o journal.Observation) object {
	switch t := o.Television; {
	case slices.ContainsFunc(o.Videos, func(v journal.Video) bool { return !v.Expired }):
		return object{"available": true, "detail": "This record has television that can be watched."}
	case slices.ContainsFunc(o.Videos, func(v journal.Video) bool { return v.Deleted }):
		return object{"available": false, "reason": "video_deleted", "detail": "An owner deleted the video. The rest of the record is kept."}
	case len(o.Videos) > 0:
		return object{"available": false, "reason": "video_expired", "detail": "The video was removed by retention. The rest of the record is kept."}
	case t != nil && t.Received && onlyEncrypted(t):
		return object{"available": false, "reason": "nothing_recorded", "detail": "What was asked for is encrypted, and stays closed."}
	case t != nil && t.Missing == evidence.NotReadable:
		return object{"available": false, "reason": "nothing_recorded", "detail": "A station is there, but it was too weak, or had too many echoes, to be read."}
	case t != nil && t.NothingKept && t.TooSlow:
		return object{"available": false, "reason": "nothing_recorded", "detail": "Someone recorded, but the computer could not keep up with the radio, so no picture came."}
	case t != nil && t.NothingKept && t.Received:
		return object{"available": false, "reason": "nothing_recorded", "detail": "Someone recorded, but no picture came in that time."}
	case t != nil && !t.Received:
		return object{"available": false, "reason": "nothing_recorded", "detail": "The channel could not be read, so there was nothing to record."}
	}
	return object{"available": false, "reason": "nothing_recorded", "detail": "Someone watched live, and recorded nothing."}
}

// onlyEncrypted reports that nothing was shown although something encrypted is there.
func onlyEncrypted(t *evidence.Television) bool {
	_, shown := t.Shown()
	return !shown && slices.ContainsFunc(t.Programs, func(p evidence.TVProgram) bool { return p.Encrypted })
}

// toWatch returns the middle of each television channel that is in a record, strongest first.
func toWatch(o journal.Observation) []int64 {
	found := slices.Clone(o.Signals)
	slices.SortStableFunc(found, func(a, b signals.Signal) int { return cmp.Compare(b.LevelDB, a.LevelDB) })
	var out []int64
	for _, f := range found {
		if c, ok := bands.TelevisionAt(f.Hz); ok && !f.Own && !slices.Contains(out, c.MiddleHz) && len(out) < mostListenTo {
			out = append(out, c.MiddleHz)
		}
	}
	return out
}

func describeTelevision(o journal.Observation, p profile.Profile, took time.Duration, say func(string, ...any)) {
	c, _ := bands.TelevisionAt(p.TV.FrequencyHz)
	where := fmt.Sprintf("television channel %d (%s MHz)", c.Number, mhz(c.MiddleHz))
	if len(o.Videos) == 0 {
		how := "Someone received %s for %s. No video was recorded."
		if o.Capture == evidence.Live {
			how = "Someone watched %s live for %s. No video was recorded."
		}
		say(how, where, length(took))
	} else {
		total := int64(0)
		for _, v := range o.Videos {
			total += v.DurationMS
		}
		parts := ""
		if n := len(o.Videos); n > 1 {
			parts = fmt.Sprintf(" in %d parts", n)
		}
		say("A recording of %s, %s long%s.", where, length(time.Duration(total)*time.Millisecond), parts)
	}
	t := o.Television
	if t == nil {
		return
	}
	if t.Missing == evidence.NotReadable {
		say("A station is there, but it was too weak, or had too many echoes, to be read.")
		return
	}
	if !t.Received {
		say("Nothing could be read. The station may be too weak here, or send in another format, such as ATSC 3.0. That does not mean that there is none.")
		return
	}
	if on, ok := t.Shown(); ok && on.Title() != "" {
		say("The program calls itself “%s”.", on.Title())
	}
	if n := len(t.Programs); n > 1 {
		say("The channel sends %d programs.", n)
	}
	if onlyEncrypted(t) {
		say("What was asked for is encrypted, and stays closed.")
	}
	switch n := len(t.Gaps); n {
	case 0:
	case 1:
		say("The radio was tuned anew to take in the channel beside it too, so a moment is missing.")
	default:
		say("The radio was tuned anew %d times to take in a channel beside it too, so %d moments are missing.", n, n)
	}
	if t.Damaged > 0 {
		say("%d of %d packets were damaged, so the picture has flaws.", t.Damaged, t.Packets)
	}
	if o.Dropouts != nil && *o.Dropouts > 0 {
		say("Samples were lost %d times, so parts are missing.", *o.Dropouts)
	}
}

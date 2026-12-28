package api

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// picture sends one that came by radio as a PNG file.
func (s *Server) picture(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	_, file, err := s.journal.Picture(r.Context(), r.PathValue("picture_id"))
	if err != nil {
		return nil, err
	}
	return raw(func(w http.ResponseWriter, _ *http.Request) {
		// Pictures never change, but whoever may see them can.
		w.Header().Set("Cache-Control", "private, no-cache")
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Content-Length", strconv.Itoa(len(file)))
		_, _ = w.Write(file)
	}), nil
}

func picturesJSON(o journal.Observation) []object {
	out := []object{}
	for _, p := range o.Pictures {
		out = append(out, object{
			"id": p.ID, "number": p.Number, "frequency_hz": p.FrequencyHz, "mode": p.Mode, "width": p.Width, "height": p.Height,
			"started_at": journal.Stamp(p.StartedAt), "seconds": float64(p.DurationMS) / 1000, "lines_received": p.Received,
			"start_missed": p.StartMissed, "bytes": p.Bytes,
		})
	}
	return out
}

func describePictures(o journal.Observation, p profile.Profile, took time.Duration, say func(string, ...any)) {
	how := "Someone looked for pictures of the space station on %s MHz for %s."
	if o.Capture == evidence.Live {
		how = "Someone looked live for pictures of the space station on %s MHz for %s."
	}
	say(how, mhz(p.SSTV.FrequencyHz), length(took))
	partly := 0
	for _, one := range o.Pictures {
		if one.StartMissed || one.Received < one.Height {
			partly++
		}
	}
	switch n := len(o.Pictures); {
	case n == 0:
		say("None came. That does not mean that none was sent: it sends only on a few announced days, and has to be above the horizon.")
	case n == 1:
		say("1 picture came.")
	default:
		say("%d pictures came.", n)
	}
	switch {
	case partly == 1:
		say("Parts of one are missing.")
	case partly > 1:
		say("Parts of %d are missing.", partly)
	}
	if o.Dropouts != nil && *o.Dropouts > 0 {
		say("Samples were lost %d times.", *o.Dropouts)
	}
}

// picturesAt says whether pictures can be received at a frequency. ok is false where none are sent.
func (s *Server) picturesAt(hz int64) (o object, ok bool) {
	at, ok := bands.PicturesAt(hz)
	if !ok {
		return nil, false
	}
	const detail = "The International Space Station sends pictures here on a few announced days, while it passes. The station shows them line by line and keeps them. Everything else that is sent here stays closed, also its sound."
	if !slices.Contains(s.source.Live().Classes(), profile.ISSPictures) {
		return ability("receive_pictures", detail+" No radio of this station can do that now: it takes a HackRF and aetherrf-rx."), true
	}
	o = s.able("receive_pictures", detail, at, profile.ISSPictures)
	if p, ok := finder.PictureRecipe(at); ok {
		o["profile_id"] = p.ID
	}
	return o, true
}

// shot finds the newest record with pictures of a frequency. 0 is any.
func (q *seeing) shot(hz int64) (journal.Observation, bool, error) {
	at, _ := bands.PicturesAt(hz)
	return q.newest(journal.ObservationFilter{Pictures: true}, func(o journal.Observation) bool {
		return at == 0 || slices.ContainsFunc(o.Pictures, func(p journal.Picture) bool { return p.FrequencyHz == at })
	})
}

func (q *seeing) pictures(hz int64, out object) (string, error) {
	if q.o != nil {
		q.showing(*q.o, out)
		switch {
		case len(q.o.Pictures) > 0:
			return "", nil
		case recipeOf(*q.o).SSTV != nil:
			return "No picture came. That does not mean that none was sent.", nil
		}
		return "Nobody looked for pictures in this record.", nil
	}
	o, there, err := q.shot(hz)
	if err != nil || !there {
		return fmt.Sprintf("No picture was received yet on %s MHz. The space station sends some only on a few announced days.", mhz(hz)), err
	}
	q.showing(o, out)
	return "", nil
}

package api

import (
	"cmp"
	"context"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/visual"
)

const defaultVisualHours = 24

// seeing is one question for visuals, with what was found to answer it.
type seeing struct {
	*Server
	ctx   context.Context
	now   int64
	hz    int64                // 0 if it is not about one frequency.
	kind  string               // Of messages, if it is about some.
	hours int                  // How far back.
	asked url.Values           // What the page needs to show the same.
	o     *journal.Observation // Nil unless it is about one record.
}

// visuals says which pictures fit a frequency or a record, from the tables and the records.
func (s *Server) visuals(r *http.Request) (any, error) {
	p := query(r, "visual", "observation_id", "frequency_hz", "kind", "hours")
	q := seeing{Server: s, ctx: r.Context(), now: s.source.Live().NowMS, asked: p.values}
	q.hz = int64(p.integer("frequency_hz", 0, profile.MinHz, profile.MaxHz))
	q.hours = p.integer("hours", defaultVisualHours, 1, 168)
	only, id := visual.Name(p.values.Get("visual")), p.values.Get("observation_id")
	if _, ok := visual.Of(only); !ok && p.values.Has("visual") {
		p.fail("visual must be one of %s", visual.Join(names()))
	}
	if _, ok := bands.ReadingOf(p.values.Get("kind")); !ok && p.values.Has("kind") {
		p.fail("kind must be aircraft, ships or devices")
	}
	if p.values.Has("observation_id") && (id == "" || len(id) > 100) {
		p.fail("observation_id must have 1 to 100 characters")
	}
	if p.err != nil {
		return nil, p.err
	}
	q.kind = p.values.Get("kind")
	fits, err := q.settle(id, only)
	if err != nil {
		return nil, err
	}
	out := []object{}
	for _, name := range fits {
		if only != "" && name != only {
			continue
		}
		one, err := q.of(name)
		if err != nil {
			return nil, err
		}
		out = append(out, one)
	}
	return object{"visuals": out}, nil
}

func names() []visual.Name {
	out := make([]visual.Name, len(visual.All))
	for i, a := range visual.All {
		out[i] = a.Name
	}
	return out
}

// settle finds out what the question is about, and returns what fits it, best first. If one
// visual is asked for and does not fit, that is an error with the reason.
func (q *seeing) settle(id string, only visual.Name) ([]visual.Name, error) {
	if id != "" {
		o, err := q.journal.Observation(q.ctx, id)
		if err != nil {
			return nil, err
		}
		q.o = &o
	} else if q.hz == 0 {
		done, err := q.unanchored(only)
		if err != nil || done != nil {
			return done, err
		}
	}
	var fits []visual.Name
	switch {
	case q.o != nil:
		var err error
		if fits, err = q.ofRecord(); err != nil {
			return nil, err
		}
	case q.hz > 0:
		var err error
		if fits, err = q.ofFrequency(); err != nil {
			return nil, err
		}
		at := visual.ReadAt(q.hz)
		if q.kind != "" && q.kind != at {
			return nil, invalid("messages of %s are not sent at %s MHz. Give the kind or the frequency, not both", q.kind, mhz(q.hz))
		}
		q.kind = at
	default:
		return nil, nil
	}
	if only != "" && !slices.Contains(fits, only) {
		return nil, q.unfitting(only, fits)
	}
	return fits, nil
}

func (q *seeing) unfitting(only visual.Name, fits []visual.Name) error {
	about, _ := visual.Of(only)
	// The frequency is right, and this station cannot receive it.
	if q.o == nil && slices.Contains(visual.Fitting(q.hz), only) {
		takes := "It takes a HackRF or an RTL-SDR, and the newest container of the station"
		what := "these pictures"
		if only == visual.Video {
			what, takes = "television", "It takes a HackRF, because a channel is wider than other radios can take in, and the newest container of the station"
		}
		return invalid("No radio of this station can receive %s now. %s", what, takes)
	}
	what := "this record"
	if q.hz > 0 {
		what = mhz(q.hz) + " MHz (" + bands.At(q.hz).Title + ")"
	}
	return invalid("%s does not fit %s: %s. What fits: %s", only, what, about.Needs, visual.Join(fits))
}

// unanchored is for a question that names no frequency and no record. It returns what fits,
// or nil after it has chosen a record or a frequency to go on with.
func (q *seeing) unanchored(only visual.Name) ([]visual.Name, error) {
	if only == visual.Map && q.kind == bands.ReadDevices {
		return nil, invalid("sensors and remotes send no position. A map has aircraft and ships")
	}
	if q.kind != "" && only == "" {
		return visual.OfMessages(q.kind), nil
	}
	if only == visual.Map || only == visual.Messages {
		return []visual.Name{only}, nil
	}
	if q.kind != "" {
		about, _ := bands.ReadingOf(q.kind)
		q.hz = about.Hz[0]
		return nil, nil
	}
	f := journal.ObservationFilter{Audio: only == visual.Sound, Video: only == visual.Video, Pictures: only == visual.Pictures,
		Spectrum: !slices.Contains([]visual.Name{"", visual.Sound, visual.Video, visual.Pictures}, only)}
	found, _, err := q.journal.Observations(q.ctx, f, journal.Page{Limit: 1})
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		if only == "" {
			return nil, nil
		}
		return []visual.Name{only}, nil
	}
	q.o = &found[0]
	return nil, nil
}

// ofFrequency leaves out television and pictures if this station can neither receive them now nor
// has any.
func (q *seeing) ofFrequency() ([]visual.Name, error) {
	fits, can := visual.Fitting(q.hz), q.source.Live().Classes()
	for _, one := range []struct {
		name  visual.Name
		class profile.Class
		any   func(int64) (journal.Observation, bool, error)
	}{{visual.Video, profile.BroadcastTV, q.recorded}, {visual.Pictures, profile.ISSPictures, q.shot}} {
		if !slices.Contains(fits, one.name) || slices.Contains(can, one.class) {
			continue
		}
		if _, there, err := one.any(q.hz); err != nil {
			return nil, err
		} else if !there {
			fits = slices.DeleteFunc(fits, func(n visual.Name) bool { return n == one.name })
		}
	}
	return fits, nil
}

// ofRecord returns what fits a record: only what a record like it can hold.
func (q *seeing) ofRecord() ([]visual.Name, error) {
	recipe := recipeOf(*q.o)
	from, to := covers(*q.o, recipe)
	if q.hz > 0 && (q.hz < from || q.hz > to) {
		where := mhz((from+to)/2) + " MHz"
		if recipe.Sweep != nil {
			where = mhz(from) + " to " + mhz(to) + " MHz"
		}
		return nil, invalid("this record does not cover %s MHz. It is about %s", mhz(q.hz), where)
	}
	kind := ""
	if q.o.Decoded != nil {
		kind = q.o.Decoded.Kind
	}
	if q.kind != "" && q.kind != kind {
		return nil, invalid("this record was not made to read messages of %s", q.kind)
	}
	if q.kind = kind; kind != "" {
		about, _ := bands.ReadingOf(kind)
		at := about.Hz[0]
		if hz := recipe.Reading().FrequencyHz; hz > 0 {
			at = hz
		}
		q.hz = cmp.Or(q.hz, at)
		return slices.Concat(visual.OfMessages(kind), visual.WithMessages(kind)), nil
	}
	if recipe.Audio != nil {
		q.hz = recipe.Audio.FrequencyHz
		return visual.Fitting(q.hz), nil
	}
	if recipe.SSTV != nil {
		q.hz = recipe.SSTV.FrequencyHz
		return visual.Fitting(q.hz), nil
	}
	if recipe.TV != nil {
		q.hz = recipe.TV.FrequencyHz
		return visual.Fitting(q.hz), nil
	}
	if q.hz > 0 || to-from > wide {
		t := bands.Unknown // A look at many bands at once is about none of them.
		if q.hz > 0 {
			t = bands.At(q.hz).Type
		}
		return visual.Levels(t), nil
	}
	return visual.Levels(bands.At(q.strongest()).Type), nil
}

// strongest returns the frequency that stands out most in the record, or its middle.
func (q *seeing) strongest() int64 {
	best, hz := 0.0, int64(0)
	for _, f := range q.o.Signals {
		if !f.Own && f.AboveDB > best {
			best, hz = f.AboveDB, f.Hz
		}
	}
	if hz == 0 {
		from, to := covers(*q.o, recipeOf(*q.o))
		hz = (from + to) / 2
	}
	return hz
}

// of describes one visual, with where its data is or why there is none.
func (q *seeing) of(name visual.Name) (object, error) {
	about, _ := visual.Of(name)
	hz := q.hz
	if hz == 0 && q.o != nil && (name == visual.Level || name == visual.Activity) {
		hz = q.strongest()
	}
	kind := bands.Unknown
	switch {
	case hz > 0:
		kind = bands.At(hz).Type
	case q.kind != "":
		of, _ := bands.ReadingOf(q.kind)
		kind = bands.At(of.Hz[0]).Type
	case name == visual.Map:
		kind = bands.AircraftPosition
	case q.o != nil && name != visual.Sound && name != visual.Video && name != visual.Pictures:
		if from, to := covers(*q.o, recipeOf(*q.o)); to-from <= wide {
			kind = bands.At(q.strongest()).Type
		}
	}
	out := object{
		"visual": name, "title": about.Title, "signal": kind.Title(), "nature": visual.NatureOf(kind), "shows": about.Shows,
		"read": visual.ReadingOf(name, kind), "use": about.Use, "simulated": q.cfg.Mode == evidence.ModeSimulation,
	}
	page := url.Values{"visual": {string(name)}}
	for _, key := range []string{"observation_id", "frequency_hz", "kind", "hours"} {
		if q.asked.Has(key) {
			page.Set(key, q.asked.Get(key))
		}
	}
	if name != visual.Map && hz > 0 {
		out["frequency_hz"] = hz
		if (name == visual.Level || name == visual.Activity) && q.o != nil {
			page.Set("frequency_hz", strconv.FormatInt(hz, 10))
			page.Set("observation_id", q.o.ID)
		}
	}
	out["page"] = "#/look?" + page.Encode()
	missing, err := q.data(name, hz, out)
	if err != nil {
		return nil, err
	}
	if out["ready"] = missing == ""; missing != "" {
		out["missing"] = missing
	}
	return out, nil
}

// data adds what the visual shows, or returns why there is nothing.
func (q *seeing) data(name visual.Name, hz int64, out object) (missing string, err error) {
	switch name {
	case visual.Map:
		return q.positions(out)
	case visual.Messages:
		return q.messages(hz, out)
	case visual.Pictures:
		return q.pictures(hz, out)
	case visual.Video:
		return q.video(hz, out)
	case visual.Sound:
		return q.sound(hz, out)
	case visual.Level, visual.Activity:
		return q.overTime(hz, out)
	default:
		return q.levels(hz, out)
	}
}

func (q *seeing) showing(o journal.Observation, out object) {
	out["observation_id"], out["newest_at"] = o.ID, journal.Stamp(o.EndedAt)
	if id := recipeOf(o).ID; id != "" {
		out["profile_id"] = id
	}
}

func (q *seeing) since() int64 {
	return q.now - (time.Duration(q.hours) * time.Hour).Milliseconds()
}

func nobodyLooked(where string) string {
	return "Nobody has looked " + where + ", so the station does not know whether anything was there."
}

func lastHours(n int) string {
	if n == 1 {
		return "in the last hour"
	}
	return "in the last " + strconv.Itoa(n) + " hours"
}

func (q *seeing) looked(kinds ...string) string {
	return nobodyLooked("for " + strings.Join(kinds, " or ") + " " + lastHours(q.hours))
}

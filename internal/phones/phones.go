// Package phones keeps what the station asks of the owner's phones, what became of it, and the last exact place of one that is
// looked for. A phone fetches its requests: the station never connects to one. None of it is evidence, so it is apart from the journal.
package phones

import (
	"errors"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/mesh"
)

// The kinds of requests, which are also what a phone offers. Tell is offered already, and nothing asks for it yet.
const (
	Look = "look"
	Show = "show"
	Ask  = "ask"
	Find = "find"
)

// States of a request.
const (
	Waiting = "waiting"
	Taken   = "taken"
	Done    = "done"
	Refused = "refused"
	Cannot  = "cannot"
	Ended   = "ended"
)

// Reasons why the station ended a request.
const (
	TooLate    = "too_late"
	TrustEnded = "trust_ended"
	TakenBack  = "taken_back"
)

const (
	// lasts is how long a request waits for its phone, and searches how long a search does.
	lasts    = time.Hour
	searches = 24 * time.Hour
	// afterFirst is how long a search goes on once the phone said where it is.
	afterFirst = 30 * time.Minute
	// lookAgain is how old a look may be that is still an answer.
	lookAgain = 2 * time.Minute
	// Remembered is how long a request and an exact place are known. It protects people, so it is no limit that can be raised.
	Remembered   = 24 * time.Hour
	mostOpen     = 8
	mostKept     = 40
	placeEvery   = time.Minute
	lastAgain    = time.Hour
	clocksDiffer = 2 * time.Minute
	// LowBattery is the most that a battery may have for the last place.
	LowBattery = 10
)

// The values that some fields can have.
var (
	Lookable  = []string{"connection", "cellular", "wifi", "bluetooth"}
	screens   = []string{"now", "signals", "map", "ask", "record"}
	answers   = []string{"yes", "no", "unsure"}
	reasons   = []string{"screen_off", "no_permission", "sense_off", "location_off", "battery_saver", "not_open", "not_offered", "not_known", "try_later"}
	forAWhile = []string{"location_off", "battery_saver", "screen_off", "try_later"}
)

// Reasons why the station does not do something. Each says it in words for the person.
var (
	ErrUnknown    = errors.New("no such request")
	ErrOver       = errors.New("this request is over")
	ErrNotOffered = errors.New("this device does not offer that. Its person can turn it on there")
	ErrPaused     = errors.New("this device is paused, and answers only a search")
	ErrBusy       = errors.New("8 requests wait for this device already")
	ErrBlind      = errors.New("none of these senses is on at this device")
	ErrTrust      = errors.New("this device is not trusted. Trust it first")
	ErrBattery    = errors.New("the last place is only for a battery of 10 percent or less")
	ErrTooSoon    = errors.New("the last place was sent less than an hour ago")
)

// LookFor is what a look has to look for.
type LookFor struct {
	Senses    []string  `json:"senses"`
	NewerThan time.Time `json:"newer_than"`
}

// Opens is what the app is to show.
type Opens struct {
	Screen        string `json:"screen"`
	ObservationID string `json:"observation_id,omitempty"`
	FrequencyHz   int64  `json:"frequency_hz,omitempty"`
}

// Question is one from a fixed list.
type Question struct {
	Question    string `json:"question"`
	FrequencyHz int64  `json:"frequency_hz"`
}

// Search is how a phone is looked for.
type Search struct {
	EverySeconds int `json:"every_seconds"`
	Ring         int `json:"ring,omitempty"`
}

// Fix is exactly where a phone is.
type Fix struct {
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	AccuracyM float64   `json:"accuracy_m"`
	FoundAt   time.Time `json:"found_at"`
	Battery   *int      `json:"battery_percent,omitempty"`
}

// Check says what is wrong with it.
func (f Fix) Check(now time.Time) error {
	switch {
	case !(f.Latitude >= -90 && f.Latitude <= 90) || !(f.Longitude >= -180 && f.Longitude <= 180):
		return errors.New("latitude must be -90 to 90 and longitude -180 to 180")
	case !(f.AccuracyM >= 0 && f.AccuracyM <= 100_000):
		return errors.New("accuracy_m must be 0 to 100000")
	case f.Battery != nil && (*f.Battery < 0 || *f.Battery > 100):
		return errors.New("battery_percent must be 0 to 100")
	case f.FoundAt.After(now.Add(clocksDiffer)) || now.Sub(f.FoundAt) > Remembered:
		return errors.New("found_at must be in the last 24 hours, and not in the future")
	}
	return nil
}

// Want is what somebody asks a phone for.
type Want struct {
	Kind string
	Look *LookFor
	Show *Opens
	Ask  *Question
}

// Check says what is wrong with it. A kind has only what belongs to it.
func (w Want) Check() error {
	switch {
	case w.Kind != Look && w.Kind != Show && w.Kind != Ask:
		return errors.New("kind must be look, show or ask")
	case (w.Look != nil && w.Kind != Look) || (w.Show != nil) != (w.Kind == Show) || (w.Ask != nil) != (w.Kind == Ask):
		return errors.New("give the field with the name of the kind, and no other")
	case w.Look != nil:
		return checkSenses(w.Look.Senses)
	case w.Show != nil:
		return w.Show.check()
	case w.Ask != nil && w.Ask.Question != "receive_here":
		return errors.New("question must be receive_here")
	case w.Ask != nil && !frequency(w.Ask.FrequencyHz):
		return errors.New("frequency_hz must be 1000000 to 300000000000")
	}
	return nil
}

func frequency(hz int64) bool { return hz >= 1_000_000 && hz <= 300_000_000_000 }

func checkSenses(names []string) error {
	if len(names) == 0 {
		return errors.New("senses must name at least one")
	}
	for i, one := range names {
		if !slices.Contains(Lookable, one) || slices.Contains(names[:i], one) {
			return errors.New("senses must be connection, cellular, wifi or bluetooth, each once")
		}
	}
	return nil
}

func (o Opens) check() error {
	switch {
	case !slices.Contains(screens, o.Screen):
		return errors.New("screen must be now, signals, map, ask or record")
	case (o.ObservationID != "") != (o.Screen == "record"):
		return errors.New("observation_id belongs to record, which needs it")
	case o.FrequencyHz != 0 && (o.Screen != "signals" || !frequency(o.FrequencyHz)):
		return errors.New("frequency_hz belongs to signals, and must be 1000000 to 300000000000")
	}
	return nil
}

// Request is one thing that a phone is asked for.
type Request struct {
	ID     string    `json:"request_id"`
	Kind   string    `json:"kind"`
	Tap    bool      `json:"tap"`
	For    string    `json:"for"`
	MadeAt time.Time `json:"made_at"`
	Until  time.Time `json:"until"`
	Look   *LookFor  `json:"look,omitempty"`
	Show   *Opens    `json:"show,omitempty"`
	Ask    *Question `json:"ask,omitempty"`
	Find   *Search   `json:"find,omitempty"`

	State    string    `json:"state"`
	StateAt  time.Time `json:"state_at,omitzero"`
	Open     bool      `json:"open"`
	Reason   string    `json:"reason,omitempty"`
	LookedAt time.Time `json:"looked_at,omitzero"`
	Answer   string    `json:"answer,omitempty"`
	// Unread is true until the phone answered to it, or to what changed in it.
	Unread bool `json:"unread,omitempty"`
	// FirstAt is when a phone that is looked for said for the first time where it is, and Rang which ringing is over.
	FirstAt time.Time `json:"first_at,omitzero"`
	Rang    int       `json:"rang,omitempty"`
}

func (r *Request) end(now time.Time, state, reason string) {
	r.State, r.StateAt, r.Reason, r.Open, r.Unread = state, now, reason, false, false
}

// Reply is what a phone says became of a request.
type Reply struct {
	State    string     `json:"state"`
	LookedAt *time.Time `json:"looked_at"`
	Answer   string     `json:"answer"`
	Reason   string     `json:"reason"`
	Found    *Fix       `json:"found"`
	Rang     int        `json:"rang"`
}

// check says what is wrong with an answer to r.
func (a Reply) check(now time.Time, r Request) error {
	find := r.Kind == Find && a.State == Taken
	switch {
	case !slices.Contains([]string{Taken, Done, Refused, Cannot}, a.State):
		return errors.New("state must be taken, done, refused or cannot")
	case (a.LookedAt != nil) != (r.Kind == Look && a.State == Done):
		return errors.New("looked_at belongs to a look that is done, which needs it")
	case a.LookedAt != nil && (a.LookedAt.Before(r.Look.NewerThan) || a.LookedAt.After(now.Add(clocksDiffer))):
		return errors.New("looked_at must be after newer_than, and not in the future")
	case (a.Answer != "") != (r.Kind == Ask && a.State == Done) || a.Answer != "" && !slices.Contains(answers, a.Answer):
		return errors.New("answer belongs to a question that is done, which needs yes, no or unsure")
	case (a.Reason != "") != (a.State == Cannot) || a.Reason != "" && !slices.Contains(reasons, a.Reason):
		return errors.New("reason belongs to cannot, which needs one from the list")
	case (a.Found != nil || a.Rang != 0) && !find:
		return errors.New("found and rang belong to a search that is taken")
	case a.Rang < 0 || r.Find != nil && a.Rang > r.Find.Ring:
		return errors.New("rang must be the number of a ringing that was asked for")
	case a.Found != nil:
		return a.Found.Check(now)
	}
	return nil
}

// Offers reports whether a device offers a kind, and whether that needs a tap there.
func offers(d mesh.Said, trusted bool, kind string) (yes, tap bool) {
	i := slices.IndexFunc(d.Offers, func(o mesh.Offer) bool { return o.Offer == kind })
	return i >= 0, i < 0 || !trusted || d.Offers[i].How != mesh.Itself
}

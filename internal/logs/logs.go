// Package logs is the only way to write the station's log. Every entry has a kind from one
// list, and only the fields that are declared here, so that people, programs and models can
// look up what went wrong. What must not be read by a model is taken out before it is kept
// or shown.
//
// The log says what the program noticed. It is no evidence: that is in the journal, which
// works without the log, as the log does without the journal.
package logs

import (
	"context"
	"encoding/json"
	"log"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"
)

// Level says how bad an entry is.
type Level string

// The levels, from the least to the worst.
const (
	Debug Level = "debug"
	Info  Level = "info"
	Warn  Level = "warn"
	Error Level = "error"
)

var levels = []Level{Debug, Info, Warn, Error}

// Valid reports whether there is such a level.
func (l Level) Valid() bool { return slices.Contains(levels, l) }

// AtLeast reports whether l is as bad as other, or worse.
func (l Level) AtLeast(other Level) bool {
	return slices.Index(levels, l) >= slices.Index(levels, other)
}

func (l Level) slog() slog.Level {
	return []slog.Level{slog.LevelDebug, slog.LevelInfo, slog.LevelWarn, slog.LevelError}[slices.Index(levels, l)]
}

// Part is a part of the station.
type Part string

// The parts.
const (
	Station  Part = "station"
	Receiver Part = "receiver"
	Journal  Part = "journal"
	API      Part = "api"
	Network  Part = "network"
	Agents   Part = "agents"
	Models   Part = "models"
)

// Valid reports whether there is such a part.
func (p Part) Valid() bool {
	return slices.Contains([]Part{Station, Receiver, Journal, API, Network, Agents, Models}, p)
}

// Audience says who may read a kind of entry.
type Audience int

// The audiences. The zero value is the smallest.
const (
	Auditors Audience = iota // Only who may read everything.
	OwnJobs                  // Also who may see the job that it is about.
	Everyone                 // Everyone who may read at all.
)

// Kind is one thing that can happen. Warnings and errors say what they mean and what to do.
type Kind struct {
	Code          string
	Part          Part
	Level         Level
	Seen          Audience
	Message       string
	Means, Advice string
	OverBy        string // The code of the entry that says that it is over.
}

var kinds = map[string]*Kind{}

func add(k Kind) *Kind {
	if kinds[k.Code] != nil {
		panic("logs: two kinds are called " + k.Code)
	}
	kinds[k.Code] = &k
	return &k
}

// Find returns the kind with a code, or nil. An older version may have written others.
func Find(code string) *Kind { return kinds[code] }

// Fields are the details of an entry. Nothing else can be logged.
type Fields struct {
	ReceiverID   string  `json:"receiver_id,omitempty"` // The station's name for a radio, never its serial number.
	JobID        string  `json:"job_id,omitempty"`
	DutyID       string  `json:"duty_id,omitempty"`
	ProfileID    string  `json:"profile_id,omitempty"`
	State        string  `json:"state,omitempty"`
	Reason       string  `json:"reason,omitempty"`
	Detail       string  `json:"detail,omitempty"`
	Doing        string  `json:"doing,omitempty"`
	Tool         string  `json:"tool,omitempty"`
	Mode         string  `json:"mode,omitempty"`
	Version      string  `json:"version,omitempty"`
	From         string  `json:"from,omitempty"`
	To           string  `json:"to,omitempty"`
	RetrySeconds float64 `json:"retry_seconds,omitempty"`
	Count        int     `json:"count,omitempty"`
	Enabled      *bool   `json:"enabled,omitempty"`

	// Only for those who may read everything.
	Error      string `json:"error,omitempty"`
	ClientID   string `json:"client_id,omitempty"`
	Path       string `json:"path,omitempty"` // The pattern of an operation, never what a caller sent.
	Port       string `json:"port,omitempty"` // Which of the two: network or direct.
	Address    string `json:"address,omitempty"`
	Connection string `json:"connection,omitempty"`
	OtherID    string `json:"other_id,omitempty"` // The name that an owner gave to another station.

	// Err becomes Error.
	Err error `json:"-"`
	// Serials are the serial numbers that the texts may hold. An RTL-SDR can have any, such as 7,
	// so no pattern finds it.
	Serials []string `json:"-"`
}

// Public is f without what only those see who may read everything.
func (f Fields) Public() Fields {
	f.Error, f.ClientID, f.Path, f.Port, f.Address, f.Connection, f.OtherID = "", "", "", "", "", "", ""
	return f
}

// ready turns an error into text, and takes out of every text what must not be there.
func (f Fields) ready() Fields {
	if f.Err != nil {
		f.Error, f.Err = f.Err.Error(), nil
	}
	for _, s := range f.Serials {
		f.Detail, f.Error = without(f.Detail, s), without(f.Error, s)
	}
	f.Serials = nil
	v := reflect.ValueOf(&f).Elem()
	for i := range v.NumField() {
		if one := v.Field(i); one.Kind() == reflect.String {
			one.SetString(Clean(one.String()))
		}
	}
	return f
}

// attributes are the fields that are set, for the screen.
func (f Fields) attributes() []slog.Attr {
	var out []slog.Attr
	v := reflect.ValueOf(f)
	for i := range v.NumField() {
		name, _, _ := strings.Cut(v.Type().Field(i).Tag.Get("json"), ",")
		if one := v.Field(i); name != "-" && !one.IsZero() {
			out = append(out, slog.Any(name, reflect.Indirect(one).Interface()))
		}
	}
	return out
}

// Stamp writes a time as the API does.
func Stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z07:00") }

// Entry is one line of the log.
type Entry struct {
	ID       int64     `json:"id"`
	At       time.Time `json:"at"`
	Level    Level     `json:"level"`
	Part     Part      `json:"part"`
	Code     string    `json:"code"`
	Message  string    `json:"message"`
	Fields   Fields    `json:"fields"`
	Repeated int       `json:"repeated,omitempty"` // Within joinWithin of the first one.
	LastAt   time.Time `json:"last_at,omitzero"`

	key    string
	opened time.Time // By a clock that never jumps.
}

const (
	// The same entry again within this time is only counted.
	joinWithin = time.Minute
	mostKept   = 8000
	retryAfter = time.Minute
)

// Log is a station's log. Its methods work from every goroutine, and nil logs nothing.
type Log struct {
	screen *slog.Logger
	now    func() time.Time

	mu      sync.Mutex
	entries []*Entry // Oldest first.
	last    int64
	open    map[string]*Entry // Those that a repetition would join.
	disk    disk
	unsaved []*Entry
}

// Write adds an entry of kind k.
func (l *Log) Write(k *Kind, f Fields) { l.write(k, f, true) }

// Keep adds an entry without showing it, because whoever started the station will.
func (l *Log) Keep(k *Kind, f Fields) { l.write(k, f, false) }

func (l *Log) write(k *Kind, f Fields, show bool) {
	if l == nil {
		return
	}
	f = f.ready()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.settle(false)
	if k.Level == Debug && !l.screen.Enabled(context.Background(), slog.LevelDebug) {
		return
	}
	raw, _ := json.Marshal(f) // Plain fields. An error would only join more.
	at, key := l.now().UTC().Truncate(time.Millisecond), k.Code+string(raw)
	if e := l.open[key]; e != nil {
		e.Repeated++
		e.LastAt = at
		return
	}
	e := l.append(k, f, at)
	e.key, e.opened = key, time.Now()
	l.open[key] = e
	if show {
		l.show(e)
	}
	l.save()
}

func (l *Log) append(k *Kind, f Fields, at time.Time) *Entry {
	l.last++
	e := &Entry{ID: l.last, At: at, Level: k.Level, Part: k.Part, Code: k.Code, Message: k.Message, Fields: f}
	l.entries = append(l.entries, e)
	if extra := len(l.entries) - mostKept; extra > 0 {
		l.entries = slices.Delete(l.entries, 0, extra)
	}
	l.unsaved = append(l.unsaved, e)
	return e
}

func (l *Log) show(e *Entry) {
	r := slog.NewRecord(e.At, e.Level.slog(), e.Message, 0)
	r.AddAttrs(slog.String("part", string(e.Part)), slog.String("code", e.Code))
	r.AddAttrs(e.Fields.attributes()...)
	if e.Repeated > 0 {
		r.AddAttrs(slog.Int("repeated", e.Repeated))
	}
	if h := l.screen.Handler(); h.Enabled(context.Background(), r.Level) {
		_ = h.Handle(context.Background(), r) // Nobody is left to tell.
	}
}

// settle writes down how often the entries were repeated whose time to be joined is over.
func (l *Log) settle(all bool) {
	for key, e := range l.open {
		if !all && time.Since(e.opened) < joinWithin {
			continue
		}
		delete(l.open, key)
		if e.Repeated > 0 {
			l.show(e)
			l.unsaved = append(l.unsaved, e)
		}
	}
}

// Close writes what is left.
func (l *Log) Close() {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.settle(true)
	l.disk.retry = time.Time{}
	l.save()
	l.disk.close()
}

// Lines is for a library that can only write lines. Each becomes an entry of kind k.
func (l *Log) Lines(k *Kind) *log.Logger { return log.New(lines{l, k}, "", 0) }

type lines struct {
	to   *Log
	kind *Kind
}

func (w lines) Write(b []byte) (int, error) {
	w.to.Write(w.kind, Fields{Error: string(b)})
	return len(b), nil
}

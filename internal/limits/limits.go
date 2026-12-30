// Package limits holds what the owner may set about how much the station and its local
// agent do. It has the defaults, the ranges and the sizes. What is about safety or about
// rights is no limit in this sense and has no place here.
package limits

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// Name is the name of a limit, the same in the API and in the configuration file.
type Name string

// The limits of the local agent, and then those of the station.
const (
	Scans         Name = "scans_per_question"
	Looks         Name = "looks_per_question"
	ScanWait      Name = "scan_wait_seconds"
	Lookups       Name = "lookups_per_answer"
	ReplyTokens   Name = "tokens_per_reply"
	Context       Name = "context_tokens"
	Questions     Name = "questions_per_discussion"
	ReplySeconds  Name = "reply_seconds"
	AnswerSeconds Name = "answer_seconds"

	LiveSession    Name = "live_session_seconds"
	LiveUnattended Name = "live_unattended_seconds"
	Recording      Name = "recording_seconds"
	VideoRecording Name = "video_recording_seconds"
	Decoders       Name = "decoders_at_once"
	WaitingEach    Name = "jobs_waiting_each"
	Waiting        Name = "jobs_waiting"
)

// Group says what a limit is about.
type Group string

// The two groups.
const (
	Agent   Group = "agent"
	Station Group = "station"
)

// Unit says what a limit counts.
type Unit string

// The units.
const (
	Count   Unit = "count"
	Seconds Unit = "seconds"
	Tokens  Unit = "tokens"
)

// Limit describes one limit.
type Limit struct {
	Name         Name
	Group        Group
	Title, About string
	Unit         Unit
	Min, Max     int64
	in           [3]int64 // In the order of Sizes.
}

// In returns its value in a size.
func (l Limit) In(size Size) int64 {
	return l.in[max(slices.IndexFunc(Sizes, func(s Described) bool { return s.Size == size.or() }), 0)]
}

// Default is its value if nobody chose anything.
func (l Limit) Default() int64 { return l.In(Normal) }

// Size names a set of values that belong together.
type Size string

// The sizes. The zero value counts as Normal.
const (
	Small  Size = "small"
	Normal Size = "normal"
	Large  Size = "large"
)

func (s Size) or() Size {
	if s == "" {
		return Normal
	}
	return s
}

// Described is a size with words for people.
type Described struct {
	Size         Size
	Title, About string
}

// Settings are what someone chose. The zero value is what the station always did. They are
// passed around by value and never changed in place.
type Settings struct {
	Size Size
	Own  map[Name]int64 // What differs from the size.
}

// Of returns the value in force.
func (s Settings) Of(name Name) int64 {
	if v, ok := s.Own[name]; ok {
		return v
	}
	l, _ := Find(name)
	return l.In(s.Size)
}

// Count returns a limit that counts something.
func (s Settings) Count(name Name) int { return int(s.Of(name)) }

// Time returns a limit in seconds as a duration.
func (s Settings) Time(name Name) time.Duration { return time.Duration(s.Of(name)) * time.Second }

// Equal says whether two choices are the same one.
func (s Settings) Equal(o Settings) bool {
	return s.Size.or() == o.Size.or() && maps.Equal(s.Own, o.Own)
}

// With returns the settings with one limit set by itself.
func (s Settings) With(name Name, value int64) Settings {
	own := maps.Clone(s.Own)
	if own == nil {
		own = map[Name]int64{}
	}
	own[name] = value
	return Settings{Size: s.Size.or(), Own: own}
}

// Find returns the description of a limit.
func Find(name Name) (Limit, bool) {
	i := slices.IndexFunc(All, func(l Limit) bool { return l.Name == name })
	if i < 0 {
		return Limit{}, false
	}
	return All[i], true
}

// Check returns what is wrong with a choice, for the person who made it.
func (s Settings) Check() error {
	if !slices.ContainsFunc(Sizes, func(d Described) bool { return d.Size == s.Size.or() }) {
		return fmt.Errorf("size %q must be small, normal or large", s.Size)
	}
	var wrong []string
	for _, name := range slices.Sorted(maps.Keys(s.Own)) {
		l, known := Find(name)
		if v := s.Own[name]; !known {
			wrong = append(wrong, fmt.Sprintf("there is no limit called %q", name))
		} else if v < l.Min || v > l.Max {
			wrong = append(wrong, fmt.Sprintf("%s is %d and must be %d to %d", name, v, l.Min, l.Max))
		}
	}
	if len(wrong) == 0 {
		wrong = s.apart()
	}
	if len(wrong) > 0 {
		return fmt.Errorf("%s", strings.Join(wrong, "; "))
	}
	return nil
}

// apart names values that do not fit together.
func (s Settings) apart() (wrong []string) {
	if most := s.Of(Context) / 3; s.Of(ReplyTokens) > most {
		wrong = append(wrong, fmt.Sprintf("%s is %d and must be at most %d, a third of %s: the question and what is looked up have to fit too",
			ReplyTokens, s.Of(ReplyTokens), most, Context))
	}
	if s.Of(AnswerSeconds) < s.Of(ReplySeconds) {
		wrong = append(wrong, fmt.Sprintf("%s is %d and must be at least %d, the value of %s: an answer has one reply or more",
			AnswerSeconds, s.Of(AnswerSeconds), s.Of(ReplySeconds), ReplySeconds))
	}
	if s.Of(Waiting) < s.Of(WaitingEach) {
		wrong = append(wrong, fmt.Sprintf("%s is %d and must be at least %d, the value of %s",
			Waiting, s.Of(Waiting), s.Of(WaitingEach), WaitingEach))
	}
	return wrong
}

// Reached is a limit that kept something from happening.
type Reached struct {
	Name   Name   `json:"name"`
	Value  int64  `json:"value"`
	Detail string `json:"detail"`
}

// Where tells people where a limit can be changed. Every message about one ends with it.
const Where = "An owner can change this under Settings, Limits."

// Reach describes that a limit was reached. The text has the value as %d.
func (s Settings) Reach(name Name, text string) Reached {
	return Reached{Name: name, Value: s.Of(name), Detail: fmt.Sprintf(text, s.Of(name)) + " " + Where}
}

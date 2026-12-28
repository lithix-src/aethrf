package live

import (
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// mostTexts is how many texts of a station one session keeps. At three minutes a song that is
// five hours, and a station that changes its text every second cannot fill the journal.
const mostTexts = 100

// Said implements receiver.Stream. It adds what a station says now to what it said before.
func (s *Session) Said(now evidence.Said) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.said == nil {
		s.said = &evidence.StationText{Texts: []evidence.SentText{}}
	}
	t := s.said
	t.Groups = now.Groups
	for _, v := range []struct {
		to   *string
		from string
	}{{&t.ProgramID, now.ProgramID}, {&t.CallSign, now.CallSign}, {&t.Name, now.Name}, {&t.ProgramType, now.ProgramType}} {
		if v.from != "" {
			*v.to = v.from
		}
	}
	if now.Text != "" {
		addText(t, now, s.o.Now())
	}
}

// addText keeps each text once. Many stations send the same two or three in turn.
func addText(t *evidence.StationText, now evidence.Said, at time.Time) {
	for i := range t.Texts {
		one := &t.Texts[i]
		if one.Text != now.Text {
			continue
		}
		one.Last = stamp(at)
		if now.Title != "" {
			one.Title = now.Title
		}
		if now.Artist != "" {
			one.Artist = now.Artist
		}
		return
	}
	t.Texts = append(t.Texts, evidence.SentText{Text: now.Text, Title: now.Title, Artist: now.Artist, First: stamp(at), Last: stamp(at)})
	if len(t.Texts) > mostTexts {
		t.Texts = t.Texts[1:]
		t.LeftOut++
	}
}

// StationText returns what the station said in the whole session. It is nil if nobody looked.
func (s *Session) StationText() *evidence.StationText {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.said
}

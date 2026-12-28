package live

import (
	"slices"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/same"
)

// mostAlerts is how many messages of weather radio one session keeps. A real one sends a few a
// day, and someone who sends without end cannot fill the journal.
const mostAlerts = 100

// warned is what weather radio sent in one session.
type warned struct {
	alerts  []evidence.Alert // Nil if nobody listened for any.
	numbers []int            // Of the decoder, for each of them.
}

// Alerts implements receiver.Stream. A message that is already known is replaced by what is known
// of it now, and keeps the time at which it was first heard.
func (s *Session) Alerts(news []evidence.HeardAlert) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w := &s.warned
	if w.alerts == nil {
		w.alerts = []evidence.Alert{}
	}
	now := s.o.Now()
	for _, n := range news {
		at := slices.Index(w.numbers, n.Number)
		if n.Header != "" {
			a, ok := same.Read(n.Header, now)
			if !ok {
				continue
			}
			a.Copies, a.Confirmed, a.ReceivedAt = n.Copies, n.Confirmed, stamp(now)
			if at < 0 {
				w.alerts, w.numbers = append(w.alerts, a), append(w.numbers, n.Number)
				at = len(w.alerts) - 1
			} else {
				a.ReceivedAt, a.EndedAt = w.alerts[at].ReceivedAt, w.alerts[at].EndedAt
				w.alerts[at] = a
			}
		}
		if n.Ended && at >= 0 {
			w.alerts[at].EndedAt = stamp(now)
		}
	}
	if more := len(w.alerts) - mostAlerts; more > 0 {
		w.alerts, w.numbers = slices.Delete(w.alerts, 0, more), slices.Delete(w.numbers, 0, more)
	}
}

// Warnings returns what weather radio sent in the whole session. It is nil if nobody listened to it.
func (s *Session) Warnings() []evidence.Alert {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.warned.alerts
}

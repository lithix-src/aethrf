package live

import (
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

func session(open bool) *Session {
	return New(Options{JobID: "job_1", FrequencyHz: 98_500_000, Open: open, Unattended: 20 * time.Second, Now: time.Now})
}

// A watcher that does not read slows down neither the receiver nor the others.
func TestSlowWatcherLosesMessagesAndIsTold(t *testing.T) {
	s := session(true)
	slow, quick := s.Watch(true), s.Watch(true)
	for range backlog + 10 {
		s.Audio(make([]int16, 10))
		<-quick.Messages()
	}
	if !strings.Contains(string(slow.Status()), `"skipped":10`) || !strings.Contains(string(quick.Status()), `"skipped":0`) {
		t.Errorf("slow %s quick %s", slow.Status(), quick.Status())
	}
	s.Close(End{State: "succeeded"})
	s.Close(End{State: "failed"})
	n := 0
	for range slow.Messages() {
		n++
	}
	if n != backlog || !strings.Contains(string(slow.Last()), `"succeeded"`) {
		t.Errorf("%d messages, then %s", n, slow.Last())
	}
	if _, open := <-s.Watch(true).Messages(); open {
		t.Error("someone joined a session that is over")
	}
	slow.Leave()
}

func TestReceptionOfARecordingIsThatOfMostOfIt(t *testing.T) {
	s := session(false)
	for i := range 5 {
		s.Audio(make([]int16, evidence.AudioRateHz))
		s.Reception(evidence.Reception{Heard: i > 0, SNRDB: float64(10 * i), StereoPilot: i > 2})
	}
	got := s.Recordings()
	if len(got) != 1 || got[0].Seconds() != 5 || got[0].Reception != (evidence.Reception{Heard: true, SNRDB: 20}) {
		t.Errorf("%d recordings, %+v", len(got), got[0].Reception)
	}
}

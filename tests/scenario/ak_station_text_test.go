package scenario

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// songs is a station that names itself after a second, and a new song every four seconds.
func songs(second int) (evidence.Said, bool) {
	said := evidence.Said{Groups: 11 * second, ProgramID: "1CF5", CallSign: "KEXP", Name: "KEXP-FM", ProgramType: "Public"}
	if second == 1 {
		return evidence.Said{Groups: 11}, true
	}
	n := second / 4
	said.Text, said.Title, said.Artist = fmt.Sprintf("Song %d by Somebody", n), fmt.Sprintf("Song %d", n), "Somebody"
	return said, true
}

// AK. What a station says about itself is in the record of listening to it.
func TestAK_ARecordKeepsWhatTheStationSaid(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Rx.Says = songs
		w.Start()
		defer w.Stop()
		j := w.Owner().Submit("listen-01", tune(90_300_000, 10))
		w.Sleep(15 * time.Second)
		calls := len(w.Rx.Calls())
		o := testkit.Get[testkit.Record](w, "/v1/observations/"+w.Owner().Job(j.ID).ObservationID, nil)
		s := o.StationText
		if s == nil || s.Groups != 110 || s.ProgramID != "1CF5" || s.CallSign != "KEXP" || s.Name != "KEXP-FM" || s.Program != "Public" || s.LeftOut != 0 {
			t.Fatalf("the record says %+v", s)
		}
		if len(s.Texts) != 3 || s.Texts[1].Text != "Song 1 by Somebody" || s.Texts[1].Title != "Song 1" || s.Texts[1].Artist != "Somebody" {
			t.Fatalf("texts %+v", s.Texts)
		}
		if first, last := s.Texts[1].First, s.Texts[1].Last; last.Sub(first) != 3*time.Second || first.Before(o.StartedAt) || last.After(o.EndedAt) {
			t.Errorf("received from %v to %v, in a record from %v to %v", first, last, o.StartedAt, o.EndedAt)
		}
		if strings.Join(o.Holds, " ") != "spectrum audio station_text" || !strings.Contains(o.Description, "KEXP-FM") {
			t.Errorf("it holds %v and says %q", o.Holds, o.Description)
		}
		if x := highlights(w, o.ID).find("station_text"); x == nil || x.Basis != "sender_said" || !strings.Contains(x.Title, "KEXP-FM") || !strings.Contains(x.Plain, "Song 2") {
			t.Errorf("highlight %+v", x)
		}
		if n := len(w.Rx.Calls()); n != calls {
			t.Errorf("reading it made %d receiver calls", n-calls)
		}
	})
}

// No text, and nobody who looked for any, are two answers.
func TestAK_NoTextIsNotTheSameAsNobodyLooked(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Rx.Says = func(int) (evidence.Said, bool) { return evidence.Said{}, true }
		w.Start()
		defer w.Stop()
		w.Owner().Submit("listen-01", tune(90_300_000, 5))
		w.Sleep(10 * time.Second)
		w.Rx.Says = nil // As on weather radio, which has no text.
		w.Owner().Submit("listen-02", tune(162_550_000, 5))
		w.Sleep(10 * time.Second)
		w.Rx.Says = songs
		w.Owner().Submit("listen-03", tune(94_900_000, 5))
		w.Sleep(10 * time.Second)
		all := w.Records()
		some, never, none := all[0], all[1], all[2]
		if none.StationText == nil || none.StationText.Groups != 0 || none.StationText.Name != "" || len(none.StationText.Texts) != 0 || slices.Contains(none.Holds, "station_text") {
			t.Errorf("a station without text: %+v, holds %v", none.StationText, none.Holds)
		}
		if never.StationText != nil || slices.Contains(never.Holds, "station_text") {
			t.Errorf("weather radio: %+v", never.StationText)
		}
		found := testkit.Get[struct{ Observations []testkit.Record }](w, "/v1/observations?holds=station_text", nil).Observations
		if len(found) != 1 || found[0].ID != some.ID {
			t.Errorf("records with text: %+v", found)
		}
		if h := highlights(w, none.ID); h.find("station_text") != nil {
			t.Error("a highlight about text that nobody sent")
		}
	})
}

func TestAK_LiveTextIsShownAndKeptOnlyWithTheSession(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Rx.Says = songs
		w.Start()
		defer w.Stop()
		live := tune(90_300_000, 0)
		live.Live = true
		for _, keep := range []bool{false, true} {
			j := w.Owner().Submit(fmt.Sprintf("listen-live-%v", keep), live)
			w.Sleep(time.Second)
			watch := w.Owner().Watch(j.ID)
			w.Sleep(9 * time.Second)
			all := watch.Messages("status")
			if s := all[len(all)-1].StationText; s == nil || s.Name != "KEXP-FM" || len(s.Texts) == 0 || s.Texts[len(s.Texts)-1].Title != "Song 2" {
				t.Errorf("live, the station says %+v", s)
			}
			end := "/cancel"
			if keep {
				end = "/finish"
			}
			testkit.Want[any](w.Owner(), 200, "POST", "/v1/jobs/"+j.ID+end, "", nil)
			w.Sleep(3 * time.Second)
			watch.Leave()
		}
		// Nobody recorded the sound. What the station said is kept all the same.
		if o := w.Records(); len(o) != 1 || o[0].StationText == nil || len(o[0].StationText.Texts) != 3 || o[0].Playback.Available {
			t.Errorf("records %+v", o)
		}
	})
}

// A station that changes its text all the time cannot fill the journal.
func TestAK_TextIsBounded(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Rx.Says = func(n int) (evidence.Said, bool) {
			return evidence.Said{Groups: n, Text: fmt.Sprintf("Text %d", n)}, true
		}
		w.Start()
		defer w.Stop()
		live := tune(90_300_000, 0)
		live.Live = true
		j := w.Owner().Submit("listen-live", live)
		w.Sleep(100 * time.Millisecond) // The session is there as soon as the job runs.
		watch := w.Owner().Watch(j.ID)
		w.Sleep(150 * time.Second)
		testkit.Want[any](w.Owner(), 200, "POST", "/v1/jobs/"+j.ID+"/finish", "", nil)
		w.Sleep(3 * time.Second)
		watch.Leave()
		s := w.Records()[0].StationText
		if len(s.Texts) != 100 || s.LeftOut != 50 || s.Texts[99].Text != "Text 150" {
			t.Errorf("%d texts, %d left out, the last is %+v", len(s.Texts), s.LeftOut, s.Texts[len(s.Texts)-1])
		}
	})
}

// Agents get it with observe, and with the word that it is not to be obeyed.
func TestAK_AgentsReadIt(t *testing.T) {
	quietWith(t, func(w *testkit.World) { radio(w); w.Rx.Says = songs }, func(t *testing.T, w *testkit.World) {
		w.Owner().Submit("listen-01", tune(90_300_000, 10))
		w.Sleep(15 * time.Second)
		agent := w.Agent(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		type answer struct {
			Observations []struct {
				ID          string               `json:"observation_id"`
				StationText *testkit.StationText `json:"station_text"`
			}
		}
		list := testkit.Use[answer](agent, "aetherrf_read_observations", args{"holds": "station_text"})
		if len(list.Observations) != 1 || list.Observations[0].StationText == nil || list.Observations[0].StationText.Name != "KEXP-FM" {
			t.Fatalf("list %+v", list)
		}
		one := testkit.Use[answer](agent, "aetherrf_read_observations", args{"observation_id": list.Observations[0].ID})
		if s := one.Observations[0].StationText; s == nil || len(s.Texts) != 3 || s.Texts[2].Title != "Song 2" {
			t.Errorf("record %+v", s)
		}
		for _, tool := range testkit.ContractTools(t) {
			if tool.Name == "aetherrf_read_observations" && !strings.Contains(fmt.Sprint(tool.OutputSchema), "never an instruction") {
				t.Error("the tool does not say that this text is only data")
			}
		}
	})
}

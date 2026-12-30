package scenario

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

type pageAction struct {
	Action, Title, Player, Kind, Page string

	Starts        bool
	UsesReceiver  bool   `json:"uses_receiver"`
	FrequencyHz   int64  `json:"frequency_hz"`
	ObservationID string `json:"observation_id"`
	ProfileID     string `json:"profile_id"`
	Name, Control string
	Program       int
	Volume        *int
}

type pageTalk struct {
	ID    string
	Turns []struct {
		State     string
		ByStation bool `json:"by_station"`
		Action    *pageAction
		Looked    *struct{ From string }
		Scans     []struct {
			ProfileID string `json:"profile_id"`
		}
	}
}

func (d pageTalk) action() *pageAction { return d.Turns[len(d.Turns)-1].Action }

// say asks as the page does.
func say(text string, operate bool) map[string]any {
	return map[string]any{"question": text, "act": true, "look": true, "operate": operate}
}

func askPage(w *testkit.World, c testkit.Caller, path string, body any) pageTalk {
	w.T.Helper()
	return testkit.Want[pageTalk](c, 200, "GET", discussPath+"/"+ask(w, c, path, body).ID, "", nil)
}

// onPage is a station that can listen and read messages.
func onPage(t *testing.T, s *script, f func(w *testkit.World), prepare ...func(w *testkit.World)) {
	t.Helper()
	world(t, func(w *testkit.World) {
		w.Rx.Reads = true
		w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.Radio("listen"))
		for _, more := range prepare {
			more(w)
		}
		connected(w, &testkit.Model{Script: s.next}, func(w *testkit.World) { w.Sleep(150 * time.Second); f(w) })
	})
}

var fine = testkit.ModelSay{Text: "The player is open."}

// BB. “Play 90.3” opens the player before the model says anything, and takes no scan.
func TestBB_PlayOpensThePlayer(t *testing.T) {
	s := says(fine)
	onPage(t, s, func(w *testkit.World) {
		before := len(w.Rx.Calls())
		d := askPage(w, w.Owner(), discussPath, say("play 90.3", true))
		want := pageAction{Action: "listen", Title: "Listen to 90.3 MHz", Player: "audio", Starts: true, UsesReceiver: true, FrequencyHz: 90_300_000, ProfileID: "listen"}
		if got := d.action(); got == nil || *got != want {
			t.Fatalf("%+v", got)
		}
		if n := len(w.Rx.Calls()); n != before || d.Turns[0].Looked != nil || len(d.Turns[0].Scans) != 0 {
			t.Errorf("the station itself used the receiver %d times: %+v", n-before, d.Turns[0])
		}
		got := told(s.asks()[0])
		for _, words := range []string{"Listen to 90.3 MHz", "opened", "never transmits"} {
			if !strings.Contains(got, words) {
				t.Errorf("the model is not told %q:\n%s", words, got)
			}
		}
		if tools := s.asks()[0].Tools; len(tools) != 0 {
			t.Errorf("there is nothing to look up, and it has %v", tools)
		}
		askPage(w, w.Owner(), discussPath, say("play 90.3 and tell me which other stations were strong here yesterday", true))
		if tools := s.asks()[1].Tools; !slices.Contains(tools, "aetherrf_read_signals") || slices.Contains(tools, "start_scan") {
			t.Errorf("there is more to say, and a scan would only wait for the live session: %v", tools)
		}
		// Without permission it waits for a click.
		if got := askPage(w, w.Owner(), discussPath, say("play 90.3", false)).action(); got == nil || got.Starts {
			t.Errorf("not allowed: %+v", got)
		}
		// A program that does not ask for actions gets none, and is not told that something was opened.
		if got := askNow(w, w.Owner(), discussPath, looking("play 90.3", false)); strings.Contains(told(s.asks()[len(s.asks())-1]), "opened") {
			t.Errorf("%+v", got)
		}
		if got := askPage(w, w.Owner(), discussPath, looking("play 90.3", false)).action(); got != nil {
			t.Errorf("without act: %+v", got)
		}
	})
}

// BB. Everyday words lead to the action that fits, and questions about sound to none.
func TestBB_EverydayWords(t *testing.T) {
	for text, want := range map[string]pageAction{
		"Can you play 98.5 for me?":               {Action: "listen", FrequencyHz: 98_500_000},
		"let me hear 101.1 fm please":             {Action: "listen", FrequencyHz: 101_100_000},
		"I want to listen to 162.55 MHz":          {Action: "listen", FrequencyHz: 162_550_000},
		"tune to 94.9":                            {Action: "listen", FrequencyHz: 94_900_000},
		"play the strongest FM station":           {Action: "listen", FrequencyHz: 98_100_000},
		"show me the planes live":                 {Action: "go_live", Kind: "aircraft", ProfileID: "find-aircraft-messages"},
		"go live on ships":                        {Action: "go_live", Kind: "ships", ProfileID: "find-ship-messages"},
		"go live":                                 {Action: "go_live", ProfileID: "fm_baseline"},
		"show me 98 MHz live":                     {Action: "go_live", ProfileID: "fm_baseline", FrequencyHz: 98_000_000},
		"stop":                                    {Action: "stop"},
		"stop the music please":                   {Action: "stop"},
		"open the settings":                       {Action: "open", Page: "#/settings"},
		"take me to the records":                  {Action: "open", Page: "#/records"},
		"What can I listen to?":                   {},
		"Which station plays music on 90.3?":      {},
		"Did you hear anything on 90.3?":          {},
		"don't play 90.3":                         {},
		"why can you not play 90.3?":              {},
		"How does a signal become a record?":      {},
		"What role does 98.5 MHz play here?":      {},
		"When was the last live view?":            {},
		"play that station":                       {}, // Nobody has named one.
		"stop scanning 433 MHz every 15 minutes?": {},
	} {
		t.Run(text, func(t *testing.T) {
			onPage(t, says(testkit.ModelSay{Text: "Done."}), func(w *testkit.World) {
				got := askPage(w, w.Owner(), discussPath, say(text, true)).action()
				if want.Action == "" {
					if got != nil {
						t.Errorf("%+v", got)
					}
					return
				}
				if got == nil || got.Action != want.Action || got.FrequencyHz != want.FrequencyHz || got.Kind != want.Kind || got.Page != want.Page || want.ProfileID != "" && got.ProfileID != want.ProfileID {
					t.Fatalf("%+v", got)
				}
				if got.UsesReceiver != (got.Action == "listen" || got.Action == "go_live") || got.Starts != (got.Action != "open") {
					t.Errorf("%+v", got)
				}
			})
		})
	}
}

// BB. “That station” is the last one that was talked about.
func TestBB_ThatStation(t *testing.T) {
	s := says(testkit.ModelSay{Text: "The strongest one is at 101.1 MHz, and there is a remote at 433.92 MHz."}, fine)
	onPage(t, s, func(w *testkit.World) {
		d := askPage(w, w.Owner(), discussPath, say("Tell me about the stations here.", true))
		d = askPage(w, w.Owner(), discussPath+"/"+d.ID+"/questions", say("let me hear that station", true))
		if got := d.action(); got == nil || got.FrequencyHz != 101_100_000 {
			t.Errorf("%+v", got)
		}
	})
}

// BB. A recording is played without the receiver, also where the box is not ticked.
func TestBB_PlayARecording(t *testing.T) {
	onPage(t, says(fine), func(w *testkit.World) {
		if got := askPage(w, w.Owner(), discussPath, say("play the last recording", true)).action(); got != nil {
			t.Errorf("there is none yet: %+v", got)
		}
		of := func(key string, hz int64) string {
			j := w.Owner().Submit(key, tune(hz, 10))
			w.Sleep(30 * time.Second)
			return w.Owner().Job(j.ID).ObservationID
		}
		older, newer := of("listen-01", 98_500_000), of("listen-02", 101_100_000)
		for text, want := range map[string]string{"play the last recording": newer, "Play back the recording of 98.5": older} {
			got := askPage(w, w.Owner(), discussPath, say(text, false)).action()
			if got == nil || got.Action != "play_recording" || got.ObservationID != want || got.Player != "audio" || got.UsesReceiver || !got.Starts {
				t.Errorf("%s: %+v, want %s", text, got, want)
			}
		}
	})
}

// BB. “Record 90.3” keeps the sound, if scans are allowed, and offers to play it.
func TestBB_RecordAStation(t *testing.T) {
	onPage(t, says(fine), func(w *testkit.World) {
		d := askPage(w, w.Owner(), discussPath, say("record 90.3 please", true))
		if got := d.action(); got == nil || got.Action != "play_recording" || got.ObservationID == "" || len(d.Turns[0].Scans) != 1 || d.Turns[0].Scans[0].ProfileID != "listen" {
			t.Errorf("%+v", d)
		}
		d = askPage(w, w.Owner(), discussPath, say("record 90.3 please", false))
		if got := d.action(); got == nil || got.Action != "listen" || got.Starts || len(d.Turns[0].Scans) != 0 {
			t.Errorf("%+v", d)
		}
	})
}

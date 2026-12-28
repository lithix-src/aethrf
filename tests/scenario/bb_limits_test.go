package scenario

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// BB. What cannot be done opens nothing, and the model gets the reason that is true now.
func TestBB_NothingOpensThatCannot(t *testing.T) {
	s := says(testkit.ModelSay{Text: "That is not possible."})
	onPage(t, s, func(w *testkit.World) {
		refused := func(c testkit.Caller, text, why string) {
			t.Helper()
			if got := askPage(w, c, discussPath, say(text, false)).action(); got != nil {
				t.Errorf("%s: %+v", text, got)
			}
			if got := told(s.asks()[len(s.asks())-1]); !strings.Contains(got, why) {
				t.Errorf("%s: the model is not told %q:\n%s", text, why, got)
			}
		}
		refused(w.Owner(), "play 121.5 MHz", "Calls between people")
		refused(w.Owner(), "listen to 880 AM", "The station can")
		ann := w.As(w.Enroll("ann", "standalone", []string{"observe", "discuss"}, nil).Secret)
		refused(ann, "play 90.3", "login may not")
		w.Owner().Call("POST", "/v1/admin/emergency-stop", "", nil)
		refused(w.Owner(), "play 90.3", "emergency stop")
	})
	world(t, func(w *testkit.World) {
		w.Rx.Deaf = true
		connected(w, &testkit.Model{Script: s.next}, func(w *testkit.World) {
			w.Sleep(time.Minute)
			if got := askPage(w, w.Owner(), discussPath, say("play 90.3", true)).action(); got != nil {
				t.Errorf("%+v", got)
			}
			if got := told(s.asks()[len(s.asks())-1]); !strings.Contains(got, "no program for listening") {
				t.Errorf("%s", got)
			}
		})
	})
}

// BB. The model does what the words did not say plainly enough. It gets no new right by that.
func TestBB_TheModelActs(t *testing.T) {
	act := func(arguments string) testkit.ModelSay { return uses("do_on_page", arguments) }
	for arguments, want := range map[string]pageAction{
		`{"action":"listen","frequency_mhz":90.3}`:                          {Action: "listen", FrequencyHz: 90_300_000, Starts: true},
		`{"action":"listen","frequency_mhz":90300000}`:                      {Action: "listen", FrequencyHz: 90_300_000, Starts: true},
		`{"action":"go_live","kind":"devices"}`:                             {Action: "go_live", Kind: "devices", Starts: true},
		`{"action":"open","page":"history"}`:                                {Action: "open", Page: "#/history"},
		`{"action":"listen","frequency_mhz":121.5}`:                         {},
		`{"action":"listen"}`:                                               {},
		`{"action":"transmit","frequency_mhz":90.3}`:                        {},
		`{"action":"open","page":"https://example.com"}`:                    {},
		`{"action":"play_recording","observation_id":"obs_does_not_exist"}`: {},
	} {
		s := says(act(arguments), act(`{"action":"listen","frequency_mhz":101.1}`), testkit.ModelSay{Text: "Done."})
		t.Run(arguments, func(t *testing.T) {
			onPage(t, s, func(w *testkit.World) {
				got := askPage(w, w.Owner(), discussPath, say("Could we get some music going?", true)).action()
				if want.Action == "" { // The model was told why, and tried another one.
					want = pageAction{Action: "listen", FrequencyHz: 101_100_000, Starts: true}
				}
				if got == nil || got.Action != want.Action || got.FrequencyHz != want.FrequencyHz || got.Kind != want.Kind || got.Page != want.Page || got.Starts != want.Starts {
					t.Errorf("%+v", got)
				}
			})
		})
	}
}

// BB. What the station can do is told as it is now, for this login.
func TestBB_TheListIsTheStations(t *testing.T) {
	s := says(testkit.ModelSay{Text: "Many things."})
	onPage(t, s, func(w *testkit.World) {
		list := func(c testkit.Caller, body any) string {
			t.Helper()
			ask(w, c, discussPath, body)
			_, after, ok := strings.Cut(s.asks()[len(s.asks())-1].Messages[0].Content, "What this station can do now")
			if !ok {
				t.Fatal("there is no list in the rules")
			}
			return after
		}
		all := list(w.Owner(), say("what can you do?", true))
		for _, words := range []string{"FM radio", "87.5 to 108 MHz", "162.4 to 162.55 MHz", "aircraft", "1090 MHz", "ships", "433.92", "map", "waterfall", "never transmits", "schedules"} {
			if !strings.Contains(all, words) {
				t.Errorf("the list does not say %q:\n%s", words, all)
			}
		}
		if len(all) > 3000 {
			t.Errorf("%d characters are too many for a small model", len(all))
		}
		ann := w.As(w.Enroll("ann", "standalone", []string{"observe", "discuss"}, nil).Secret)
		if got := list(ann, say("what can you do?", false)); !strings.Contains(got, "login may not") {
			t.Errorf("%s", got)
		}
		w.Owner().Call("POST", "/v1/admin/emergency-stop", "", nil)
		if got := list(w.Owner(), say("what can you do?", true)); !strings.Contains(got, "emergency stop") {
			t.Errorf("%s", got)
		}
		testkit.Want[testkit.Problem](w.Owner(), http.StatusBadRequest, "POST", discussPath, "", map[string]any{"question": "play", "act": "yes"})
	})
	world(t, func(w *testkit.World) { // Only levels.
		w.Rx.Deaf = true
		connected(w, &testkit.Model{Script: s.next}, func(w *testkit.World) {
			ask(w, w.Owner(), discussPath, say("what can you do?", true))
			got := s.asks()[len(s.asks())-1].Messages[0].Content
			if !strings.Contains(got, "no program for listening") || !strings.Contains(got, "no program for reading") {
				t.Errorf("%s", got)
			}
		})
	})
}

// BB. A login of its own needs live, and sees its own recipe for listening.
func TestBB_AnotherLogin(t *testing.T) {
	onPage(t, says(fine), func(w *testkit.World) {
		bob := w.As(w.Enroll("bob", "standalone", []string{"observe", "discuss", "submit", "live"}, []string{"listen"}).Secret)
		if got := askPage(w, bob, discussPath, say("play 90.3", true)).action(); got == nil || !got.Starts || got.ProfileID != "listen" {
			t.Errorf("%+v", got)
		}
		if got := askPage(w, bob, discussPath, say("show me the planes live", true)).action(); got != nil {
			t.Errorf("not among the recipes: %+v", got)
		}
	})
}

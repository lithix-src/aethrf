package scenario

import (
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

func onScreen(t *testing.T, s *script, f func(w *testkit.World)) {
	t.Helper()
	onPage(t, s, func(w *testkit.World) { f(w) }, func(w *testkit.World) {
		w.Rx.Shows = true
		w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.Watch("watch"))
	})
}

// BB. Television opens in the player for video, by the number of the channel or by its frequency.
func TestBB_WatchAChannel(t *testing.T) {
	s := says(fine)
	onScreen(t, s, func(w *testkit.World) {
		want := pageAction{Action: "listen", Title: "Watch television channel 25", Player: "video", Starts: true, UsesReceiver: true, FrequencyHz: 539_000_000, ProfileID: "watch"}
		for _, text := range []string{"watch channel 25", "Can you put on TV channel 25 please?", "show me channel 25 live", "watch 541 MHz"} {
			if got := askPage(w, w.Owner(), discussPath, say(text, true)).action(); got == nil || *got != want {
				t.Errorf("%s: %+v", text, got)
			}
		}
		if got := told(s.asks()[0]); !strings.Contains(got, "television channel 25 is playing live") {
			t.Errorf("%s", got)
		}
		list := s.asks()[0].Messages[0].Content
		if !strings.Contains(list, "television channels 2 to 36") || strings.Contains(list, "no pictures of television") {
			t.Errorf("%s", list)
		}
		for text, why := range map[string]string{"watch channel 9.1": "Find", "watch channel 52": "2 to 36", "watch tv": "on record"} {
			if got := askPage(w, w.Owner(), discussPath, say(text, true)).action(); got != nil {
				t.Errorf("%s: %+v", text, got)
			}
			if got := told(s.asks()[len(s.asks())-1]); !strings.Contains(got, why) {
				t.Errorf("%s: the model is not told %q:\n%s", text, why, got)
			}
		}
		for _, text := range []string{"play channel 16", "show me the television band", "What is on channel 25?"} {
			if got := askPage(w, w.Owner(), discussPath, say(text, true)).action(); got != nil && got.Player != "" {
				t.Errorf("%s: %+v", text, got)
			}
		}
	})
}

// BB. The last recording is the newest one, whatever it holds, and each opens in its own player.
func TestBB_PlayRecordedTelevision(t *testing.T) {
	onScreen(t, says(fine), func(w *testkit.World) {
		play := func(text string) pageAction {
			t.Helper()
			got := askPage(w, w.Owner(), discussPath, say(text, true)).action()
			if got == nil {
				t.Fatalf("%s: nothing", text)
			}
			return *got
		}
		d := askPage(w, w.Owner(), discussPath, say("record channel 25", true))
		tv := d.action()
		if tv == nil || tv.Action != "play_recording" || tv.Player != "video" || tv.ObservationID == "" || len(d.Turns[0].Scans) != 1 || d.Turns[0].Scans[0].ProfileID != "watch" {
			t.Fatalf("%+v", d)
		}
		if got := play("play the last recording"); got.Player != "video" || got.ObservationID != tv.ObservationID {
			t.Errorf("%+v", got)
		}
		j := w.Owner().Submit("listen-01", tune(98_500_000, 10))
		w.Sleep(30 * time.Second)
		if got := play("play the last recording"); got.Player != "audio" || got.ObservationID != w.Owner().Job(j.ID).ObservationID {
			t.Errorf("%+v", got)
		}
		if got := play("play the last television recording"); got.Player != "video" || got.ObservationID != tv.ObservationID {
			t.Errorf("%+v", got)
		}
	})
}

// BB. Without the program, the permission or a fitting radio it says what is missing.
func TestBB_NoTelevision(t *testing.T) {
	s := says(fine)
	onPage(t, s, func(w *testkit.World) { // Its radio cannot take in a whole channel.
		if got := askPage(w, w.Owner(), discussPath, say("watch channel 25", true)).action(); got != nil {
			t.Errorf("%+v", got)
		}
		if got := told(s.asks()[0]); !strings.Contains(got, "takes a HackRF") {
			t.Errorf("%s", got)
		}
	})
}

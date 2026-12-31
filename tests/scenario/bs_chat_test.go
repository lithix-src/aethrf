package scenario

import (
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// BS. Asked in the chat, the page gets an action for it. The station itself starts nothing.
func TestBS_AskedInTheChat(t *testing.T) {
	s := says(testkit.ModelSay{Text: "The model was asked."})
	onPage(t, s, func(w *testkit.World) {
		before := len(w.Rx.Calls())
		for _, text := range []string{
			"refresh", "Refresh everything, please", "refresh the signals here", "refresh what arrives here", "refresh the signals available",
			"look again at everything", "look at everything again", "check everything again", "can you refresh all channels?", "Maxwell, refresh",
		} {
			d := askPage(w, w.Owner(), discussPath, say(text, true))
			want := pageAction{Action: "refresh", Title: "Look again at everything", Starts: true, UsesReceiver: true}
			if got := d.action(); got == nil || *got != want {
				t.Errorf("%s: %+v", text, got)
			}
			if !d.Turns[0].ByStation || d.Turns[0].Looked != nil || len(d.Turns[0].Scans) != 0 {
				t.Errorf("%s: %+v", text, d.Turns[0])
			}
		}
		if n := len(s.asks()); n != 0 {
			t.Errorf("the model was asked %d times", n)
		}
		if n := len(w.Rx.Calls()); n != before {
			t.Error("the station looked before the page asked for it")
		}
		// Without permission to start things it waits for a click.
		if got := askPage(w, w.Owner(), discussPath, say("refresh", false)).action(); got == nil || got.Action != "refresh" || got.Starts {
			t.Errorf("%+v", got)
		}
		for _, text := range []string{"refresh the page", "refresh the dashboard", "don't refresh", "is it time to refresh?", "refresh my memory", "how old is the last refresh?"} {
			if got := askPage(w, w.Owner(), discussPath, say(text, false)).action(); got != nil {
				t.Errorf("%s: %+v", text, got)
			}
		}
		if got := askPage(w, w.Owner(), discussPath, say("stop the refresh", true)).action(); got == nil || got.Action != "stop" {
			t.Errorf("%+v", got)
		}
	})
}

// BS. The model can do it too, and nobody gets it whose login could not start it.
func TestBS_WhoMayAskForIt(t *testing.T) {
	s := says(
		testkit.ModelSay{Uses: []testkit.ModelUse{{Tool: "do_on_page", Arguments: `{"action":"refresh"}`}}}, testkit.ModelSay{Text: "The station looks again."},
		testkit.ModelSay{Text: "It is not possible."},
	)
	onPage(t, s, func(w *testkit.World) {
		if got := askPage(w, w.Owner(), discussPath, say("we have a new antenna, so bring all of the lists up to date", true)).action(); got == nil || got.Action != "refresh" {
			t.Fatalf("%+v", got)
		}
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe", "discuss"}, nil).Secret)
		if got := askPage(w, reader, discussPath, say("refresh", false)).action(); got != nil {
			t.Errorf("%+v", got)
		}
		narrow := w.As(w.Enroll("narrow", "standalone", []string{"observe", "discuss", "submit"}, []string{"listen"}).Secret)
		if got := askPage(w, narrow, discussPath, say("refresh", true)).action(); got != nil {
			t.Errorf("%+v", got)
		}
		finder := w.As(w.Enroll("finder", "standalone", []string{"observe", "discuss", "submit"}, []string{"finder"}).Secret)
		if got := askPage(w, finder, discussPath, say("refresh", true)).action(); got == nil || !got.Starts { // It takes no live.
			t.Errorf("%+v", got)
		}
		testkit.Want[any](w.Owner(), 200, "POST", "/v1/admin/emergency-stop", "", nil)
		if got := askPage(w, w.Owner(), discussPath, say("refresh", true)).action(); got != nil {
			t.Errorf("%+v", got)
		}
		last := s.asks()[len(s.asks())-1]
		if !strings.Contains(told(last), "emergency stop") {
			t.Error("the model does not know why")
		}
	})
}

package scenario

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// knowing is a station whose owner gave names to some channels.
func knowing(t *testing.T, s *script, f func(w *testkit.World)) {
	t.Helper()
	onScreen(t, s, func(w *testkit.World) {
		for hz, name := range map[int64]string{88_500_000: "KQED", 91_700_000: "KALW", 98_500_000: "K-Rock 98", 569_000_000: "KQED TV", 162_400_000: "Coast weather"} {
			w.Owner().Call("PUT", fmt.Sprintf("/v1/admin/channels/%d", hz), "", map[string]any{"name": name})
		}
		f(w)
	})
}

// BQ. A station opens by the name that the list of channels has for it, whatever the words around it are.
func TestBQ_AStationByItsName(t *testing.T) {
	s := says(fine)
	knowing(t, s, func(w *testkit.World) {
		for text, want := range map[string]pageAction{
			"connect us to target station KALW":       {Player: "audio", FrequencyHz: 91_700_000, Name: "KALW"},
			"Connect me to K A L W, please":           {Player: "audio", FrequencyHz: 91_700_000, Name: "KALW"},
			"play KALW":                               {Player: "audio", FrequencyHz: 91_700_000, Name: "KALW"},
			"tune us in to k-rock":                    {Player: "audio", FrequencyHz: 98_500_000, Name: "K-Rock 98"},
			"can you put on the station KALW for me?": {Player: "audio", FrequencyHz: 91_700_000, Name: "KALW"},
			"watch KQED":                              {Player: "video", FrequencyHz: 569_000_000, Name: "KQED TV"},
			"listen to KQED":                          {Player: "audio", FrequencyHz: 88_500_000, Name: "KQED"},
			"connect us to coast weather":             {Player: "audio", FrequencyHz: 162_400_000, Name: "Coast weather"},
			"connect us to 101.1":                     {Player: "audio", FrequencyHz: 101_100_000},
			"connect to 91.7 FM":                      {Player: "audio", FrequencyHz: 91_700_000, Name: "KALW"},
			"connect us to channel 30":                {Player: "video", FrequencyHz: 569_000_000, Name: "KQED TV"},
			"connect us to TV channel 25":             {Player: "video", FrequencyHz: 539_000_000},
			"play weather channel 2":                  {Player: "audio", FrequencyHz: 162_400_000, Name: "Coast weather"},
		} {
			got := askPage(w, w.Owner(), discussPath, say(text, true)).action()
			if got == nil || got.Action != "listen" || got.Player != want.Player || got.FrequencyHz != want.FrequencyHz || got.Name != want.Name || !got.Starts {
				t.Errorf("%s: %+v", text, got)
			}
			w.Sleep(time.Minute)
		}
		if got := askPage(w, w.Owner(), discussPath, say("play KALW", true)).action(); got.Title != "Listen to KALW, 91.7 MHz" {
			t.Errorf("%q", got.Title)
		}
	})
}

// BQ. A name that fits several stations or none opens nothing, and nothing private opens by any name.
func TestBQ_NothingIsGuessed(t *testing.T) {
	s := says(testkit.ModelSay{Text: "Which one do you mean?"})
	knowing(t, s, func(w *testkit.World) {
		for text, why := range map[string][]string{
			"connect us to KQED":              {"KQED, 88.5 MHz", "KQED TV, television channel 30"},
			"connect us to station WXYZ":      {"WXYZ", "KALW, 91.7 MHz"},
			"connect us to 121.5":             {"cannot be played"},
			"connect us to marine channel 16": {"Nothing was opened"},
			"connect us to station 9.1":       {"9.1"},
		} {
			if got := askPage(w, w.Owner(), discussPath, say(text, true)).action(); got != nil {
				t.Errorf("%s: %+v", text, got)
			}
			got := told(s.asks()[len(s.asks())-1])
			for _, words := range why {
				if !strings.Contains(got, words) {
					t.Errorf("%s: the model is not told %q:\n%s", text, words, got)
				}
			}
			w.Sleep(time.Minute)
		}
		// Words that are no name of a station stay with the model.
		for _, text := range []string{"play a game with me", "how do I connect us to KALW?", "don't connect us to KALW", "connect the dots between these records"} {
			if got := askPage(w, w.Owner(), discussPath, say(text, true)).action(); got != nil {
				t.Errorf("%s: %+v", text, got)
			}
			w.Sleep(time.Minute)
		}
	})
}

// BQ. A television shows a number that is not the one on the air. The station knows it once it received the channel.
func TestBQ_TheNumberOnATelevision(t *testing.T) {
	onScreen(t, says(fine), func(w *testkit.World) {
		w.Owner().Submit("watch-0001", testkit.Scan{ProfileID: "watch", StartWithin: 60, Tune: &profile.Tune{FrequencyHz: 539_000_000, Seconds: 20}})
		w.Sleep(time.Minute)
		programs := channelsNow(w, "?type=tv_broadcast").Kinds[0].Channels[0].Programs
		if len(programs) < 2 {
			t.Fatalf("%+v", programs)
		}
		second := programs[1]
		for _, text := range []string{"watch channel " + second.Channel, "connect us to station " + second.Channel, "watch " + second.Name} {
			got := askPage(w, w.Owner(), discussPath, say(text, true)).action()
			if got == nil || got.FrequencyHz != 539_000_000 || got.Program != second.Number || got.Player != "video" {
				t.Errorf("%s: %+v, want %+v", text, got, second)
			}
			w.Sleep(time.Minute)
		}
	})
}

// BQ. The model finds a station by its name too, and gets the same answers.
func TestBQ_TheModelNamesAStation(t *testing.T) {
	s := says(uses("do_on_page", `{"action":"listen","station":"KALW"}`), fine)
	knowing(t, s, func(w *testkit.World) {
		got := askPage(w, w.Owner(), discussPath, say("Something with local news would be nice.", true)).action()
		if got == nil || got.FrequencyHz != 91_700_000 || got.Name != "KALW" {
			t.Errorf("%+v", got)
		}
	})
}

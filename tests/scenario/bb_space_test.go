package scenario

import (
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// BB. Pictures from the space station open live, on the frequency that it uses now or the one that was named.
func TestBB_PicturesFromSpace(t *testing.T) {
	s := says(fine)
	onPage(t, s, func(w *testkit.World) {
		for text, recipe := range map[string]string{
			"look for pictures from the space station":              pictures437,
			"show me the pictures of the ISS live":                  pictures437,
			"Can you look for space station pictures on 145.8 MHz?": pictures145,
		} {
			got := askPage(w, w.Owner(), discussPath, say(text, true)).action()
			if got == nil || got.Action != "go_live" || got.Kind != "pictures" || got.ProfileID != recipe || !got.Starts || !got.UsesReceiver {
				t.Errorf("%s: %+v", text, got)
			}
		}
		list := s.asks()[0].Messages[0].Content
		if !strings.Contains(list, "437.55 and 145.8 MHz") || !strings.Contains(list, "announced days") {
			t.Errorf("%s", list)
		}
		for _, text := range []string{"play the voices of the space station on 145.8 MHz", "What is the space station?"} {
			if got := askPage(w, w.Owner(), discussPath, say(text, true)).action(); got != nil {
				t.Errorf("%s: %+v", text, got)
			}
		}
	}, func(w *testkit.World) { w.Rx.Space = true })
	onPage(t, s, func(w *testkit.World) { // Its radio cannot.
		if got := askPage(w, w.Owner(), discussPath, say("look for pictures from the space station", true)).action(); got != nil {
			t.Errorf("%+v", got)
		}
		if got := told(s.asks()[len(s.asks())-1]); !strings.Contains(got, "takes a HackRF") {
			t.Errorf("%s", got)
		}
	})
}

package scenario

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// BD. Without a picture there is a reason, and with one there is none.
func TestBD_WhyThereIsNoPicture(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Start()
		defer w.Stop()
		for i, one := range []struct {
			hz      int64
			program int
			want    string
		}{{539_000_000, 0, ""}, {473_000_000, 0, "no_station"}, {539_000_000, 5, "not_shown"}} {
			j := w.Owner().Submit("watch-000"+string(rune('1'+i)), watch(one.hz, 5, one.program))
			w.Sleep(10 * time.Second)
			o := testkit.Get[testkit.Record](w, "/v1/observations/"+w.Owner().Job(j.ID).ObservationID, nil)
			if o.Television == nil || o.Television.Missing != one.want {
				t.Errorf("%d: television %+v, want %q", one.hz, o.Television, one.want)
			}
		}
	})
}

// BD. A link to pictures says what this station lacks, and not that the frequency is wrong.
func TestBD_AStationThatCannotSaysWhatItTakes(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		for hz, visual := range map[string]string{"437550000": "pictures", "539000000": "video"} {
			code, body := w.Owner().Call("GET", "/v1/visuals?"+url.Values{"visual": {visual}, "frequency_hz": {hz}}.Encode(), "", nil)
			if said := string(body); code != 400 || strings.Contains(said, "does not fit") || !strings.Contains(said, "No radio of this station") || !strings.Contains(said, "HackRF") {
				t.Errorf("%s: %d %s", visual, code, said)
			}
		}
	})
}

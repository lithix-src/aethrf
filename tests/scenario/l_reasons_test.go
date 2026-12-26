package scenario

import (
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// Someone who wants to hear a signal learns whether that is possible, and if not, why.
func TestL_EveryTypeSaysWhetherItCanBePlayed(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Start()
		defer w.Stop()
		p := testkit.Get[struct {
			Types []struct{ Type, Output, Sound string }
		}](w, "/v1/bands", nil)
		reasons := map[string]string{
			"fm_broadcast": "can play it", "weather_radio": "can play it",
			"shortwave_broadcast": "cannot play it yet", "time_signal": "cannot play it yet",
			"two_way_radio": "never", "mobile_phone": "encrypted", "aircraft_position": "no sound", "unknown": "not known",
		}
		for _, k := range p.Types {
			if (k.Output == "audio") != strings.Contains(k.Sound, "can play it") || !strings.HasSuffix(k.Sound, ".") {
				t.Errorf("%s has output %s and says %q", k.Type, k.Output, k.Sound)
			}
			if want := reasons[k.Type]; !strings.Contains(k.Sound, want) {
				t.Errorf("%s says %q, want %q", k.Type, k.Sound, want)
			}
		}
	})
}

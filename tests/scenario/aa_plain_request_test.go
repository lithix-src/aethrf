package scenario

import (
	"slices"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// AA. Someone who asks for a scan and allowed it gets one, also if the model first says that it
// may not, or first looks around until it may look nothing up any more.
func TestAA_APlainRequestToScan(t *testing.T) {
	around := []testkit.ModelSay{}
	for range 3 {
		look := testkit.ModelUse{Tool: "aetherrf_read_library", Arguments: `{"query":"weather"}`}
		around = append(around, testkit.ModelSay{Uses: []testkit.ModelUse{look, look, look, look}})
	}
	for name, first := range map[string][]testkit.ModelSay{
		"at once":              {},
		"claims a restriction": {{Text: "No new scans can be started due to current restrictions."}},
		"looks around":         around,
	} {
		t.Run(name, func(t *testing.T) {
			s := says(append(slices.Clone(first), uses("start_scan", lookAgain), testkit.ModelSay{Text: "I looked again."})...)
			discussing(t, s, func(w *testkit.World) {
				d := operatedOn(w.Owner(), ask(w, w.Owner(), discussPath, allowed("try again with active scanning")).ID)
				if a := d.Turns[0]; a.State != "answered" || a.Parts[0].Text != "I looked again." || len(a.Scans) != 1 || len(scans(w)) != 1 {
					t.Errorf("%+v", a)
				}
				rules := s.asks()[0].Messages[0].Content
				if !strings.Contains(rules, "You may scan now") {
					t.Errorf("rules %s", rules)
				}
			})
		})
	}
}

// AA. It is reminded once, and only about a scan that was asked for and allowed.
func TestAA_ReminderOfAScan(t *testing.T) {
	for name, c := range map[string]struct {
		body map[string]any
		asks int
	}{
		"asked and allowed": {allowed("Scan the band, please"), 2},
		"not asked":         {allowed("What was heard?"), 1},
		"not allowed":       {question("Scan the band, please", nil), 1},
	} {
		t.Run(name, func(t *testing.T) {
			s := says(testkit.ModelSay{Text: "Nothing new."})
			discussing(t, s, func(w *testkit.World) {
				d := ask(w, w.Owner(), discussPath, c.body)
				if n := len(s.asks()); n != c.asks || d.State != "answered" || len(scans(w)) != 0 {
					t.Errorf("asked %d times, want %d, %+v", n, c.asks, d.last())
				}
			})
		})
	}
}

// AA. No source says that scanning is not allowed to someone who may scan.
func TestAA_SourcesDoNotForbidScanning(t *testing.T) {
	s := says(uses("aetherrf_list_profiles", `{}`), testkit.ModelSay{Text: "Done."})
	discussing(t, s, func(w *testkit.World) {
		ask(w, w.Owner(), discussPath, allowed("What can you do?"))
		asks := s.asks()
		got := told(asks[len(asks)-1])
		if !strings.Contains(got, `"usable":true`) || strings.Contains(got, `"usable":false`) || strings.Contains(got, "may_scan_with") {
			t.Errorf("it was told %s", got)
		}
		ann := w.As(w.Enroll("ann", "standalone", []string{"observe", "discuss"}, nil).Secret)
		ask(w, ann, discussPath, question("What can I do?", nil))
	})
}

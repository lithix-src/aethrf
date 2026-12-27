package scenario

import (
	"fmt"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// A shorter limit deletes evidence for good, so no level and no scope reaches it. Neither
// does a longer one, which can fill the disk.
func TestManage_OnlyAnOwnerChangesHowLongRecordsAreKept(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		type policy struct {
			Spectra      int64 `json:"spectra_seconds"`
			Observations int64 `json:"observations_seconds"`
			Events       int64 `json:"events_seconds"`
		}
		const path = "/v1/admin/retention"
		before := testkit.Get[policy](w, path, nil)
		shorter := policy{before.Spectra / 2, before.Observations / 2, before.Events / 2}
		longer := policy{before.Spectra * 2, before.Observations * 2, before.Events * 2}
		for _, kind := range []string{"broker", "standalone"} {
			for _, level := range []string{"read", "operate", "manage", "full"} {
				c := w.As(testkit.Want[testkit.Client](w.Owner(), 201, "POST", "/v1/admin/clients", "",
					map[string]any{"name": fmt.Sprintf("%s-%s", kind, level), "kind": kind, "level": level}).Secret)
				for _, p := range []policy{shorter, longer, before} {
					c.Refused(403, "forbidden", "PUT", path, "", p)
				}
				if level == "manage" || level == "full" { // They still see the limits.
					if got := testkit.Want[policy](c, 200, "GET", path, "", nil); got != before {
						t.Errorf("%s %s reads %+v, want %+v", kind, level, got, before)
					}
				}
			}
		}
		if got := testkit.Get[policy](w, path, nil); got != before || len(w.Events("retention.changed")) != 0 {
			t.Errorf("a refused change left %+v, want %+v", got, before)
		}
		remote := w.Enroll("laptop", "owner", nil, nil)
		if got := testkit.Want[policy](w.As(remote.Secret), 200, "PUT", path, "", shorter); got != shorter {
			t.Errorf("the owner set %+v and got %+v", shorter, got)
		}
		if e := w.Events("retention.changed"); len(e) != 1 || e[0].ClientID != remote.ID {
			t.Errorf("events %+v", e)
		}
	})
}

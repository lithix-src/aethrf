package scenario

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// CC. Only root looks for a phone, only one that lets itself be found, and nobody else learns where it is.
func TestCC_FindIt(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		root, everyday, phone, id := askable(w)
		find := devicesPath + "/" + id + "/find"
		quiet, loud := map[string]any{"ring": false}, map[string]any{"ring": true}
		tells(phone, offering("look", "itself"))
		trust(root, id, true)
		root.Refused(409, "invalid_state", "PUT", find, "", quiet)
		tells(phone, offering("find", "itself"))
		trust(root, id, false)
		root.Refused(409, "invalid_state", "PUT", find, "", quiet)
		trust(root, id, true)
		everyday.Refused(403, "root_needed", "PUT", find, "", quiet)
		everyday.Refused(403, "root_needed", "GET", find, "", nil)

		if got := testkit.Want[phoneSearch](root, 200, "PUT", find, "", quiet); !got.Searching || got.Found != nil || got.Request.State != "waiting" {
			t.Fatalf("%+v", got)
		}
		req := pending(phone)[0]
		if req.Kind != "find" || req.Tap || req.Find.Every != 60 || req.Find.Ring != 0 || req.Until.Sub(w.Now()) < 23*time.Hour {
			t.Errorf("%+v", req)
		}
		if got := answers(phone, req.ID, map[string]any{"state": "cannot", "reason": "try_later"}); !got.Open {
			t.Error("a search ended because the phone gave no place just then")
		}
		if got := answers(phone, req.ID, map[string]any{"state": "cannot", "reason": "location_off"}); !got.Open {
			t.Error("a search ended because the location is off just now")
		}
		w.Sleep(2 * time.Hour) // It came back into a network, and the search still runs.
		root = again(w, everyday)
		answers(phone, req.ID, map[string]any{"state": "taken", "found": exactly(w, map[string]any{"battery_percent": 34})})
		got := testkit.Want[phoneSearch](root, 200, "GET", find, "", nil)
		if got.Found == nil || got.Found.Latitude != 51.4779 || got.Found.Battery != 34 || got.From != "search" {
			t.Fatalf("%+v", got)
		}
		testkit.Want[phoneSearch](root, 200, "PUT", find, "", loud)
		ring := answers(phone, req.ID, map[string]any{"state": "taken", "found": exactly(w, nil)})
		if ring.Request == nil || ring.Request.Find.Ring != 1 || ring.Request.Until.Sub(w.Now()) > 30*time.Minute {
			t.Errorf("%+v", ring.Request)
		}
		phone.Refused(400, "invalid_parameter", "POST", requestsPath+"/"+req.ID, "", map[string]any{"state": "taken", "rang": 2})
		answers(phone, req.ID, map[string]any{"state": "taken", "rang": 1})

		// The exact place is nowhere else.
		for _, path := range []string{"/v1/mesh", "/v1/events", devicesPath, "/v1/logs", "/v1/place", "/v1/device-logins/" + id + "/requests"} {
			if code, body := w.Owner().Call("GET", path, "", nil); code != 200 || strings.Contains(string(body), "51.47") {
				t.Errorf("%s: %d %s", path, code, body)
			}
		}
		w.Sleep(31 * time.Minute)
		phone.Refused(409, "invalid_state", "POST", requestsPath+"/"+req.ID, "", map[string]any{"state": "taken", "found": exactly(w, nil)})
		root = again(w, everyday)
		testkit.Want[any](root, 204, "DELETE", find, "", nil)
		if got := testkit.Want[phoneSearch](root, 200, "GET", find, "", nil); got.Searching || got.Found != nil {
			t.Errorf("%+v", got)
		}
		onDisk(w, "51.47")

		// The person at the phone ends it, and the owner sees that.
		testkit.Want[phoneSearch](root, 200, "PUT", find, "", quiet)
		answers(phone, pending(phone)[0].ID, map[string]any{"state": "refused"})
		if got := testkit.Want[phoneSearch](root, 200, "GET", find, "", nil); got.Searching || got.Request.State != "refused" {
			t.Errorf("%+v", got)
		}
		if n := len(w.Events("client.searched")); n != 4 {
			t.Errorf("%d events", n)
		}
	})
}

// CC. Before its battery is empty, a phone says once where it is. It cannot read that itself.
func TestCC_TheLastPlace(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		root, everyday, phone, id := askable(w)
		find := devicesPath + "/" + id + "/find"
		low := exactly(w, map[string]any{"battery_percent": 9})
		tells(phone, offering("look", "itself"))
		phone.Refused(409, "invalid_state", "PUT", lastPath, "", low)
		tells(phone, offering("find", "itself"))
		phone.Refused(409, "invalid_state", "PUT", lastPath, "", low) // It is not trusted.
		trust(root, id, true)
		phone.Refused(409, "invalid_state", "PUT", lastPath, "", exactly(w, map[string]any{"battery_percent": 11}))
		phone.Refused(400, "invalid_parameter", "PUT", lastPath, "", exactly(w, nil))
		type kept struct {
			Until time.Time `json:"kept_until"`
		}
		first := testkit.Want[kept](phone, 200, "PUT", lastPath, "", low)
		w.Sleep(time.Minute)
		if again := testkit.Want[kept](phone, 200, "PUT", lastPath, "", low); again != first {
			t.Errorf("%v, then %v", first, again)
		}
		phone.Refused(429, "too_many_reports", "PUT", lastPath, "", exactly(w, map[string]any{"battery_percent": 8}))
		phone.Refused(403, "forbidden", "GET", find, "", nil)
		w.Stop()
		w.Start()
		root = again(w, everyday)
		if got := testkit.Want[phoneSearch](root, 200, "GET", find, "", nil); got.Found == nil || got.From != "low_battery" || got.Searching {
			t.Errorf("%+v", got)
		}
		w.Sleep(25 * time.Hour)
		root = again(w, everyday)
		if got := testkit.Want[phoneSearch](root, 200, "GET", find, "", nil); got.Found != nil {
			t.Errorf("%+v after a day", got)
		}
		onDisk(w, "51.47")

		// Without root every login of an owner would see it, so it goes with root.
		testkit.Want[kept](phone, 200, "PUT", lastPath, "", exactly(w, map[string]any{"battery_percent": 9}))
		testkit.Want[any](w.Owner(), 204, "DELETE", rootAdmin, "", nil)
		if got := testkit.Want[phoneSearch](w.Owner(), 200, "GET", find, "", nil); got.Found != nil {
			t.Errorf("%+v without root", got)
		}
		w.Owner().Refused(409, "invalid_state", "PUT", find, "", map[string]any{"ring": false})
		phone.Refused(409, "invalid_state", "PUT", lastPath, "", low)
	})
}

// again unlocks root once more, with a code from the station.
func again(w *testkit.World, everyday testkit.Caller) testkit.Caller {
	return unlock(everyday, byCode(setupCode(w.Owner(), "usual")))
}

// onDisk fails if a text is in a file of the phones.
func onDisk(w *testkit.World, text string) {
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(w.JournalPath()), "phones", "*"))
	for _, f := range files {
		if raw, err := os.ReadFile(f); err != nil || strings.Contains(string(raw), text) {
			w.T.Errorf("%s: %v %s", f, err, raw)
		}
	}
}

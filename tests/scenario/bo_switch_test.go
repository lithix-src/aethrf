package scenario

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

const switchPath = "/v1/admin/voice"

type voiceNow struct {
	State, Detail string
	CanSwitch     *bool `json:"can_switch"`
	Download      *struct {
		Bytes      int64
		TotalBytes int64 `json:"total_bytes"`
		DiskBytes  int64 `json:"disk_bytes"`
		Unpacking  bool
		Failed     bool
	}
}

func turned(on bool) map[string]any { return map[string]any{"on": on} }

// quietly is a station that came with its speech program, and nobody has turned it on.
func quietly(t *testing.T, place *testkit.VoicePlace, f func(w *testkit.World, dir string)) {
	t.Helper()
	dir := t.TempDir()
	world(t, func(w *testkit.World) {
		web := place.Web()
		web.Serve(w.T)
		w.Rx.Reads = true
		w.Speech, w.Cfg.SpeechDir, w.Voices = &testkit.Speech{Hears: "Play 90.3.", Dir: dir}, dir, testkit.VoicePieces()
		connected(w, &testkit.Model{Script: says(fine).next, Web: web}, func(w *testkit.World) { f(w, dir) })
	})
}

func voiceIs(w *testkit.World) voiceNow { return testkit.Get[voiceNow](w, voicePath, nil) }

func exists(parts ...string) bool {
	_, err := os.Stat(filepath.Join(parts...))
	return err == nil
}

// BO. An owner turns speech on with one request, and the station gets what it needs by itself.
func TestBO_TurnedOnWithoutATerminal(t *testing.T) {
	quietly(t, &testkit.VoicePlace{Slow: 5 * time.Second}, func(w *testkit.World, dir string) {
		v := voiceIs(w)
		if v.State != "off" || v.CanSwitch == nil || !*v.CanSwitch || v.Download == nil || v.Download.Bytes != 0 || v.Download.TotalBytes < 1000 || v.Download.DiskBytes < 1000 {
			t.Fatalf("%+v %+v", v, v.Download)
		}
		if n := len(w.Model.Web.Calls()); n != 0 {
			t.Fatalf("it asked the internet %d times before anyone wanted it", n)
		}
		w.Owner().Refused(http.StatusConflict, "invalid_state", "POST", hearPath, "", testkit.Sound(1))

		manager := w.As(w.Enroll("manager", "standalone", testkit.AllScopes, nil).Secret)
		manager.Refused(http.StatusForbidden, "forbidden", "PUT", switchPath, "", turned(true))
		for _, wrong := range []map[string]any{{}, {"on": true, "delete_download": true}, {"on": true, "url": "https://example.com"}} {
			w.Owner().Refused(http.StatusBadRequest, "invalid_parameter", "PUT", switchPath, "", wrong)
		}

		if v := testkit.Want[voiceNow](w.Owner(), 200, "PUT", switchPath, "", turned(true)); v.State != "downloading" || v.Download.Failed {
			t.Fatalf("%+v", v)
		}
		time.Sleep(time.Minute)
		if v := voiceIs(w); v.State != "ready" || v.Download.Bytes != v.Download.TotalBytes {
			t.Fatalf("%+v %+v", v, v.Download)
		}
		if got := understood(w.Owner()); got != "Play 90.3." {
			t.Errorf("%q", got)
		}
		if !exists(dir, "tiny", "model.onnx") || !exists(dir, "words", "words.txt") || exists(dir, "tiny", "extra.txt") {
			t.Error("not what the program needs, and nothing else")
		}
		for _, c := range w.Model.Web.Calls() {
			if c.Header.Get("Authorization") != "" || c.Header.Get("Cookie") != "" || strings.Contains(c.Header.Get("User-Agent"), "test-station") {
				t.Errorf("it says who it is: %v", c.Header)
			}
		}

		// It stays on, and nothing is downloaded twice.
		before := len(w.Model.Web.Calls())
		w.Stop()
		w.Start()
		time.Sleep(5 * time.Second)
		if v := voiceIs(w); v.State != "ready" || len(w.Model.Web.Calls()) != before {
			t.Errorf("after a restart: %+v", v)
		}

		// Off is at once, and keeps the voices unless someone wants the space back.
		if v := testkit.Want[voiceNow](w.Owner(), 200, "PUT", switchPath, "", turned(false)); v.State != "off" || v.Download.Bytes != v.Download.TotalBytes {
			t.Errorf("%+v", v)
		}
		w.Owner().Refused(http.StatusConflict, "invalid_state", "POST", hearPath, "", testkit.Sound(1))
		gone := map[string]any{"on": false, "delete_download": true}
		if v := testkit.Want[voiceNow](w.Owner(), 200, "PUT", switchPath, "", gone); v.State != "off" || v.Download.Bytes != 0 || exists(dir, "tiny") || exists(dir, "words") {
			t.Errorf("%+v", v)
		}
		if n := len(w.Events("voice.changed")); n != 3 {
			t.Errorf("%d events", n)
		}
	})
}

// BO. What breaks off goes on, what cannot be had is named, and what is wrong is never used.
func TestBO_ADownloadThatFails(t *testing.T) {
	place := &testkit.VoicePlace{}
	quietly(t, place, func(w *testkit.World, dir string) {
		place.CutAt.Store(1000)
		testkit.Want[any](w.Owner(), 200, "PUT", switchPath, "", turned(true))
		time.Sleep(5 * time.Minute)
		resumed := false
		for _, c := range w.Model.Web.Calls() {
			resumed = resumed || c.Header.Get("Range") == "bytes=1000-"
		}
		if v := voiceIs(w); v.State != "ready" || !resumed {
			t.Fatalf("%+v, went on where it was: %t", v, resumed)
		}

		place.CutAt.Store(0)
		place.Down.Store(true)
		testkit.Want[any](w.Owner(), 200, "PUT", switchPath, "", map[string]any{"on": false, "delete_download": true})
		testkit.Want[any](w.Owner(), 200, "PUT", switchPath, "", turned(true))
		time.Sleep(10 * time.Minute)
		if v := voiceIs(w); v.State != "unavailable" || !v.Download.Failed || !strings.Contains(v.Detail, "download") {
			t.Fatalf("%+v %+v", v, v.Download)
		}
		if !strings.Contains(w.Logged(), "voices_failed") {
			t.Error("the log does not know")
		}
		if code, _ := w.Owner().Call("GET", "/v1/station", "", nil); code != 200 {
			t.Error("the station does not go on")
		}

		place.Down.Store(false)
		place.Wrong.Store(true)
		testkit.Want[any](w.Owner(), 200, "PUT", switchPath, "", turned(true))
		time.Sleep(10 * time.Minute)
		if v := voiceIs(w); v.State != "unavailable" || !v.Download.Failed || exists(dir, "tiny") || exists(dir, "on") {
			t.Fatalf("%+v", v)
		}

		place.Wrong.Store(false)
		testkit.Want[any](w.Owner(), 200, "PUT", switchPath, "", turned(true))
		time.Sleep(time.Minute)
		if v := voiceIs(w); v.State != "ready" || v.Detail != "" {
			t.Fatalf("%+v", v)
		}
	})
}

// BO. A restart in the middle goes on, and turning it off in the middle ends it.
func TestBO_ADownloadIsInterrupted(t *testing.T) {
	place := &testkit.VoicePlace{Slow: 30 * time.Second}
	quietly(t, place, func(w *testkit.World, dir string) {
		testkit.Want[any](w.Owner(), 200, "PUT", switchPath, "", turned(true))
		time.Sleep(time.Second)
		w.Stop()
		w.Start()
		if v := voiceIs(w); v.State != "downloading" {
			t.Fatalf("%+v", v)
		}
		testkit.Want[any](w.Owner(), 200, "PUT", switchPath, "", turned(false))
		before := len(w.Model.Web.Calls())
		time.Sleep(10 * time.Minute)
		if v := voiceIs(w); v.State != "off" || len(w.Model.Web.Calls()) > before+1 || exists(dir, "on") {
			t.Fatalf("%+v", v)
		}
	})
}

// BO. Without its program next to it there is nothing to turn on, and the station says so.
func TestBO_NothingToTurnOn(t *testing.T) {
	onPage(t, says(fine), func(w *testkit.World) {
		if v := voiceIs(w); v.State != "off" || v.CanSwitch != nil || v.Download != nil {
			t.Errorf("%+v", v)
		}
		w.Owner().Refused(http.StatusConflict, "invalid_state", "PUT", switchPath, "", turned(true))
	})
}

// BO. A setting in the file counts until someone turns it on or off on the page.
func TestBO_OnFromTheStart(t *testing.T) {
	place := &testkit.VoicePlace{}
	quietly(t, place, func(w *testkit.World, _ string) {
		w.Stop()
		w.Cfg.SpeechOn = true
		w.Start()
		time.Sleep(time.Minute)
		if v := voiceIs(w); v.State != "ready" {
			t.Fatalf("%+v", v)
		}
		testkit.Want[any](w.Owner(), 200, "PUT", switchPath, "", turned(false))
		w.Stop()
		w.Start()
		if v := voiceIs(w); v.State != "off" {
			t.Errorf("%+v", v)
		}
	})
}

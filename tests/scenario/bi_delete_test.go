package scenario

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// recorded makes a record with sound and one with video, and returns them with the paths of
// their files and the ones that delete them.
func recorded(t *testing.T, then func(w *testkit.World, sound, video testkit.Record, files, deletes []string)) {
	world(t, func(w *testkit.World) {
		radio(w)
		television(w)
		w.Start()
		defer w.Stop()
		w.Owner().Submit("listen-01", tune(94_900_000, 10))
		w.Sleep(30 * time.Second)
		w.Owner().Submit("watch-0001", watch(539_000_000, 5, 0))
		w.Sleep(30 * time.Second)
		all := w.Records() // Newest first.
		if len(all) != 2 || len(all[1].Recordings) != 1 || len(all[0].Videos) != 1 {
			t.Fatalf("records %+v", all)
		}
		s, v := all[1].Recordings[0].ID, all[0].Videos[0].ID
		then(w, all[1], all[0], []string{"/v1/recordings/" + s + "/audio", "/v1/videos/" + v + "/file"},
			[]string{"/v1/admin/recordings/" + s, "/v1/admin/videos/" + v})
	})
}

// BI. The owner deletes a recording. The record stays, and says what happened.
func TestBI_TheOwnerDeletesARecording(t *testing.T) {
	recorded(t, func(w *testkit.World, sound, video testkit.Record, files, deletes []string) {
		calls := len(w.Rx.Calls())
		reasons := []string{"audio_deleted", "video_deleted"}
		for i, path := range deletes {
			testkit.Want[struct{}](w.Owner(), 204, "DELETE", path, "", nil)
			testkit.Want[struct{}](w.Owner(), 204, "DELETE", path, "", nil) // A lost reply does no harm.
			w.Owner().Refused(410, reasons[i], "GET", files[i], "", nil)
		}
		check := func(when string) {
			t.Helper()
			s := testkit.Get[testkit.Record](w, "/v1/observations/"+sound.ID, nil)
			v := testkit.Get[testkit.Record](w, "/v1/observations/"+video.ID, nil)
			if s.Recordings[0].State != "deleted" || v.Videos[0].State != "deleted" || s.Playback.Available || v.Playback.Available ||
				s.Playback.Reason != "audio_deleted" || v.Playback.Reason != "video_deleted" {
				t.Errorf("%s: %+v %+v, %+v %+v", when, s.Recordings, s.Playback, v.Videos, v.Playback)
			}
			// What was measured is as it was.
			if strings.Join(s.Holds, " ") != "spectrum" || slices.Contains(v.Holds, "video") || len(s.Signals) != len(sound.Signals) || v.Television == nil {
				t.Errorf("%s: %v and %v", when, s.Holds, v.Holds)
			}
		}
		check("at once")
		if e := w.Events("recording.deleted"); len(e) != 2 || e[0].ObservationID != sound.ID || e[1].ObservationID != video.ID || e[0].ClientID != "owner" ||
			!strings.Contains(string(e[0].Data), sound.Recordings[0].ID) || !strings.Contains(string(e[1].Data), `"video"`) {
			t.Errorf("events %+v", e)
		}
		if n := len(w.Rx.Calls()); n != calls {
			t.Errorf("deleting made %d receiver calls", n-calls)
		}
		w.Stop()
		w.Start()
		check("after a restart")
	})
}

// Whoever may read, manage or even made a recording cannot delete it.
func TestBI_OnlyAnOwnerDeletes(t *testing.T) {
	recorded(t, func(w *testkit.World, _, _ testkit.Record, files, deletes []string) {
		manager := w.As(w.Enroll("manager", "standalone", []string{"observe", "submit", "cancel", "audit", "manage"}, []string{"listen", "watch"}).Secret)
		for i, path := range deletes {
			manager.Refused(403, "forbidden", "DELETE", path, "", nil)
			if code, _ := manager.Call("GET", files[i], "", nil); code != 200 {
				t.Errorf("%s: got %d", files[i], code)
			}
		}
		w.Owner().Refused(404, "not_found", "DELETE", "/v1/admin/recordings/rec_unknown", "", nil)
		w.Owner().Refused(404, "not_found", "DELETE", "/v1/admin/videos/vid_unknown", "", nil)
		if e := w.Events("recording.deleted"); len(e) != 0 {
			t.Errorf("events %+v", e)
		}
	})
}

// What retention removed stays “expired”: nobody deleted it.
func TestBI_RemovedByAgeIsNotDeleted(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Cfg.Retention.Audio = time.Hour
		w.Start()
		defer w.Stop()
		w.Owner().Submit("listen-01", tune(94_900_000, 10))
		w.Sleep(3 * time.Hour)
		id := w.Records()[0].Recordings[0].ID
		testkit.Want[struct{}](w.Owner(), 204, "DELETE", "/v1/admin/recordings/"+id, "", nil)
		if s := w.Records()[0].Recordings[0].State; s != "expired" {
			t.Errorf("it is %s", s)
		}
		if e := w.Events("recording.deleted"); len(e) != 0 {
			t.Errorf("events %+v", e)
		}
	})
}

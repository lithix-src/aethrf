package scenario

import (
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// BG. A computer that is too slow says so while someone watches, and in the record.
func TestBG_TooSlowIsSaid(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Rx.Behind = true
		w.Start()
		defer w.Stop()
		j := w.Owner().Submit("watch-0001", watch(539_000_000, 0, 0))
		w.Sleep(time.Second)
		live := w.Owner().Watch(j.ID)
		record(w, j.ID, true)
		w.Sleep(12 * time.Second)
		all := live.Messages("status")
		if s := all[len(all)-1]; s.Television == nil || !s.Television.TooSlow || !s.Recording {
			t.Errorf("status %+v", s)
		}
		finish(t, w.Owner(), j.ID)
		w.Sleep(2 * time.Second)
		live.Leave()
		o := w.Records()
		if len(o) != 1 || o[0].Television == nil || !o[0].Television.TooSlow || !o[0].Television.Empty || o[0].Playback.Available {
			t.Fatalf("records %+v", o)
		}
		if said := o[0].Playback.Detail; !strings.Contains(said, "recorded") || !strings.Contains(said, "could not keep up") {
			t.Errorf("says %q", said)
		}
	})
}

// BG. A computer that keeps up is not called slow, and who did not record is not told that nothing was kept.
func TestBG_NothingIsSaidWithoutAReason(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Start()
		defer w.Stop()
		j := w.Owner().Submit("watch-0001", watch(539_000_000, 0, 0))
		w.Sleep(5 * time.Second)
		finish(t, w.Owner(), j.ID)
		w.Sleep(2 * time.Second)
		o := w.Records()
		if len(o) != 1 || o[0].Television == nil || o[0].Television.TooSlow || o[0].Television.Empty || !strings.Contains(o[0].Playback.Detail, "recorded nothing") {
			t.Errorf("records %+v", o)
		}
	})
}

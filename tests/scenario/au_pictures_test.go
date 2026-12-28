package scenario

import (
	"bytes"
	"image/png"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const (
	pictures437 = "find-pictures-437"
	pictures145 = "find-pictures-145"
)

// The made-up space station sends a picture for 36 s, waits for 10 s, and starts again.
func space(w *testkit.World) {
	w.Rx.Space = true
	w.Cfg.Duties = nil
}

func picture(t *testing.T, c testkit.Caller, id string) (width, height int, empty int) {
	t.Helper()
	code, body := c.Call("GET", "/v1/pictures/"+id+"/file", "", nil)
	p, err := png.Decode(bytes.NewReader(body))
	if code != 200 || err != nil {
		t.Fatalf("got %d, %v", code, err)
	}
	b := p.Bounds()
	for y := range b.Dy() {
		if _, _, _, a := p.At(b.Dx()/2, y).RGBA(); a == 0 {
			empty++
		}
	}
	return b.Dx(), b.Dy(), empty
}

// AU. Someone looks for pictures during a pass, and sees them later.
func TestAU_PicturesAreKept(t *testing.T) {
	world(t, func(w *testkit.World) {
		space(w)
		w.Start()
		defer w.Stop()
		j := w.Owner().Submit("space-0001", testkit.Scan{ProfileID: pictures437, StartWithin: 60})
		w.Sleep(11 * time.Minute)
		if j = w.Owner().Job(j.ID); j.State != "succeeded" {
			t.Fatalf("job %+v", j)
		}
		calls := len(w.Rx.Calls())
		o := testkit.Get[testkit.Record](w, "/v1/observations/"+j.ObservationID, nil)
		if o.Pictures == nil || len(*o.Pictures) != 14 || strings.Join(o.Holds, " ") != "spectrum pictures" {
			t.Fatalf("pictures %+v, holds %v", o.Pictures, o.Holds)
		}
		all := *o.Pictures
		first, last := all[0], all[13]
		if first.Number != 1 || first.Hz != 437_550_000 || first.Mode != "Robot 36" || first.Width != 320 || first.Height != 240 || first.Received != 240 || first.StartMissed || first.Seconds != 36 {
			t.Errorf("first %+v", first)
		}
		if last.Received != 13 || last.Height != 240 { // The observation ended after 2 s of it.
			t.Errorf("last %+v", last)
		}
		if width, height, empty := picture(t, w.Owner(), first.ID); width != 320 || height != 240 || empty != 0 {
			t.Errorf("%d by %d, %d lines empty", width, height, empty)
		}
		if _, _, empty := picture(t, w.Owner(), last.ID); empty != 227 {
			t.Errorf("%d lines are empty in the last", empty)
		}
		if len(o.Recordings)+len(o.Videos) != 0 || o.Playback.Available || o.Playback.Reason != "data_only" || !strings.Contains(o.Description, "14 pictures") {
			t.Errorf("playback %+v, it says %q", o.Playback, o.Description)
		}
		if n := len(w.Rx.Calls()); n != calls {
			t.Errorf("seeing a picture made %d receiver calls", n-calls)
		}
		if found := testkit.Get[struct{ Observations []testkit.Record }](w, "/v1/observations?holds=pictures", nil).Observations; len(found) != 1 {
			t.Errorf("%d records with pictures", len(found))
		}
		w.Owner().Refused(404, "not_found", "GET", "/v1/pictures/pic_unknown/file", "", nil)
	})
}

// Whoever joins sees what is there, and new lines as they come.
func TestAU_APictureAppearsLineByLine(t *testing.T) {
	world(t, func(w *testkit.World) {
		space(w)
		w.Start()
		defer w.Stop()
		j := w.Owner().Submit("space-0001", testkit.Scan{ProfileID: pictures437, StartWithin: 60, Live: true})
		w.Sleep(100 * time.Millisecond) // The session is there as soon as the job runs.
		early := w.Owner().Watch(j.ID)
		w.Sleep(20 * time.Second)
		late := w.Owner().Watch(j.ID)
		w.Sleep(19 * time.Second)
		got := late.Messages("picture")
		if len(got) < 10 || got[0].FromLine != 0 || got[0].Lines < 100 || got[0].Lines > 140 || got[0].Done {
			t.Fatalf("%d messages, first %+v", len(got), got)
		}
		at := 0
		for _, m := range got {
			p, err := png.Decode(bytes.NewReader(m.Data))
			if err != nil || p.Bounds().Dx() != 320 || m.Width != 320 || m.Height != 240 || m.Number != 1 {
				t.Fatalf("%v, %+v", err, m)
			}
			if !m.Done && m.FromLine != at {
				t.Errorf("lines from %d came after %d", m.FromLine, at)
			}
			at = m.FromLine + p.Bounds().Dy()
		}
		if end := got[len(got)-1]; !end.Done || end.FromLine != 0 || at != 240 || end.Lines != 240 {
			t.Errorf("at the end %+v, %d lines", end, at)
		}
		all := early.Messages("status")
		if s := all[len(all)-1]; s.Pictures == nil || *s.Pictures != 1 || s.StationHeard == nil || s.FrequencyHz != 437_550_000 || s.SampleRateHz != 0 {
			t.Errorf("status %+v", s)
		}
		if n := len(early.Messages("audio")); n != 0 {
			t.Errorf("%d pieces of sound", n)
		}
		w.Owner().Refused(409, "invalid_state", "PUT", "/v1/jobs/"+j.ID+"/recording", "", map[string]bool{"on": true})
		w.Sleep(20 * time.Second) // Into the second one.
		finish(t, w.Owner(), j.ID)
		w.Sleep(2 * time.Second)
		early.Leave()
		late.Leave()
		o := w.Records()
		if len(o) != 1 || o[0].Pictures == nil || len(*o[0].Pictures) != 2 {
			t.Fatalf("records %+v", o)
		}
		if p := (*o[0].Pictures)[1]; p.Received == 0 || p.Received >= 240 {
			t.Errorf("the second one %+v", p)
		}
	})
}

// Cancelling keeps nothing.
func TestAU_CancellingKeepsNothing(t *testing.T) {
	world(t, func(w *testkit.World) {
		space(w)
		w.Start()
		defer w.Stop()
		j := w.Owner().Submit("space-0001", testkit.Scan{ProfileID: pictures437, StartWithin: 60})
		w.Sleep(time.Minute)
		testkit.Want[any](w.Owner(), 200, "POST", "/v1/jobs/"+j.ID+"/cancel", "", nil)
		w.Sleep(5 * time.Second)
		if n := len(w.Records()); n != 0 {
			t.Errorf("%d records", n)
		}
	})
}

// Nothing received is an answer, and a record that did not look says neither.
func TestAU_NoPicture(t *testing.T) {
	world(t, func(w *testkit.World) {
		space(w)
		w.Start()
		defer w.Stop()
		j := w.Owner().Submit("space-0001", testkit.Scan{ProfileID: pictures145, StartWithin: 60})
		w.Sleep(11 * time.Minute)
		o := testkit.Get[testkit.Record](w, "/v1/observations/"+w.Owner().Job(j.ID).ObservationID, nil)
		if o.Pictures == nil || len(*o.Pictures) != 0 || slices.Contains(o.Holds, "pictures") || !strings.Contains(o.Description, "does not mean that none was sent") {
			t.Errorf("pictures %+v, holds %v, it says %q", o.Pictures, o.Holds, o.Description)
		}
		j = w.Owner().Submit("space-0002", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		w.Sleep(20 * time.Second)
		if o = testkit.Get[testkit.Record](w, "/v1/observations/"+w.Owner().Job(j.ID).ObservationID, nil); o.Pictures != nil {
			t.Errorf("a scan says %+v about pictures", *o.Pictures)
		}
	})
}

// Two frequencies, and nobody can choose another one.
func TestAU_NothingElseIsOpened(t *testing.T) {
	world(t, func(w *testkit.World) {
		space(w)
		w.Start()
		defer w.Stop()
		for _, hz := range []int64{145_790_000, 146_520_000, 437_500_000, 446_000_000, 94_900_000, 162_550_000} {
			body := map[string]any{"title": "x", "class": "iss_sstv", "max_duration_seconds": 60, "iss_sstv": map[string]any{
				"frequency_hz": hz, "seconds": 10, "gains": profile.Gains{LNAGainDB: 16, VGAGainDB: 20}}}
			w.Owner().Refused(400, "invalid_parameter", "PUT", "/v1/admin/profiles/sneaky", "", body)
			scan := testkit.Scan{ProfileID: pictures437, StartWithin: 1, Tune: &profile.Tune{FrequencyHz: hz}}
			w.Owner().Refused(400, "invalid_parameter", "POST", "/v1/jobs", "space-0001", scan)
		}
		if n := len(w.Rx.Calls()); n != 0 {
			t.Errorf("%d receiver calls", n)
		}
	})
}

type abilities struct {
	Case      string
	Abilities []struct {
		What      string
		Possible  bool
		Detail    string
		ProfileID string `json:"profile_id"`
	}
}

func (a abilities) of(what string) (possible bool, detail, recipe string) {
	for _, x := range a.Abilities {
		if x.What == what {
			return x.Possible, x.Detail, x.ProfileID
		}
	}
	return false, "", ""
}

// The station says where pictures are, and why not if it cannot receive them.
func TestAU_WhatIsPossible(t *testing.T) {
	world(t, func(w *testkit.World) {
		space(w)
		w.Start()
		defer w.Stop()
		a := testkit.Get[abilities](w, "/v1/frequencies/437550000", nil)
		if ok, _, recipe := a.of("receive_pictures"); a.Case != "pictures" || !ok || recipe != pictures437 {
			t.Errorf("%+v", a)
		}
		if ok, _, _ := a.of("listen"); ok {
			t.Error("it can be played")
		}
		if _, detail, _ := testkit.Get[abilities](w, "/v1/frequencies/446000000", nil).of("receive_pictures"); detail != "" {
			t.Errorf("another frequency says %q", detail)
		}
	})
	world(t, func(w *testkit.World) {
		space(w)
		w.Rx.Space = false
		w.Start()
		defer w.Stop()
		if ok, detail, _ := testkit.Get[abilities](w, "/v1/frequencies/437550000", nil).of("receive_pictures"); ok || detail == "" {
			t.Errorf("possible %v, %q", ok, detail)
		}
		if p := w.Owner().Refused(422, "declined", "POST", "/v1/jobs", "space-0001", testkit.Scan{ProfileID: pictures437, StartWithin: 1}); p.Reason != "adapter_unavailable" {
			t.Errorf("reason %s", p.Reason)
		}
	})
}

// Agents can look for them, say that there are some, and show them to a person.
func TestAU_AgentsShowThem(t *testing.T) {
	quietWith(t, space, func(t *testing.T, w *testkit.World) {
		agent := w.Agent(w.Enroll("viewer", "standalone", []string{"observe", "submit"}, []string{"finder"}).Secret)
		type found struct {
			Entries []struct {
				Decoder string `json:"messages_profile_id"`
			}
		}
		if f := testkit.Use[found](agent, "aetherrf_find_signals", args{"query": "space station pictures"}); len(f.Entries) != 2 {
			t.Errorf("found %+v", f)
		}
		testkit.Use[any](agent, "aetherrf_submit_scan", args{"profile_id": pictures437, "idempotency_key": "space-0001"})
		w.Sleep(11 * time.Minute)
		type answer struct {
			Observations []struct {
				ID       string `json:"observation_id"`
				Pictures []struct {
					ID string `json:"picture_id"`
				}
			}
		}
		list := testkit.Use[answer](agent, "aetherrf_read_observations", args{"holds": "pictures"})
		if len(list.Observations) != 1 {
			t.Fatalf("%+v", list)
		}
		id := list.Observations[0].ID
		if one := testkit.Use[answer](agent, "aetherrf_read_observations", args{"observation_id": id}).Observations[0]; len(one.Pictures) != 14 || one.Pictures[0].ID == "" {
			t.Errorf("%+v", one)
		}
		type shown struct {
			Visual string
			Ready  bool
			Page   string
			ID     string `json:"observation_id"`
		}
		for _, a := range []args{{"frequency_hz": 437_550_000}, {"observation_id": id}, {"visual": "pictures"}} {
			if s := testkit.Use[shown](agent, "aetherrf_show_visual", a); s.Visual != "pictures" || !s.Ready || s.ID != id || !strings.HasPrefix(s.Page, "#/look?") {
				t.Errorf("%v: %+v", a, s)
			}
		}
	})
}

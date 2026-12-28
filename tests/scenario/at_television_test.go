package scenario

import (
	"bytes"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/fmp4"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// watch asks for a television channel. No seconds means live.
func watch(hz int64, seconds, program int) testkit.Scan {
	return testkit.Scan{ProfileID: "watch", StartWithin: 60, Live: seconds == 0, Tune: &profile.Tune{FrequencyHz: hz, Seconds: seconds, Program: program}}
}

func television(w *testkit.World) {
	w.Rx.Shows = true
	w.Cfg.Duties = nil
	w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.Watch("watch"))
}

func file(t *testing.T, c testkit.Caller, id string) (fmp4.About, float64) {
	t.Helper()
	code, body := c.Call("GET", "/v1/videos/"+id+"/file", "", nil)
	var pieces [][]byte
	var s fmp4.Splitter
	if err := s.Push(body, func(p []byte) { pieces = append(pieces, bytes.Clone(p)) }); code != 200 || err != nil || len(pieces) < 2 {
		t.Fatalf("got %d, %d pieces, %v", code, len(pieces), err)
	}
	about, err := fmp4.Read(pieces[0])
	if err != nil {
		t.Fatal(err)
	}
	if from, _ := about.Seconds(pieces[1]); from > 0.05 {
		t.Errorf("the file starts at %.2f s", from)
	}
	last := 0.0
	for _, p := range pieces[1:] {
		from, to := about.Seconds(p)
		if math.Abs(from-last) > 0.05 {
			t.Errorf("a gap from %.2f to %.2f s", last, from)
		}
		last = to
	}
	return about, last
}

// AT. Someone records television and watches it later.
func TestAT_RecordedTelevisionCanBeWatched(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Start()
		defer w.Stop()
		j := w.Owner().Submit("watch-0001", watch(541_000_000, 10, 0)) // Any frequency of channel 25.
		w.Sleep(15 * time.Second)
		if j = w.Owner().Job(j.ID); j.State != "succeeded" {
			t.Fatalf("job %+v", j)
		}
		calls := len(w.Rx.Calls())
		o := testkit.Get[testkit.Record](w, "/v1/observations/"+j.ObservationID, nil)
		tv := o.Television
		if tv == nil || tv.Channel != 25 || tv.Hz != 539_000_000 || !tv.Received || len(tv.Programs) != 3 {
			t.Fatalf("television %+v", tv)
		}
		if p := tv.Programs[0]; p.Channel != "9.1" || p.Name != "MADE-UP" || !p.Shown || p.Encrypted {
			t.Errorf("first program %+v", p)
		}
		if !tv.Programs[2].Encrypted || tv.Programs[2].Shown {
			t.Errorf("encrypted program %+v", tv.Programs[2])
		}
		if len(o.Videos) != 1 || !o.Playback.Available || strings.Join(o.Holds, " ") != "spectrum video" || len(o.Recordings) != 0 {
			t.Fatalf("videos %+v, playback %+v, holds %v", o.Videos, o.Playback, o.Holds)
		}
		v := o.Videos[0]
		if v.Hz != 539_000_000 || v.Program != 3 || v.Seconds < 9 || v.Seconds > 11 || v.Width != 640 || v.Height != 360 || !strings.HasPrefix(v.MediaType, "video/mp4; codecs=\"avc1.") {
			t.Errorf("video %+v", v)
		}
		if !strings.Contains(o.Description, "channel 25") || !strings.Contains(o.Description, "MADE-UP") {
			t.Errorf("it says %q", o.Description)
		}
		if _, seconds := file(t, w.Owner(), v.ID); math.Abs(seconds-v.Seconds) > 0.1 {
			t.Errorf("the file has %.1f s, the record says %.1f", seconds, v.Seconds)
		}
		for _, s := range o.Signals {
			if s.Type == "tv_broadcast" && s.Basis != "received" {
				t.Errorf("signal %+v", s)
			}
		}
		if n := len(w.Rx.Calls()); n != calls {
			t.Errorf("watching a record made %d receiver calls", n-calls)
		}
		found := testkit.Get[struct{ Observations []testkit.Record }](w, "/v1/observations?holds=video", nil).Observations
		if len(found) != 1 {
			t.Errorf("%d records with video", len(found))
		}
		w.Owner().Refused(404, "not_found", "GET", "/v1/videos/vid_unknown/file", "", nil)
	})
}

// Whoever joins can play at once, and only what someone records is kept.
func TestAT_WatchingLive(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Start()
		defer w.Stop()
		j := w.Owner().Submit("watch-0001", watch(539_000_000, 0, 4))
		w.Sleep(5 * time.Second)
		late := w.Owner().Watch(j.ID)
		w.Sleep(3 * time.Second)
		got := late.Messages("video")
		if len(got) < 3 || !got[0].First || got[0].MediaType == "" || got[1].First {
			t.Fatalf("%d pieces", len(got))
		}
		if _, err := fmp4.Read(got[0].Data); err != nil {
			t.Error(err)
		}
		all := late.Messages("status")
		if s := all[len(all)-1]; s.Television == nil || !s.Television.Received || s.Television.Programs[1].Name != "KIDS" || !s.Television.Programs[1].Shown {
			t.Errorf("status %+v", s.Television)
		}
		record(w, j.ID, true)
		w.Sleep(6 * time.Second)
		record(w, j.ID, false)
		w.Sleep(4 * time.Second)
		finish(t, w.Owner(), j.ID)
		w.Sleep(2 * time.Second)
		late.Leave()
		o := w.Records()
		if len(o) != 1 || len(o[0].Videos) != 1 || o[0].Videos[0].Program != 4 {
			t.Fatalf("records %+v", o)
		}
		if _, seconds := file(t, w.Owner(), o[0].Videos[0].ID); seconds < 5 || seconds > 7.1 {
			t.Errorf("%.1f s were kept", seconds)
		}
	})
}

// Only a television channel, and nothing that is encrypted.
func TestAT_NothingElseBecomesVideo(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Start()
		defer w.Stop()
		for _, hz := range []int64{94_900_000, 74_000_000, 90_000_000, 460_000_000, 610_000_000, 850_000_000} {
			w.Owner().Refused(400, "invalid_parameter", "POST", "/v1/jobs", "watch-0001", watch(hz, 10, 0))
			body := map[string]any{"title": "x", "class": "broadcast_tv", "max_duration_seconds": 60, "broadcast_tv": map[string]any{
				"frequency_hz": hz, "seconds": 10, "gains": profile.Gains{LNAGainDB: 16, VGAGainDB: 20}}}
			w.Owner().Refused(400, "invalid_parameter", "PUT", "/v1/admin/profiles/sneaky", "", body)
		}
		w.Owner().Refused(400, "invalid_parameter", "POST", "/v1/jobs", "watch-0001", testkit.Scan{ProfileID: "watch", StartWithin: 1, BinWidthHz: 100_000})
		if n := len(w.Rx.Calls()); n != 0 {
			t.Fatalf("%d receiver calls", n)
		}
		j := w.Owner().Submit("watch-0002", watch(539_000_000, 5, 5))
		w.Sleep(10 * time.Second)
		o := testkit.Get[testkit.Record](w, "/v1/observations/"+w.Owner().Job(j.ID).ObservationID, nil)
		if len(o.Videos) != 0 || o.Playback.Available || !strings.Contains(o.Playback.Detail, "encrypted") {
			t.Errorf("videos %+v, playback %+v", o.Videos, o.Playback)
		}
	})
}

// Nothing received is an answer, and is not the same as no television.
func TestAT_NothingReceived(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Start()
		defer w.Stop()
		j := w.Owner().Submit("watch-0001", watch(473_000_000, 5, 0)) // Channel 14 is empty here.
		w.Sleep(10 * time.Second)
		o := testkit.Get[testkit.Record](w, "/v1/observations/"+w.Owner().Job(j.ID).ObservationID, nil)
		if o.Television == nil || o.Television.Received || len(o.Television.Programs) != 0 || len(o.Videos) != 0 || o.Playback.Reason != "nothing_recorded" {
			t.Errorf("television %+v, playback %+v", o.Television, o.Playback)
		}
		if strings.Contains(o.Description, "no television there") || !strings.Contains(o.Description, "another format") {
			t.Errorf("it says %q", o.Description)
		}
	})
}

// Video has its own limits, and what is gone says so.
func TestAT_VideoExpires(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Cfg.Retention.Video = time.Hour
		w.Start()
		defer w.Stop()
		w.Owner().Submit("watch-0001", watch(539_000_000, 5, 0))
		w.Sleep(10 * time.Second)
		id := w.Records()[0].Videos[0].ID
		if keep := testkit.Get[map[string]any](w, "/v1/admin/retention", nil); keep["video_seconds"] != 3600.0 || keep["video_max_bytes"] == nil {
			t.Errorf("retention %v", keep)
		}
		w.Sleep(3 * time.Hour)
		o := w.Records()[0]
		if o.Playback.Available || o.Playback.Reason != "video_expired" || o.Videos[0].State != "expired" || slices.Contains(o.Holds, "video") || o.Television == nil {
			t.Errorf("record %+v", o)
		}
		w.Owner().Refused(410, "video_expired", "GET", "/v1/videos/"+id+"/file", "", nil)
	})
}

// A station that cannot do it says so before anything starts.
func TestAT_WithoutTheDecoder(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Rx.Shows = false
		w.Start()
		defer w.Stop()
		if p := w.Owner().Refused(422, "declined", "POST", "/v1/jobs", "watch-0001", watch(539_000_000, 5, 0)); p.Reason != "adapter_unavailable" {
			t.Errorf("reason %s", p.Reason)
		}
		type ability struct {
			What     string
			Possible bool
			Detail   string
		}
		type about struct {
			Case      string
			Abilities []ability
		}
		a := testkit.Get[about](w, "/v1/frequencies/539000000", nil)
		if i := slices.IndexFunc(a.Abilities, func(x ability) bool { return x.What == "watch" }); a.Case != "levels" || i < 0 || a.Abilities[i].Possible || a.Abilities[i].Detail == "" {
			t.Errorf("%+v", a)
		}
	})
}

// Agents can find and record it, and show it to a person.
func TestAT_AgentsShowIt(t *testing.T) {
	quietWith(t, television, func(t *testing.T, w *testkit.World) {
		agent := w.Agent(w.Enroll("viewer", "standalone", []string{"observe", "submit"}, []string{"watch"}).Secret)
		type frequency struct{ Case string }
		if f := testkit.Use[frequency](agent, "aetherrf_explain_frequency", args{"frequency_hz": 539_000_000}); f.Case != "video" {
			t.Errorf("case %q", f.Case)
		}
		testkit.Use[any](agent, "aetherrf_submit_scan", args{"profile_id": "watch", "idempotency_key": "watch-0001", "tune": args{"frequency_hz": 539_000_000, "seconds": 5}})
		w.Sleep(10 * time.Second)
		type answer struct {
			Observations []struct {
				ID     string `json:"observation_id"`
				Videos []struct {
					ID string `json:"video_id"`
				}
				Television *testkit.Television
			}
		}
		list := testkit.Use[answer](agent, "aetherrf_read_observations", args{"holds": "video"})
		if len(list.Observations) != 1 {
			t.Fatalf("%+v", list)
		}
		one := testkit.Use[answer](agent, "aetherrf_read_observations", args{"observation_id": list.Observations[0].ID}).Observations[0]
		if len(one.Videos) != 1 || one.Television == nil || len(one.Television.Programs) != 3 {
			t.Errorf("%+v", one)
		}
		type shown struct {
			Visual string
			Ready  bool
			Page   string
		}
		if s := testkit.Use[shown](agent, "aetherrf_show_visual", args{"frequency_hz": 539_000_000}); s.Visual != "video" || !s.Ready || !strings.HasPrefix(s.Page, "#/look?") {
			t.Errorf("%+v", s)
		}
	})
}

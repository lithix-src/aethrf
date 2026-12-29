package scenario

import (
	"net/url"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// hearLive asks for an FM station without an end.
func hearLive(hz int64) testkit.Scan {
	return testkit.Scan{ProfileID: "listen", StartWithin: 3600, Live: true, Tune: &profile.Tune{FrequencyHz: hz}}
}

func both(w *testkit.World) { radio(w); television(w) }

func running(t *testing.T, w *testkit.World, jobs ...testkit.Job) {
	t.Helper()
	for _, j := range jobs {
		if got := w.Owner().Job(j.ID); got.State != "running" {
			t.Errorf("%s is %s (%s), want running", j.ID, got.State, got.Reason)
		}
	}
}

func together(c testkit.Caller, query string) testkit.Together {
	return testkit.Want[testkit.Together](c, 200, "GET", "/v1/together?"+query, "", nil)
}

// BE. Two stations that lie close together play at the same time on one radio, and each is a job of its own.
func TestBE_TwoStationsPlayAtOnce(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Start()
		defer w.Stop()
		one := w.Owner().Submit("hear-0001", hearLive(94_900_000))
		first := follow(w, w.Owner(), one.ID)
		w.Sleep(10 * time.Second)
		if j := w.Owner().Job(one.ID); j.ReceptionID != "" {
			t.Errorf("one broadcast alone has the reception %q", j.ReceptionID)
		}
		two := w.Owner().Submit("hear-0002", hearLive(96_500_000))
		second := follow(w, w.Owner(), two.ID)
		w.Sleep(5 * time.Second)
		running(t, w, one, two)
		calls := w.Rx.Calls()
		if len(calls) != 2 || w.Rx.Peak() != 2 || calls[0].CenterHz != 94_600_000 || calls[1].CenterHz != calls[0].CenterHz {
			t.Fatalf("the radio was not tuned once for both: %+v", calls)
		}
		for hz, s := range map[int64]*testkit.Watching{94_900_000: first, 96_500_000: second} {
			if got := s.Messages("status"); got[len(got)-1].FrequencyHz != hz || len(s.Messages("audio")) == 0 {
				t.Errorf("the stream of %d says %+v", hz, got[len(got)-1])
			}
		}
		rx := w.Radios()[0]
		if r := rx.Receiving; rx.ActiveJobID != one.ID || r == nil || r.Broadcasts != 2 || len(r.Jobs) != 2 || r.Class != "broadcast_audio" ||
			r.FromHz > 92_000_000 || r.ToHz < 97_300_000 || r.ToHz > 97_600_000 || r.LNA != 16 || r.VGA != 20 {
			t.Fatalf("radio %+v receiving %+v", rx, rx.Receiving)
		}

		finish(t, w.Owner(), one.ID) // Stopping one leaves the other alone.
		w.Sleep(2 * time.Second)
		heard := len(second.Messages("audio"))
		w.Sleep(5 * time.Second)
		running(t, w, two)
		if !first.Ended() || second.Ended() || len(second.Messages("audio")) <= heard {
			t.Error("the end of the first touched the second")
		}
		if rx := w.Radios()[0]; rx.State != "ok" || rx.ActiveJobID != two.ID || rx.StopRequested || rx.Receiving == nil || rx.Receiving.Broadcasts != 1 {
			t.Errorf("after the first ended: %+v", rx)
		}
		finish(t, w.Owner(), two.ID)
		w.Sleep(2 * time.Second)
		a, b := w.Owner().Job(one.ID), w.Owner().Job(two.ID)
		if a.State != "succeeded" || b.State != "succeeded" || a.ReceptionID == "" || a.ReceptionID != b.ReceptionID {
			t.Fatalf("jobs %+v and %+v", a, b)
		}
		found := testkit.Get[struct{ Observations []testkit.Record }](w, "/v1/observations", url.Values{"reception_id": {a.ReceptionID}}).Observations
		if len(found) != 2 || found[0].ID != b.ObservationID || found[1].ID != a.ObservationID || found[0].ReceptionID != a.ReceptionID {
			t.Errorf("records of the reception: %+v", found)
		}
		if rx := w.Radios()[0]; rx.ActiveJobID != "" || rx.Receiving != nil {
			t.Errorf("a free radio shows %+v", rx)
		}
	})
}

// BE. Two programs of one television channel are two videos.
func TestBE_TwoProgramsOfOneChannel(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Start()
		defer w.Stop()
		main := w.Owner().Submit("watch-0001", watch(539_000_000, 0, 3))
		kids := w.Owner().Submit("watch-0002", watch(541_000_000, 0, 4))
		one, two := follow(w, w.Owner(), main.ID), follow(w, w.Owner(), kids.ID)
		w.Sleep(5 * time.Second)
		running(t, w, main, kids)
		for n, s := range []*testkit.Watching{one, two} {
			all := s.Messages("status")
			last := all[len(all)-1]
			if len(s.Messages("video")) < 2 || last.Television == nil || !last.Television.Programs[n].Shown || last.Television.Programs[1-n].Shown {
				t.Errorf("stream %d shows %+v", n, last.Television)
			}
		}
		if r := w.Radios()[0].Receiving; r == nil || r.FromHz != 536_000_000 || r.ToHz != 542_000_000 || r.Jobs[1].Program != 4 {
			t.Errorf("receiving %+v", r)
		}
		far := w.Owner().Submit("watch-0003", watch(545_000_000, 0, 0)) // Another channel needs a wider piece.
		w.Sleep(time.Second)
		if j := w.Owner().Job(far.ID); j.State != "queued" {
			t.Errorf("channel 26 is %s", j.State)
		}
		running(t, w, main, kids)
	})
}

// BE. A recording with a length joins a live session, also at once or not at all, and each keeps its own length.
func TestBE_ARecordingJoinsALiveSession(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Start()
		defer w.Stop()
		live := w.Owner().Submit("hear-0001", hearLive(94_900_000))
		follow(w, w.Owner(), live.ID)
		w.Sleep(time.Second)
		now := tune(95_700_000, 10)
		now.StartWithin = 0
		j := w.Owner().Submit("listen-0001", now)
		w.Sleep(12 * time.Second)
		j = w.Owner().Job(j.ID)
		if j.State != "succeeded" {
			t.Fatalf("the recording: %+v", j)
		}
		if o := testkit.Get[testkit.Record](w, "/v1/observations/"+j.ObservationID, nil); len(o.Recordings) != 1 || o.Recordings[0].Seconds != 10 || o.Recordings[0].Hz != 95_700_000 {
			t.Errorf("recordings %+v", o.Recordings)
		}
		running(t, w, live)
	})
}

// BE. What does not fit waits as before, and disturbs nobody.
func TestBE_WhatDoesNotFitWaits(t *testing.T) {
	world(t, func(w *testkit.World) {
		both(w)
		w.Cfg.Policy.AllowManualOverrides = true
		w.Rx.Reads = true
		w.Start()
		defer w.Stop()
		one, two := w.Owner().Submit("hear-0001", hearLive(94_900_000)), w.Owner().Submit("hear-0002", hearLive(95_700_000))
		follow(w, w.Owner(), one.ID)
		follow(w, w.Owner(), two.ID)
		louder := hearLive(96_100_000)
		louder.Gains = &profile.Gains{LNAGainDB: 32, VGAGainDB: 20}
		waiting := map[string]testkit.Job{
			"too far away":              w.Owner().Submit("wait-0001", hearLive(101_100_000)),
			"another gain":              w.Owner().Submit("wait-0002", louder),
			"where the radio is tuned":  w.Owner().Submit("wait-0003", hearLive(94_500_000)),
			"television":                w.Owner().Submit("wait-0004", watch(539_000_000, 0, 0)),
			"messages":                  w.Owner().Submit("wait-0005", testkit.Scan{ProfileID: readAircraft, StartWithin: 3600}),
			"a scan of the same region": w.Owner().Submit("wait-0006", fm),
		}
		w.Sleep(5 * time.Second)
		running(t, w, one, two)
		for name, j := range waiting {
			if got := w.Owner().Job(j.ID); got.State != "queued" {
				t.Errorf("%s: %s", name, got.State)
			}
		}
		if n := len(w.Rx.Calls()); n != 2 {
			t.Errorf("%d receiver calls", n)
		}
		now := fm
		now.StartWithin = 0
		if p := w.Owner().Refused(422, "declined", "POST", "/v1/jobs", "now-000001", now); p.Reason != "receiver_busy" {
			t.Errorf("declined because of %s", p.Reason)
		}
		finish(t, w.Owner(), one.ID)
		w.Sleep(2 * time.Second)
		if n := len(w.Rx.Calls()); n != 2 {
			t.Error("something started while the second one still played")
		}
	})
}

// follow watches a job as soon as the station has started it.
func follow(w *testkit.World, c testkit.Caller, id string) *testkit.Watching {
	w.Sleep(10 * time.Millisecond)
	return c.Watch(id)
}

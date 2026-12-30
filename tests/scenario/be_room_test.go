package scenario

import (
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// beside asks for a television channel, and allows that the radio moves for it.
func beside(hz int64) testkit.Scan {
	s := watch(hz, 0, 0)
	s.MakeRoom = true
	return s
}

func lastTV(t *testing.T, s *testkit.Watching) testkit.Television {
	t.Helper()
	all := s.Messages("status")
	if len(all) == 0 || all[len(all)-1].Television == nil {
		t.Fatal("no status with television")
	}
	return *all[len(all)-1].Television
}

// BE. Two channels side by side play together once the radio has moved, and the gap is in what it touched.
func TestBE_TwoChannelsSideBySide(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Start()
		defer w.Stop()
		one := w.Owner().Submit("watch-0001", watch(539_000_000, 0, 0))
		first := follow(w, w.Owner(), one.ID)
		w.Sleep(5 * time.Second)

		// Asked without it, the answer says what would help.
		if b := together(w.Owner(), "frequency_hz=545000000").Broadcasts[0]; b.Fits || b.Reason != "too_far_apart" || !b.MakeRoom {
			t.Errorf("without make_room: %+v", b)
		}
		if b := together(w.Owner(), "frequency_hz=545000000&make_room=true").Broadcasts[0]; !b.Fits || !b.Joins || !b.MakeRoom || b.ReceiverID != "main" {
			t.Errorf("with make_room: %+v", b)
		}
		if b := together(w.Owner(), "frequency_hz=551000000&make_room=true").Broadcasts[0]; b.Fits || b.Reason != "too_far_apart" || b.MakeRoom {
			t.Errorf("a channel between them is not taken in: %+v", b)
		}
		if got := lastTV(t, first); len(got.Gaps) != 0 {
			t.Errorf("asking interrupted it: %+v", got.Gaps)
		}

		next := beside(545_000_000)
		next.StartWithin = 0
		two := w.Owner().Submit("watch-0002", next)
		if !two.MakeRoom {
			t.Error("the job does not say that it may move the radio")
		}
		second := follow(w, w.Owner(), two.ID)
		w.Sleep(5 * time.Second)
		running(t, w, one, two)
		if c := w.Rx.Calls(); len(c) != 2 || c[1].CenterHz != 542_000_000 {
			t.Errorf("the radio is not tuned between them: %+v", c)
		}
		if r := w.Radios()[0].Receiving; r == nil || r.FromHz != 536_000_000 || r.ToHz != 548_000_000 || r.Broadcasts != 2 {
			t.Errorf("receiving %+v", r)
		}
		a, b := lastTV(t, first), lastTV(t, second)
		if a.Channel != 25 || len(a.Gaps) != 1 || !a.Gaps[0].To.After(a.Gaps[0].From) || b.Channel != 26 || len(b.Gaps) != 0 {
			t.Errorf("the first %+v, the second %+v", a, b)
		}

		// A program of either one joins now without moving anything, and needs no make_room.
		three := w.Owner().Submit("watch-0003", watch(545_000_000, 0, 4))
		follow(w, w.Owner(), three.ID)
		w.Sleep(3 * time.Second)
		running(t, w, one, two, three)
		if got := lastTV(t, first); len(got.Gaps) != 1 {
			t.Errorf("it was interrupted again: %+v", got.Gaps)
		}

		done := finish(t, w.Owner(), one.ID)
		w.Sleep(2 * time.Second)
		running(t, w, two, three)
		done = w.Owner().Job(done.ID)
		o := testkit.Get[testkit.Record](w, "/v1/observations/"+done.ObservationID, nil)
		if o.Television == nil || len(o.Television.Gaps) != 1 || !o.Television.Gaps[0].From.Equal(a.Gaps[0].From) || done.ReceptionID == "" {
			t.Errorf("the record: %+v of %+v", o.Television, done)
		}
	})
}

// BE. When the first of the two has ended, the radio can move on to the channel above.
func TestBE_TheRadioMovesOn(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Start()
		defer w.Stop()
		one, two := w.Owner().Submit("watch-0001", watch(539_000_000, 0, 0)), w.Owner().Submit("watch-0002", beside(545_000_000))
		follow(w, w.Owner(), one.ID)
		follow(w, w.Owner(), two.ID)
		w.Sleep(3 * time.Second)
		three := w.Owner().Submit("watch-0003", beside(551_000_000))
		w.Sleep(3 * time.Second)
		if j := w.Owner().Job(three.ID); j.State != "queued" {
			t.Fatalf("a third channel is %s", j.State)
		}
		finish(t, w.Owner(), one.ID)
		w.Sleep(3 * time.Second)
		running(t, w, two, three)
		if r := w.Radios()[0].Receiving; r == nil || r.FromHz != 542_000_000 || r.ToHz != 554_000_000 {
			t.Errorf("receiving %+v", r)
		}
	})
}

// BE. Nobody's broadcast is interrupted for someone else, and nobody's own without being asked.
func TestBE_OnlyTheirOwnIsInterrupted(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Start()
		defer w.Stop()
		guest := w.As(w.Enroll("guest", "standalone", []string{"observe", "submit", "live", "cancel"}, []string{"watch"}).Secret)
		one := guest.Submit("watch-0001", watch(539_000_000, 0, 0))
		first := follow(w, guest, one.ID)
		w.Sleep(3 * time.Second)
		for _, room := range []string{"", "&make_room=true"} {
			if b := together(w.Owner(), "frequency_hz=545000000"+room).Broadcasts[0]; b.Fits || b.Reason != "too_far_apart" || b.MakeRoom {
				t.Errorf("the owner is told %+v", b)
			}
		}
		theirs := w.Owner().Submit("watch-0002", beside(545_000_000))
		plain := guest.Submit("watch-0003", watch(545_000_000, 0, 0))
		w.Sleep(3 * time.Second)
		for _, j := range []testkit.Job{theirs, plain} {
			if got := w.Owner().Job(j.ID); got.State != "queued" {
				t.Errorf("%s is %s", j.ID, got.State)
			}
		}
		if got := lastTV(t, first); len(got.Gaps) != 0 || len(w.Rx.Calls()) != 1 {
			t.Errorf("it was interrupted: %+v", got.Gaps)
		}
		// Channels that only look close are not neighbors: 4 ends at 72 MHz, and 5 begins at 76.
		w.Owner().Call("POST", "/v1/jobs/"+theirs.ID+"/cancel", "", nil)
		if b := together(guest, "frequency_hz=69000000,79000000&make_room=true").Broadcasts; b[1].Fits || b[1].MakeRoom {
			t.Errorf("channels 4 and 5: %+v", b[1])
		}
	})
}

// BE. Two channels asked for at once are planned together, and each still takes a decoder.
func TestBE_TwoChannelsArePlanned(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Cfg.Limits.Own = map[limits.Name]int64{limits.Decoders: 2}
		w.Start()
		defer w.Stop()
		got := together(w.Owner(), "frequency_hz=539000000,545000000,551000000&make_room=true")
		b := got.Broadcasts
		if got.All || !b[0].Fits || b[0].Joins || b[0].MakeRoom || !b[1].Fits || !b[1].Joins || !b[1].MakeRoom || b[2].Fits {
			t.Errorf("it says %+v", got)
		}
		if again := together(w.Owner(), "frequency_hz=539000000,545000000").Broadcasts; again[1].Fits || !again[1].MakeRoom {
			t.Errorf("without make_room %+v", again)
		}
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/together?frequency_hz=539000000&make_room=maybe", "", nil)
		one, two := w.Owner().Submit("watch-0001", watch(539_000_000, 0, 0)), w.Owner().Submit("watch-0002", beside(545_000_000))
		follow(w, w.Owner(), one.ID)
		follow(w, w.Owner(), two.ID)
		w.Sleep(2 * time.Second)
		running(t, w, one, two)
		if b := together(w.Owner(), "frequency_hz=545000000").Broadcasts[0]; b.Reason != "decoders_at_once" {
			t.Errorf("with both running: %+v", b)
		}
	})
}

// BE. An agent does the same with its tools, for its own broadcasts.
func TestBE_AnAgentWatchesTwoChannels(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Start()
		defer w.Stop()
		agent := w.Agent(w.Enroll("scout", "standalone", []string{"observe", "submit"}, []string{"watch"}).Secret)
		scan := func(key string, hz int64, room bool) testkit.Job {
			return testkit.Job{ID: testkit.Use[mcpSubmitted](agent, "aetherrf_submit_scan", args{
				"profile_id": "watch", "idempotency_key": key, "make_room": room, "tune": args{"frequency_hz": hz, "seconds": 20},
			}).Job.ID}
		}
		one := scan("agent-0001", 539_000_000, false)
		w.Sleep(3 * time.Second)
		if b := testkit.Use[testkit.Together](agent, "aetherrf_check_together", args{"frequencies_hz": []int64{545_000_000}, "make_room": true}).Broadcasts[0]; !b.Fits || !b.MakeRoom {
			t.Errorf("it says %+v", b)
		}
		two := scan("agent-0002", 545_000_000, true)
		w.Sleep(3 * time.Second)
		running(t, w, one, two)
		w.Sleep(30 * time.Second)
		for n, j := range []testkit.Job{one, two} {
			j = w.Owner().Job(j.ID)
			o := testkit.Get[testkit.Record](w, "/v1/observations/"+j.ObservationID, nil)
			if o.Television == nil || len(o.Television.Gaps) != 1-n {
				t.Errorf("record %d: %+v", n, o.Television)
			}
		}
	})
}

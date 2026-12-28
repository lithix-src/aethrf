package scenario

import (
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// BE. Someone asks what can play at once, follows the answer, and gets what it said.
func TestBE_TheAnswerCanBeFollowed(t *testing.T) {
	world(t, func(w *testkit.World) {
		both(w)
		w.Start()
		defer w.Stop()
		// 94.5 has to come first: it would lie where the radio is tuned for 94.9. 101.1 is too far.
		wanted := []int64{94_900_000, 94_500_000, 101_100_000, 96_100_000, 156_800_000}
		got := together(w.Owner(), "frequency_hz=94900000,94500000,101100000,96100000,156800000")
		if got.All || len(got.Broadcasts) != len(wanted) || got.Decoders.InUse != 0 || got.Decoders.Limit != 8 {
			t.Fatalf("it says %+v", got)
		}
		inOrder := map[int]int64{}
		for i, b := range got.Broadcasts {
			if b.Hz != wanted[i] || b.Title == "" || b.Detail == "" || b.Fits != (b.Reason == "") {
				t.Errorf("broadcast %d: %+v", i, b)
			}
			if b.Fits {
				inOrder[b.Order] = b.Hz
				if b.ReceiverID != "main" || b.Kind != "sound" || b.Joins != (b.Order > 1) {
					t.Errorf("broadcast %d: %+v", i, b)
				}
			}
		}
		if b := got.Broadcasts; b[2].Reason != "too_far_apart" || b[4].Reason != "not_a_broadcast" || b[4].Kind != "" || len(inOrder) != 3 {
			t.Fatalf("it says %+v", got)
		}
		if len(w.Rx.Calls()) != 0 {
			t.Error("asking used the radio")
		}
		var jobs []testkit.Job
		for n := 1; n <= 3; n++ {
			s := hearLive(inOrder[n])
			s.StartWithin, s.ReceiverID = 0, "main"
			j := w.Owner().Submit("hear-000"+string(rune('0'+n)), s)
			follow(w, w.Owner(), j.ID)
			jobs = append(jobs, j)
		}
		w.Sleep(5 * time.Second)
		running(t, w, jobs...)
		if again := together(w.Owner(), "frequency_hz=94900000"); !again.All || !again.Broadcasts[0].Joins || again.Decoders.InUse != 3 {
			t.Errorf("while they play: %+v", again)
		}
	})
}

// BE. Each reason is the one that holds.
func TestBE_TheAnswerNamesTheReason(t *testing.T) {
	world(t, func(w *testkit.World) {
		both(w)
		loud := testkit.Radio("loud")
		loud.Audio.Gains = profile.Gains{LNAGainDB: 32, VGAGainDB: 20}
		w.Cfg.Profiles = append(w.Cfg.Profiles, loud)
		w.Start()
		defer w.Stop()
		reason := func(query, want string) {
			t.Helper()
			got := together(w.Owner(), query).Broadcasts
			if last := got[len(got)-1]; last.Reason != want || last.Fits != (want == "") {
				t.Errorf("%s: %+v, want %q", query, last, want)
			}
		}
		if got := together(w.Owner(), "frequency_hz=537000000,541000000"); !got.All || got.Broadcasts[0].Channel != 25 || got.Broadcasts[1].Hz != 539_000_000 || got.Broadcasts[0].Kind != "video" {
			t.Errorf("two programs of channel 25: %+v", got)
		}
		reason("frequency_hz=539000000,545000000", "too_far_apart")
		reason("frequency_hz=162400000,162550000", "")
		j := w.Owner().Submit("hear-0001", hearLive(94_900_000))
		follow(w, w.Owner(), j.ID)
		w.Sleep(time.Second)
		reason("frequency_hz=96100000", "")
		reason("frequency_hz=96100000&profile_id=listen", "")
		reason("frequency_hz=96100000&profile_id=loud", "other_gain")
		reason("frequency_hz=94500000", "receiver_line")
		reason("frequency_hz=101100000", "too_far_apart")
		reason("frequency_hz=539000000", "too_far_apart")
		reason("frequency_hz=1000000", "not_a_broadcast")
		finish(t, w.Owner(), j.ID)
		w.Sleep(2 * time.Second)
		w.Owner().Submit("scan-0001", fm)
		w.Sleep(time.Second)
		reason("frequency_hz=96100000", "receiver_busy")
		calls := len(w.Rx.Calls())
		for _, bad := range []string{"", "frequency_hz=", "frequency_hz=x", "frequency_hz=1,,2", "frequency_hz=-5", "frequency_hz=1&frequency_hz=2",
			"frequency_hz=1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17", "frequency_hz=96100000&profile_id=nothing", "frequency_hz=96100000&other=1"} {
			w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/together?"+bad, "", nil)
		}
		if len(w.Rx.Calls()) != calls {
			t.Error("asking used the radio")
		}
	})
}

// BE. What is too far apart for one radio goes to two, and what a station cannot receive says so.
func TestBE_TwoRadiosTakeWhatOneCannot(t *testing.T) {
	twoRadios(t, func(w *testkit.World, _ *testkit.Receiver) {
		got := together(w.Owner(), "frequency_hz=94900000,101100000,101500000,539000000")
		b := got.Broadcasts
		if b[0].ReceiverID == b[1].ReceiverID || b[1].ReceiverID != b[2].ReceiverID || b[3].Reason != "adapter_unavailable" {
			t.Errorf("it says %+v", got)
		}
	})
}

// BE. An agent asks the same with its tool, sees in the status that it can join, and joins.
func TestBE_AnAgentAddsABroadcast(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Start()
		defer w.Stop()
		one := w.Owner().Submit("hear-0001", hearLive(94_900_000))
		follow(w, w.Owner(), one.ID)
		w.Sleep(time.Second)
		agent := w.Agent(w.Enroll("scout", "standalone", []string{"observe", "submit"}, []string{"listen"}).Secret)
		type status struct {
			Receiver struct {
				Free      bool
				Receiving *testkit.Receiving
			}
		}
		if s := testkit.Use[status](agent, "aetherrf_get_status", args{}); s.Receiver.Free || s.Receiver.Receiving == nil || s.Receiver.Receiving.Broadcasts != 1 {
			t.Errorf("status %+v", s)
		}
		got := testkit.Use[testkit.Together](agent, "aetherrf_check_together", args{"frequencies_hz": []int64{95_700_000, 101_100_000}, "profile_id": "listen"})
		if b := got.Broadcasts; got.All || !b[0].Fits || !b[0].Joins || b[1].Reason != "too_far_apart" {
			t.Errorf("it says %+v", got)
		}
		j := testkit.Use[mcpSubmitted](agent, "aetherrf_submit_scan", args{"profile_id": "listen", "idempotency_key": "agent-0001", "tune": args{"frequency_hz": 95_700_000, "seconds": 10}}).Job
		w.Sleep(15 * time.Second)
		if got := w.Owner().Job(j.ID); got.State != "succeeded" || got.ReceptionID == "" {
			t.Errorf("job %+v", got)
		}
		running(t, w, one)
	})
}

// BE. An RTL-SDR takes in less, and never television.
func TestBE_AnRTLSDRTakesInLess(t *testing.T) {
	world(t, func(w *testkit.World) {
		both(w)
		w.Rx.Deaf, w.Rx.Shows = true, false // Only the small one can listen.
		w.Host.PlugRTLSDR("00000001")
		w.Start()
		defer w.Stop()
		w.Owner().Submit("first-0001", fm)
		w.Sleep(10 * time.Second)
		testkit.Want[any](w.Owner(), 200, "PUT", "/v1/admin/receivers/stick", "", map[string]any{"kind": "rtlsdr", "serial": "00000001", "name": "Stick"})
		one, two, far := w.Owner().Submit("hear-0001", hearLive(94_900_000)), w.Owner().Submit("hear-0002", hearLive(95_300_000)), w.Owner().Submit("hear-0003", hearLive(96_100_000))
		follow(w, w.Owner(), one.ID)
		follow(w, w.Owner(), two.ID)
		w.Sleep(5 * time.Second)
		running(t, w, one, two)
		if j := w.Owner().Job(far.ID); j.State != "queued" {
			t.Errorf("1.2 MHz away: %s", j.State)
		}
		if got := together(w.Owner(), "frequency_hz=539000000").Broadcasts[0]; got.Reason != "adapter_unavailable" {
			t.Errorf("television: %+v", got)
		}
	})
}

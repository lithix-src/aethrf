package scenario

import (
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const otherBoard = "0000000000000000fedcba9876543210"

func TestG_TheFirstWorkingBoardIsRemembered(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		w.Sleep(10 * time.Second)
		if r := w.Status().Receiver; r.Expected != testkit.Serial {
			t.Fatalf("expected serial %q", r.Expected)
		}
		if n := len(w.Events("receiver.expected_changed")); n != 1 {
			t.Errorf("%d receiver.expected_changed events, want 1", n)
		}
		w.Stop()
		w.Start()
		defer w.Stop()
		w.Sleep(2 * time.Minute)
		calls := w.Rx.Calls()
		if calls[0].Expected != "" || calls[len(calls)-1].Expected != testkit.Serial {
			t.Errorf("the receiver was asked for %q first and %q last", calls[0].Expected, calls[len(calls)-1].Expected)
		}
		if n := len(w.Events("receiver.expected_changed")); n != 1 {
			t.Errorf("%d receiver.expected_changed events after a restart, want 1", n)
		}
	})
}

func TestG_AnotherBoardIsRefused(t *testing.T) {
	world(t, func(w *testkit.World) {
		boot := w.Now()
		w.Start()
		defer w.Stop()
		w.Sleep(30 * time.Second)
		w.Rx.Connect(otherBoard) // The adapter is supposed to notice. If it does not, the station must.
		w.Sleep(time.Minute)
		r := w.Status().Receiver
		if r.State != "error" || r.Reason != "device_identity_mismatch" || r.Expected != testkit.Serial || r.Found != otherBoard {
			t.Errorf("receiver %+v", r)
		}
		if n := len(w.Observations()); n != 1 {
			t.Errorf("%d observations, want only the one from the first board", n)
		}
		w.Rx.Connect(testkit.Serial)
		w.Sleep(time.Minute)
		if r := w.Status().Receiver; r.State != "ok" || r.Found != "" {
			t.Errorf("receiver %+v after the original board came back", r)
		}
		wantSegments(t, w.Window(boot, boot.Add(125*time.Second)),
			seg{"observed", "", 5 * time.Second}, seg{"idle", "", 55 * time.Second},
			seg{"hardware_fault", "device_identity_mismatch", time.Minute}, seg{"observed", "", 5 * time.Second})
	})
}

func TestG_AnOwnerCanAcceptAnotherBoard(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		w.Sleep(30 * time.Second)
		w.Rx.Connect(otherBoard)
		w.Sleep(time.Minute)
		calls := len(w.Rx.Calls())
		owner := w.Owner()
		body := map[string]string{"expected_serial": otherBoard}
		testkit.Want[any](owner, 200, "PUT", "/v1/admin/receiver", "", body)
		if n := len(w.Rx.Calls()); n != calls {
			t.Error("accepting a board used the receiver")
		}
		w.Sleep(time.Minute)
		if r := w.Status().Receiver; r.State != "ok" || r.Serial != otherBoard || r.Expected != otherBoard {
			t.Errorf("receiver %+v", r)
		}
		if e := w.Events("receiver.expected_changed"); len(e) != 2 || e[1].ClientID != "owner" ||
			!strings.Contains(string(e[1].Data), testkit.Serial) {
			t.Errorf("events %+v", e)
		}
		for _, bad := range []string{"", "-h", "ABCDEF", strings.Repeat("g", 32), otherBoard + "0"} {
			owner.Refused(400, "invalid_parameter", "PUT", "/v1/admin/receiver", "", map[string]string{"expected_serial": bad})
		}
	})
}

func TestG_SimulationHasNoIdentity(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Mode, w.Rx.AsMode = evidence.ModeSimulation, evidence.ModeSimulation
		w.Start()
		defer w.Stop()
		w.Sleep(10 * time.Second)
		if r := w.Status().Receiver; r.State != "ok" || r.Expected != "" {
			t.Errorf("receiver %+v", r)
		}
		w.Owner().Refused(409, "invalid_state", "PUT", "/v1/admin/receiver", "", map[string]string{"expected_serial": otherBoard})
	})
}

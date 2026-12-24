package scenario

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

func TestG_DisconnectIsOneVisibleGap(t *testing.T) {
	world(t, func(w *testkit.World) {
		boot := w.Now()
		w.Start()
		defer w.Stop()
		w.Sleep(30 * time.Second)
		w.Rx.Fail(evidence.HardwareFault, evidence.ReasonUSBDisconnected)
		w.Sleep(4 * time.Minute) // Fails at 1:00, 2:00, 3:00 and 4:00.

		if r := w.Status().Receiver; r.State != "error" || r.Reason != "usb_disconnected" {
			t.Errorf("receiver %+v", r)
		}
		if d := w.Duties()[0]; d.Freshness != "stale" {
			t.Errorf("duty is %s, want stale", d.Freshness)
		}
		if n := len(w.Events("receiver.fault")); n != 1 {
			t.Errorf("%d receiver.fault events, want 1", n)
		}
		if n := len(w.Rx.Calls()); n != 5 {
			t.Errorf("receiver was tried %d times, want 5", n)
		}

		w.Rx.Script(nil)
		w.Sleep(time.Minute) // Recovers at 5:00.
		if r := w.Status().Receiver; r.State != "ok" || r.Serial != testkit.Serial {
			t.Errorf("receiver %+v", r)
		}
		if n := len(w.Events("receiver.recovered")); n != 1 {
			t.Errorf("%d receiver.recovered events, want 1", n)
		}
		wantSegments(t, w.Window(boot, boot.Add(5*time.Minute+5*time.Second)),
			seg{"observed", "", 5 * time.Second}, seg{"idle", "", 55 * time.Second},
			seg{"hardware_fault", "usb_disconnected", 4 * time.Minute},
			seg{"observed", "", 5 * time.Second})
		for _, o := range w.Observations() {
			if o.Mode != "hackrf" {
				t.Errorf("observation %s has mode %s", o.ID, o.Mode)
			}
		}
	})
}

func TestG_FaultKindsAreNotConflated(t *testing.T) {
	world(t, func(w *testkit.World) {
		boot := w.Now()
		w.Rx.Fail(evidence.ReceiverUnavailable, evidence.ReasonToolMissing)
		w.Start()
		defer w.Stop()
		w.Sleep(30 * time.Second)
		if r := w.Status().Receiver; r.State != "unavailable" {
			t.Errorf("receiver %+v", r)
		}
		w.Rx.Fail(evidence.HardwareFault, evidence.ReasonDeviceNotFound)
		w.Sleep(time.Minute)
		w.Rx.Script(func(context.Context, receiver.Request) (evidence.Evidence, error) {
			return evidence.Evidence{}, errors.New("adapter bug")
		})
		w.Sleep(time.Minute)
		wantSegments(t, w.Window(boot, boot.Add(150*time.Second)),
			seg{"receiver_unavailable", "tool_missing", time.Minute},
			seg{"hardware_fault", "device_not_found", time.Minute},
			seg{"receiver_unavailable", "adapter_error", 30 * time.Second})
	})
}

func TestG_FaultSurvivesARestart(t *testing.T) {
	world(t, func(w *testkit.World) {
		boot := w.Now()
		w.Rx.Fail(evidence.HardwareFault, evidence.ReasonUSBDisconnected)
		w.Start()
		w.Sleep(35 * time.Second)
		w.PowerLoss() // Last proof of life at 0:30.
		w.Sleep(55 * time.Second)
		w.Rx.Script(nil)
		w.Start() // 1:30.
		defer w.Stop()
		w.Sleep(5 * time.Second)
		wantSegments(t, w.Window(boot, boot.Add(95*time.Second)),
			seg{"hardware_fault", "usb_disconnected", 30 * time.Second},
			seg{"station_offline", "unclean_shutdown", time.Minute},
			seg{"observed", "", 5 * time.Second})
	})
}

func TestG_ReceiverThatIgnoresItsDeadline(t *testing.T) {
	world(t, func(w *testkit.World) {
		release := make(chan struct{})
		w.Rx.Script(func(_ context.Context, req receiver.Request) (evidence.Evidence, error) {
			<-release
			return w.Rx.Healthy(context.Background(), req)
		})
		w.Start()
		defer w.Stop()
		w.Sleep(3*time.Minute + 30*time.Second)
		if r := w.Status().Receiver; r.State != "error" || r.Reason != "unresponsive" {
			t.Errorf("receiver %+v", r)
		}
		if w.Rx.Peak() != 1 || len(w.Rx.Calls()) != 1 {
			t.Errorf("a second observation started while one was stuck: peak %d, calls %d", w.Rx.Peak(), len(w.Rx.Calls()))
		}
		w.Rx.Script(nil)
		close(release)
		w.Sleep(20 * time.Second)
		if n := len(w.Observations()); n != 0 {
			t.Errorf("%d late observations were recorded", n)
		}
		w.Sleep(time.Minute)
		if n := len(w.Observations()); n != 1 {
			t.Errorf("%d observations after recovery, want 1", n)
		}
	})
}

func TestG_DeadlineIsATimeoutFault(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Rx.Took = time.Hour
		w.Start()
		defer w.Stop()
		w.Sleep(31 * time.Second)
		if r := w.Status().Receiver; r.State != "error" || r.Reason != "timeout" {
			t.Errorf("receiver %+v", r)
		}
	})
}

func TestG_BadEvidenceIsRejected(t *testing.T) {
	spoil := map[string]func(*evidence.Evidence){
		"wrong mode":     func(e *evidence.Evidence) { e.Mode = evidence.ModeSimulation },
		"no serial":      func(e *evidence.Evidence) { e.HardwareSerial = "" },
		"ends first":     func(e *evidence.Evidence) { e.EndedAt = e.StartedAt.Add(-time.Second) },
		"from the past":  func(e *evidence.Evidence) { e.StartedAt = e.StartedAt.Add(-time.Hour) },
		"from later":     func(e *evidence.Evidence) { e.EndedAt = e.EndedAt.Add(time.Hour) },
		"empty spectrum": func(e *evidence.Evidence) { e.Spectrum.Data = nil },
	}
	for name, f := range spoil {
		t.Run(name, func(t *testing.T) {
			world(t, func(w *testkit.World) {
				w.Rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
					e, err := w.Rx.Healthy(ctx, req)
					f(&e)
					return e, err
				})
				boot := w.Now()
				w.Start()
				defer w.Stop()
				w.Sleep(20 * time.Second)
				if n := len(w.Observations()); n != 0 {
					t.Errorf("%d observations recorded", n)
				}
				if j := w.Jobs(); len(j) != 1 || j[0].State != "failed" || j[0].Reason != "invalid_evidence" {
					t.Errorf("jobs %+v", j)
				}
				if n := len(w.Events("observation.rejected")); n != 1 {
					t.Errorf("%d observation.rejected events, want 1", n)
				}
				wantSegments(t, w.Window(boot, boot.Add(20*time.Second)), seg{"idle", "", 20 * time.Second})
			})
		})
	}
}

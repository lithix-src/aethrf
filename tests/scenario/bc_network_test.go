package scenario

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const pi = "pi.lan:1234"

func remote(address, name string) map[string]any {
	return map[string]any{"kind": "rtl_tcp", "address": address, "name": name}
}

// withPi starts a station whose HackRF has worked and that has a receiver on another computer, pi.
func withPi(t *testing.T, f func(w *testkit.World, far *testkit.Receiver)) {
	t.Helper()
	world(t, func(w *testkit.World) {
		w.Cfg.Duties, w.Rx.Shows = nil, true
		far := w.Host.Reach(pi)
		w.Start()
		defer func() { w.Stop() }()
		w.Owner().Submit("first-0001", fm)
		w.Sleep(10 * time.Second)
		testkit.Want[testkit.RadioState](w.Owner(), 200, "PUT", "/v1/admin/receivers/pi", "", remote(pi, "On the roof"))
		f(w, far)
	})
}

// BC. It does what an RTL-SDR here does, and its records say that nobody checked which radio it was.
func TestBC_ItWorksLikeAnyOtherRadio(t *testing.T) {
	withPi(t, func(w *testkit.World, far *testkit.Receiver) {
		if len(far.Calls()) != 0 {
			t.Error("adding it used it")
		}
		if r := w.Radios()[1]; r.Kind != "rtl_tcp" || r.Address != pi || r.Serial != "" || r.FromHz != 24_000_000 || r.ToHz != 1_766_000_000 {
			t.Fatalf("%+v", r)
		}
		w.Rx.Took = 20 * time.Second
		owner := w.Owner()
		busy, quick := owner.Submit("scan-0001", on("main")), owner.Submit("scan-0002", fm)
		w.Sleep(10 * time.Second)
		j := owner.Job(quick.ID)
		if j.State != "succeeded" || j.ReceiverID != "pi" {
			t.Fatalf("%+v", j)
		}
		w.Sleep(20 * time.Second)
		if b := owner.Job(busy.ID); b.State != "succeeded" || b.ReceiverID != "main" {
			t.Errorf("%+v", b)
		}
		o := testkit.Get[map[string]any](w, "/v1/observations/"+j.ObservationID, nil)
		if _, ok := o["hardware_serial"]; ok || o["receiver_kind"] != "rtl_tcp" || o["receiver_id"] != "pi" {
			t.Errorf("%v", o)
		}
		if g, _ := o["applied_gains"].(map[string]any); g["tuner_gain_db"] != 36.4 || g["bias_tee_enabled"] != false {
			t.Errorf("%v", o["applied_gains"])
		}
	})
}

// BC. Only an owner makes the station connect somewhere, and only in a private network.
func TestBC_OnlyAnOwnerAddsOne(t *testing.T) {
	withPi(t, func(w *testkit.World, far *testkit.Receiver) {
		manager := w.As(w.Enroll("soma", "standalone", []string{"observe", "audit", "manage"}, nil).Secret)
		manager.Refused(403, "forbidden", "PUT", "/v1/admin/receivers/shed", "", remote("shed.lan:1234", "Shed"))
		manager.Refused(403, "forbidden", "PUT", "/v1/admin/receivers/pi", "", remote(pi, "Another name"))
		owner := w.Owner()
		for _, address := range []string{"", "pi.lan", "pi.lan:0", "pi.lan:70000", ":1234", "8.8.8.8:1234", "[2001:4860:4860::8888]:1234", "http://pi.lan:1234", "pi.lan:1234/x", "a b:1234", "-x:1234"} {
			owner.Refused(400, "invalid_parameter", "PUT", "/v1/admin/receivers/shed", "", remote(address, "Shed"))
		}
		both := remote(pi, "Shed")
		both["serial"] = "00000001"
		owner.Refused(400, "invalid_parameter", "PUT", "/v1/admin/receivers/shed", "", both)
		owner.Refused(400, "invalid_parameter", "PUT", "/v1/admin/receivers/shed", "", map[string]any{"kind": "rtlsdr", "address": pi, "name": "Shed"})
		owner.Refused(400, "invalid_parameter", "PUT", "/v1/admin/receivers/shed", "", map[string]any{"kind": "rtlsdr", "name": "Shed"})
		// An address is one radio, and an ID one address for good.
		owner.Refused(409, "invalid_state", "PUT", "/v1/admin/receivers/shed", "", remote("PI.lan:1234", "Shed"))
		p := owner.Refused(409, "invalid_state", "PUT", "/v1/admin/receivers/pi", "", remote("192.168.1.9:1234", "Moved"))
		if strings.Contains(p.Detail, "pi.lan") {
			t.Errorf("it names the address: %s", p.Detail)
		}
		for i, address := range []string{"192.168.1.9:1234", "[fd00::9]:1234", "100.80.1.2:7373"} {
			testkit.Want[testkit.RadioState](owner, 200, "PUT", "/v1/admin/receivers/more-"+string(rune('a'+i)), "", remote(address, "More"))
		}
		if n := len(far.Calls()); n != 0 {
			t.Errorf("it was used %d times", n)
		}
	})
}

// BC. Where it is stays between the owner and those who may audit.
func TestBC_TheAddressStaysPrivate(t *testing.T) {
	withPi(t, func(w *testkit.World, far *testkit.Receiver) {
		far.Fail(evidence.ReceiverUnavailable, evidence.ReasonSourceUnreachable)
		owner := w.Owner()
		owner.Submit("scan-0001", on("pi"))
		w.Sleep(10 * time.Second)
		far.Script(nil)
		owner.Submit("scan-0002", on("pi"))
		w.Sleep(10 * time.Second)
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		for _, path := range []string{"/v1/receivers", "/v1/station", "/v1/events?limit=500", "/v1/observations", "/v1/jobs"} {
			code, body := reader.Call("GET", path, "", nil)
			if code != 200 || strings.Contains(string(body), "pi.lan") {
				t.Errorf("%s: %d, %s", path, code, body)
			}
		}
		for _, e := range w.Events() {
			if raw, _ := json.Marshal(e); strings.Contains(string(raw), "pi.lan") {
				t.Errorf("%s", raw)
			}
		}
		if e := w.Events("receiver.registered"); len(e) != 1 || eventData(t, e[0])["kind"] != "rtl_tcp" {
			t.Errorf("%+v", e)
		}
	})
}

// BC. A network that fails is not a radio that is broken, and the others go on.
func TestBC_AFailingNetwork(t *testing.T) {
	withPi(t, func(w *testkit.World, far *testkit.Receiver) {
		owner := w.Owner()
		for i, reason := range []string{evidence.ReasonSourceUnreachable, evidence.ReasonNetworkTooSlow, evidence.ReasonNotPrivate} {
			far.Fail(evidence.ReceiverUnavailable, reason)
			n := string(rune('1' + i))
			broken, fine := owner.Submit("scan-000"+n, on("pi")), owner.Submit("fine-000"+n, on("main"))
			w.Sleep(10 * time.Second)
			if a, b := owner.Job(broken.ID), owner.Job(fine.ID); a.State != "failed" || a.Reason != reason || b.State != "succeeded" {
				t.Errorf("%+v, %+v", a, b)
			}
			if r := w.Radios(); r[1].State != "unavailable" || r[1].Reason != reason || r[0].State != "ok" {
				t.Errorf("%+v", r)
			}
		}
	})
}

// BC. A restart keeps it, and removing it keeps its records.
func TestBC_ItIsKept(t *testing.T) {
	withPi(t, func(w *testkit.World, _ *testkit.Receiver) {
		owner := w.Owner()
		j := owner.Submit("scan-0001", on("pi"))
		w.Sleep(10 * time.Second)
		w.Stop()
		w.Start()
		owner = w.Owner()
		if r := w.Radios(); len(r) != 2 || r[1].Address != pi {
			t.Fatalf("%+v", r)
		}
		if code, body := owner.Call("DELETE", "/v1/admin/receivers/pi", "", nil); code != 204 {
			t.Fatalf("%d %s", code, body)
		}
		if o := testkit.Get[map[string]any](w, "/v1/observations/"+owner.Job(j.ID).ObservationID, nil); o["receiver_kind"] != "rtl_tcp" {
			t.Errorf("%v", o)
		}
		// It is not among what is plugged into this computer.
		found := testkit.Get[struct{ Connected []struct{ Kind radios.Kind } }](w, "/v1/admin/receivers/connected", nil).Connected
		if len(found) != 0 {
			t.Errorf("%+v", found)
		}
	})
}

// BC. An agent may use it, and learns that nobody checked which radio it is.
func TestBC_AnAgentReadsItsRecords(t *testing.T) {
	withPi(t, func(w *testkit.World, _ *testkit.Receiver) {
		j := w.Owner().Submit("scan-0001", on("pi"))
		w.Sleep(10 * time.Second)
		agent := w.Agent(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		status := testkit.Use[struct{ Receivers []struct{ Model string } }](agent, "aetherrf_get_status", nil)
		if len(status.Receivers) != 2 || status.Receivers[1].Model != "RTL-SDR on another computer" {
			t.Errorf("%+v", status)
		}
		out := testkit.Use[map[string]any](agent, "aetherrf_read_observations", map[string]any{"observation_id": w.Owner().Job(j.ID).ObservationID})
		if raw, _ := json.Marshal(out); strings.Contains(string(raw), "pi.lan") || strings.Contains(string(raw), "hardware_serial") {
			t.Errorf("%s", raw)
		}
	})
}

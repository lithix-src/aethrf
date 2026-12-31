package scenario

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// Two keys that nobody uses. share-radio makes them at random.
var (
	piKey    = "rfr_" + strings.Repeat("A", 85) + "Q"
	otherKey = "rfr_" + strings.Repeat("B", 85) + "Q"
)

func keyed(name, key string) map[string]any {
	b := remote(pi, name)
	b["key"] = key
	return b
}

type linked struct {
	testkit.RadioState
	Protected *bool
}

func (l linked) is(on bool) bool { return l.Protected != nil && *l.Protected == on }

// BZ. A radio that was added without a key gets one, and stays the same radio.
func TestBZ_ALinkGetsItsKey(t *testing.T) {
	withPi(t, func(w *testkit.World, far *testkit.Receiver) {
		owner := w.Owner()
		if got := testkit.Want[struct{ Receivers []linked }](owner, 200, "GET", "/v1/receivers", "", nil).Receivers; got[0].Protected != nil || !got[1].is(false) {
			t.Fatalf("%+v", got)
		}
		owner.Submit("scan-0001", on("pi"))
		w.Sleep(10 * time.Second)
		put := func(b map[string]any) linked {
			return testkit.Want[linked](owner, 200, "PUT", "/v1/admin/receivers/pi", "", b)
		}
		if got := put(keyed("On the roof", piKey)); !got.is(true) || got.ID != "pi" || got.Address != pi {
			t.Fatalf("%+v", got)
		}
		owner.Submit("scan-0002", on("pi"))
		w.Sleep(10 * time.Second)
		if got := put(remote(pi, "In the attic")); !got.is(true) { // Nothing takes the protection away by leaving it out.
			t.Errorf("%+v", got)
		}
		w.Stop()
		w.Start()
		w.Owner().Submit("scan-0003", on("pi"))
		w.Sleep(10 * time.Second)
		var keys []string
		for _, c := range far.Calls() {
			keys = append(keys, c.Key)
		}
		if !slices.Equal(keys, []string{"", piKey, piKey}) {
			t.Errorf("the receiver got %q", keys)
		}
		said := []any{}
		for _, e := range w.Events("receiver.registered") {
			said = append(said, eventData(t, e)["protected"])
		}
		if !slices.Equal(said, []any{false, true, true}) {
			t.Errorf("%v", said)
		}
	})
}

// BZ. The key is nowhere but in its own file, and goes with the radio.
func TestBZ_TheKeyStaysSecret(t *testing.T) {
	withPi(t, func(w *testkit.World, far *testkit.Receiver) {
		owner := w.Owner()
		testkit.Want[linked](owner, 200, "PUT", "/v1/admin/receivers/pi", "", keyed("On the roof", piKey))
		far.Fail(evidence.ReceiverUnavailable, evidence.ReasonNotTrusted)
		failed := owner.Submit("scan-0001", on("pi"))
		w.Sleep(10 * time.Second)
		if j := owner.Job(failed.ID); j.State != "failed" || j.Reason != "source_not_trusted" {
			t.Errorf("%+v", j)
		}
		dump, err := w.Dump()
		if err != nil {
			t.Fatal(err)
		}
		all := dump + w.Logged()
		for _, path := range []string{"/v1/receivers", "/v1/station", "/v1/events?limit=500", "/v1/logs", "/v1/admin/configuration"} {
			_, body := owner.Call("GET", path, "", nil)
			all += string(body)
		}
		if strings.Contains(all, piKey[4:]) {
			t.Error("the key leaks")
		}
		if code, body := owner.Call("DELETE", "/v1/admin/receivers/pi", "", nil); code != 204 {
			t.Fatalf("%d %s", code, body)
		}
		if got := testkit.Want[linked](owner, 200, "PUT", "/v1/admin/receivers/pi", "", remote(pi, "On the roof")); !got.is(false) {
			t.Errorf("the key outlived its radio: %+v", got)
		}
	})
}

// BZ. A key is for a radio on another computer, whole, and given by an owner.
func TestBZ_WhatIsNoKey(t *testing.T) {
	withPi(t, func(w *testkit.World, _ *testkit.Receiver) {
		owner := w.Owner()
		for _, key := range []string{"", "secret", piKey[:80], piKey + "A", strings.ToUpper(piKey), "rfr_" + strings.Repeat("A", 85) + "B"} {
			p := owner.Refused(400, "invalid_parameter", "PUT", "/v1/admin/receivers/pi", "", keyed("On the roof", key))
			if raw, _ := json.Marshal(p); key != "" && strings.Contains(string(raw), key) {
				t.Errorf("it repeats what was typed: %s", raw)
			}
		}
		owner.Refused(400, "invalid_parameter", "PUT", "/v1/admin/receivers/stick", "", map[string]any{"kind": "rtlsdr", "serial": "00000001", "name": "Stick", "key": piKey})
		manager := w.As(w.Enroll("soma", "standalone", []string{"observe", "audit", "manage"}, nil).Secret)
		manager.Refused(403, "forbidden", "PUT", "/v1/admin/receivers/pi", "", keyed("On the roof", otherKey))
		// A refused request changes nothing.
		moved := remote("192.168.1.9:1234", "Moved")
		moved["key"] = otherKey
		owner.Refused(409, "invalid_state", "PUT", "/v1/admin/receivers/pi", "", moved)
		if got := testkit.Want[struct{ Receivers []linked }](owner, 200, "GET", "/v1/receivers", "", nil).Receivers; !got[1].is(false) {
			t.Errorf("%+v", got[1])
		}
	})
}

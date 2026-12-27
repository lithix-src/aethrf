package scenario

import (
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver/simulated"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type discovery struct {
	ID, State string
	Presses   int
	Needed    int    `json:"presses_needed"`
	JobID     string `json:"job_id"`
	Candidate *struct {
		Kind, Model  string
		CodeType     string `json:"code_type"`
		RegisteredAs string `json:"registered_as"`
	}
}

type registered struct {
	ID, Name, Kind, Model string
	CodeType              string `json:"code_type"`
	CodeKept              bool   `json:"code_kept"`
}

type code struct {
	Parts []struct{ Name, Value string }
}

const (
	devicePath    = "/v1/admin/devices"
	discoveryPath = devicePath + "/discovery"
)

// presses hears one line at the given seconds.
func presses(line string, seconds ...int) func(int) []string {
	return func(now int) (out []string) {
		for _, s := range seconds {
			if s == now {
				out = append(out, line)
			}
		}
		return out
	}
}

func search(c testkit.Caller) discovery {
	return testkit.Want[discovery](c, 202, "POST", discoveryPath, "", map[string]any{"frequency_hz": 433_920_000})
}

func searched(c testkit.Caller) discovery {
	return testkit.Want[discovery](c, 200, "GET", discoveryPath, "", nil)
}

func register(c testkit.Caller, id, name string) registered {
	return testkit.Want[registered](c, 201, "POST", devicePath, "", map[string]any{"discovery_id": id, "name": name})
}

// T. An owner registers their own remote by pressing it, and only then sees its code.
func TestT_AnOwnerRegistersTheirRemote(t *testing.T) {
	reading(t, func(w *testkit.World) {
		own := w.Owner()
		if d := searched(own); d.State != "idle" || d.ID != "" || d.Needed != 3 {
			t.Fatalf("%+v", d)
		}
		w.Rx.Hears(presses(testkit.GateRemote, 5, 8, 11))
		d := search(own)
		w.Sleep(9 * time.Second)
		if d = searched(own); d.State != "listening" || d.Presses != 2 || d.Candidate != nil {
			t.Fatalf("after two presses %+v", d)
		}
		own.Refused(409, "invalid_state", "POST", devicePath, "", map[string]any{"discovery_id": d.ID, "name": "My gate"})
		own.Refused(409, "invalid_state", "POST", discoveryPath, "", map[string]any{"frequency_hz": 315_000_000})
		w.Sleep(5 * time.Second)
		if d = searched(own); d.State != "found" || d.Candidate == nil || d.Candidate.Model != "Generic-Remote" || d.Candidate.CodeType != "fixed" {
			t.Fatalf("after three presses %+v", d)
		}
		// The receiver is free again, and hearing it registered nothing.
		if j := own.Job(d.JobID); j.State != "succeeded" || j.Reason != "live_finished" {
			t.Errorf("job %+v", j)
		}
		type list struct{ Devices []registered }
		if l := testkit.Get[list](w, devicePath, nil); len(l.Devices) != 0 {
			t.Fatalf("it registered itself: %+v", l)
		}
		r := register(own, d.ID, "My gate")
		if r.Name != "My gate" || !r.CodeKept || r.Kind != "remote" {
			t.Errorf("%+v", r)
		}
		if d = searched(own); d.State != "idle" {
			t.Errorf("the search is still there: %+v", d)
		}
		text := ""
		for _, p := range testkit.Get[code](w, devicePath+"/"+r.ID+"/code", nil).Parts {
			text += p.Name + "=" + p.Value + " "
		}
		if text != "cmd=12 id=50691 tristate=0Z01101Z0010 " {
			t.Errorf("code %q", text)
		}

		// From now on records say whose it is, and still not its code. The other remote stays strange.
		w.Rx.Hears(nil)
		own.Submit("sensors-1", deviceScan())
		w.Sleep(3 * time.Minute)
		mine := 0
		for _, one := range devices(w, w.Records()[0].ID) {
			if one.RegisteredID == r.ID && one.Name == "My gate" && one.Withheld == "" && one.ID == "" {
				mine++
			} else if one.Group == "remote" && one.Withheld != "remote" {
				t.Errorf("%+v", one)
			}
		}
		if mine != 1 {
			t.Error("the registered remote was not recognized")
		}
		for _, path := range []string{"/v1/observations/" + w.Records()[0].ID + "/devices", devicePath, "/v1/events", "/v1/jobs"} {
			_, body := w.Do("GET", path, nil)
			noCodes(t, path, string(body))
		}
		noCodes(t, "the log", w.Logged())

		w.Stop()
		w.Start()
		if l := testkit.Get[list](w, devicePath, nil); len(l.Devices) != 1 {
			t.Errorf("after a restart %+v", l)
		}
		own = w.Owner()
		if status, body := own.Call("DELETE", devicePath+"/"+r.ID, "", nil); status != 204 {
			t.Errorf("%d %s", status, body)
		}
		own.Refused(404, "not_found", "GET", devicePath+"/"+r.ID+"/code", "", nil)
		own.Refused(404, "not_found", "DELETE", devicePath+"/"+r.ID, "", nil)
	})
}

// Nobody but an owner can search, register or see a code, whatever else they may do.
func TestT_OnlyAnOwnerCan(t *testing.T) {
	reading(t, func(w *testkit.World) {
		w.Rx.Hears(presses(testkit.GateRemote, 2, 4, 6))
		own := w.Owner()
		d := search(own)
		w.Sleep(10 * time.Second)
		manager := w.As(w.Enroll("soma", "standalone", []string{"observe", "submit", "cancel", "audit", "manage", "override_rf_params", "live"}, []string{"fm_baseline", "finder"}).Secret)
		refused := func(id string) {
			manager.Refused(403, "forbidden", "GET", discoveryPath, "", nil)
			manager.Refused(403, "forbidden", "POST", discoveryPath, "", map[string]any{"frequency_hz": 433_920_000})
			manager.Refused(403, "forbidden", "DELETE", discoveryPath, "", nil)
			manager.Refused(403, "forbidden", "POST", devicePath, "", map[string]any{"discovery_id": d.ID, "name": "Mine now"})
			manager.Refused(403, "forbidden", "GET", devicePath, "", nil)
			manager.Refused(403, "forbidden", "GET", devicePath+"/"+id+"/code", "", nil)
			manager.Refused(403, "forbidden", "DELETE", devicePath+"/"+id, "", nil)
		}
		refused("dev_x")
		r := register(own, d.ID, "My gate")
		refused(r.ID)
		_, body := manager.Call("GET", "/v1/events", "", nil)
		if !strings.Contains(string(body), "device.registered") {
			t.Error("the event is missing")
		}
		noCodes(t, "the events", string(body))
	})
}

func TestT_WhatCannotBeRegistered(t *testing.T) {
	both := func(now int) []string {
		return append(presses(testkit.GateRemote, 2, 5, 8)(now), presses(testkit.CarKey, 3, 6, 9)(now)...)
	}
	for _, c := range []struct {
		name, state string
		lines       func(int) []string
	}{
		{"nobody pressed", "nothing", func(int) []string { return nil }},
		{"pressed only twice", "nothing", presses(testkit.GateRemote, 2, 5)},
		{"pressed too slowly", "nothing", presses(testkit.GateRemote, 2, 32, 62, 92)},
		{"a sensor", "nothing", presses(testkit.Thermometer, 2, 5, 8, 11)},
		{"one without a number", "no_code", presses(`"model" : "Silvercrest-Remote", "button" : 1`, 2, 5, 8)},
	} {
		t.Run(c.name, func(t *testing.T) {
			reading(t, func(w *testkit.World) {
				w.Rx.Hears(c.lines)
				d := search(w.Owner())
				w.Sleep(130 * time.Second)
				if got := searched(w.Owner()); got.State != c.state || got.Candidate != nil {
					t.Fatalf("%+v, want %s", got, c.state)
				}
				w.Owner().Refused(409, "invalid_state", "POST", devicePath, "", map[string]any{"discovery_id": d.ID, "name": "Mine"})
			})
		})
	}
	t.Run("two at once", func(t *testing.T) {
		reading(t, func(w *testkit.World) {
			w.Rx.Hears(func(now int) []string {
				if now == 7 || now == 8 { // The first one's third press comes last.
					return presses(testkit.CarKey, 7)(now)
				}
				return append(both(now), presses(testkit.GateRemote, 10)(now)...)
			})
			d := search(w.Owner())
			w.Sleep(12 * time.Second)
			if got := searched(w.Owner()); got.State != "several" || got.Candidate != nil {
				t.Fatalf("%+v", got)
			}
			w.Owner().Refused(409, "invalid_state", "POST", devicePath, "", map[string]any{"discovery_id": d.ID, "name": "Mine"})
		})
	})
}

// A code that changes with every press is only recognized.
func TestT_AChangingCodeIsNotKept(t *testing.T) {
	reading(t, func(w *testkit.World) {
		w.Rx.Hears(presses(testkit.CarKey, 2, 5, 8))
		d := search(w.Owner())
		w.Sleep(12 * time.Second)
		r := register(w.Owner(), d.ID, "My car")
		if r.CodeKept || r.CodeType != "rolling" {
			t.Errorf("%+v", r)
		}
		w.Owner().Refused(409, "invalid_state", "GET", devicePath+"/"+r.ID+"/code", "", nil)
		if disk, err := w.Dump(); err != nil || strings.Contains(disk, "9AB37C55") {
			t.Errorf("the changing part was kept, %v", err)
		}
		// The same one again.
		d = search(w.Owner())
		w.Sleep(12 * time.Second)
		if got := searched(w.Owner()); got.Candidate == nil || got.Candidate.RegisteredAs != "My car" {
			t.Errorf("%+v", got)
		}
		w.Owner().Refused(409, "invalid_state", "POST", devicePath, "", map[string]any{"discovery_id": d.ID, "name": "Again"})
	})
}

// A code that was found and not confirmed is forgotten.
func TestT_WhatIsNotConfirmedIsForgotten(t *testing.T) {
	reading(t, func(w *testkit.World) {
		own := w.Owner()
		w.Rx.Hears(presses(testkit.GateRemote, 2, 5, 8))
		d := search(own)
		w.Sleep(10 * time.Minute)
		if got := searched(own); got.State != "idle" {
			t.Errorf("later %+v", got)
		}
		own.Refused(409, "invalid_state", "POST", devicePath, "", map[string]any{"discovery_id": d.ID, "name": "Mine"})
		d = search(own)
		w.Sleep(3 * time.Second)
		if got := testkit.Want[discovery](own, 200, "DELETE", discoveryPath, "", nil); got.State != "idle" {
			t.Errorf("stopped %+v", got)
		}
		w.Sleep(time.Second)
		if j := own.Job(d.JobID); j.State != "cancelled" {
			t.Errorf("job %+v", j)
		}
		disk, err := w.Dump()
		if err != nil {
			t.Fatal(err)
		}
		noCodes(t, "the journal", disk)
		own.Refused(400, "invalid_parameter", "POST", discoveryPath, "", map[string]any{"frequency_hz": 462_562_500})
	})
}

func TestT_ItCanBeTriedWithoutARadio(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Mode, w.Cfg.Duties = evidence.ModeSimulation, nil
		w.Other = simulated.New(w.Now)
		w.Start()
		defer w.Stop()
		d := search(w.Owner())
		w.Sleep(15 * time.Second)
		if d = searched(w.Owner()); d.State != "found" || !strings.HasPrefix(d.Candidate.Model, "SIM ") {
			t.Fatalf("%+v", d)
		}
		register(w.Owner(), d.ID, "My gate")
		w.Owner().Submit("sensors-1", deviceScan())
		w.Sleep(3 * time.Minute)
		found := false
		for _, one := range devices(w, w.Records()[0].ID) {
			found = found || one.Name == "My gate"
		}
		if !found {
			t.Error("the registered remote was not recognized")
		}
	})
}

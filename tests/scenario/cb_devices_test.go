package scenario

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

const mePath, devicesPath = "/v1/me/device", "/v1/admin/device-logins"

type (
	deviceAsked struct {
		Paused bool
		Pace   int `json:"pace_seconds"`
		Off    []string
	}
	deviceLogin struct {
		ClientID string `json:"client_id"`
		Name     string
		May      string
		LastUsed string `json:"last_used_at"`
		Code     string `json:"code_expires_at"`
		Keys     int
		Unlocked bool
		Sources  []meshSource
		Said     *struct {
			Kind, Version string
			Pace          int `json:"pace_seconds"`
			Paused        bool
			Senses        []map[string]string
		}
		SaidAt  string `json:"said_at"`
		Asked   deviceAsked
		AskedAt string `json:"asked_at"`
	}
)

func devicesOf(c testkit.Caller) map[string]deviceLogin {
	out := map[string]deviceLogin{}
	for _, d := range testkit.Want[struct{ Devices []deviceLogin }](c, 200, "GET", devicesPath, "", nil).Devices {
		out[d.Name] = d
	}
	return out
}

func senses(state ...string) (out []map[string]string) {
	for i := 0; i < len(state); i += 2 {
		out = append(out, map[string]string{"sense": state[i], "state": state[i+1]})
	}
	return out
}

func app(state ...string) map[string]any {
	return map[string]any{"kind": "app", "version": "0.5.0", "pace_seconds": 300, "senses": senses(state...)}
}

// CB. Every device of the owner is there once, with what is known about it, and nothing else is.
func TestCB_EveryDeviceOnce(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		phone, key, _, _ := rooted(w)
		garden := w.As(w.Enroll("garden", "standalone", []string{"report"}, nil).Secret)
		join(garden, "garden-1", "The garden")
		sends(garden, "garden-1", report(w, nil, reached))
		invite(w, "waiting", "report", "observe")
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		manager := w.As(w.Enroll("manager", "standalone", []string{"audit"}, nil).Secret)
		w.Enroll("system", "broker", []string{"observe", "report"}, nil)

		all := devicesOf(w.Owner())
		if len(all) != 3 {
			t.Fatalf("%+v", all)
		}
		if d := all["phone"]; d.May != "owner" || d.Keys != 1 || d.Unlocked || d.LastUsed == "" || d.Said != nil || len(d.Sources) != 0 {
			t.Errorf("%+v", d)
		}
		if d := all["garden"]; d.May != "report" || d.Keys != 0 || len(d.Sources) != 1 || d.Sources[0].Name != "The garden" || d.Sources[0].State != "reporting" {
			t.Errorf("%+v", d)
		}
		if d := all["waiting"]; d.May != "everyday" || d.Code == "" || d.LastUsed != "" {
			t.Errorf("%+v", d)
		}
		unlock(phone, byKey(phone, key, devicesKey(w)))
		if d := devicesOf(manager)["phone"]; !d.Unlocked {
			t.Errorf("%+v", d)
		}
		reader.Refused(403, "forbidden", "GET", devicesPath, "", nil)
		garden.Refused(403, "forbidden", "GET", devicesPath, "", nil)
	})
}

// devicesKey is the ID of the only key.
func devicesKey(w *testkit.World) string { return detailsOf(w.Owner()).Keys[0].ID }

// CB. The station can ask a device for less, and has no way to ask for more.
func TestCB_ItCanOnlyBeAskedForLess(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		made := w.Enroll("phone", "standalone", []string{"report"}, nil)
		phone, askPath := w.As(made.Secret), devicesPath+"/"+made.ID+"/asked"
		if got := testkit.Want[deviceAsked](phone, 200, "PUT", mePath, "", app("wifi", "on", "place", "on", "bluetooth", "cannot", "cellular", "off")); got.Paused || got.Pace != 0 || len(got.Off) != 0 {
			t.Errorf("%+v", got)
		}
		d := devicesOf(w.Owner())["phone"]
		if d.Said == nil || d.Said.Kind != "app" || d.Said.Version != "0.5.0" || d.Said.Pace != 300 || len(d.Said.Senses) != 4 || d.Said.Senses[2]["state"] != "cannot" || d.AskedAt != "" {
			t.Fatalf("%+v", d)
		}
		w.Sleep(time.Minute)
		less := map[string]any{"paused": false, "pace_seconds": 1800, "off": []string{"wifi", "place"}}
		d = testkit.Want[deviceLogin](w.Owner(), 200, "PUT", askPath, "", less)
		if d.Asked.Pace != 1800 || !slices.Equal(d.Asked.Off, []string{"wifi", "place"}) || d.AskedAt <= d.SaidAt {
			t.Errorf("%+v, and the device cannot know it yet", d)
		}
		w.Stop()
		w.Start()
		w.Sleep(time.Minute)
		if got := testkit.Want[deviceAsked](phone, 200, "PUT", mePath, "", app("wifi", "off")); got.Pace != 1800 || len(got.Off) != 2 {
			t.Errorf("%+v after a restart", got)
		}
		if d = devicesOf(w.Owner())["phone"]; d.SaidAt <= d.AskedAt || len(d.Said.Senses) != 1 {
			t.Errorf("%+v", d)
		}

		for _, bad := range []map[string]any{
			{"paused": false, "off": []string{}, "on": []string{"wifi"}},
			{"paused": false, "off": []string{"camera"}},
			{"paused": false, "off": []string{"wifi", "wifi"}},
			{"paused": false, "off": []string{}, "pace_seconds": 1},
			{"paused": false},
			{"off": []string{}},
		} {
			w.Owner().Refused(400, "invalid_parameter", "PUT", askPath, "", bad)
		}
		w.Owner().Refused(404, "not_found", "PUT", devicesPath+"/cli_unknown/asked", "", less)
		system, _ := w.Broker("system")
		w.Owner().Refused(404, "not_found", "PUT", devicesPath+"/"+system.ID+"/asked", "", less)
		phone.Refused(403, "forbidden", "PUT", askPath, "", less)

		// The same again changes nothing, and is no event.
		testkit.Want[deviceLogin](w.Owner(), 200, "PUT", askPath, "", less)
		testkit.Want[deviceLogin](w.Owner(), 200, "PUT", askPath, "", map[string]any{"paused": true, "off": []string{}})
		if events := w.Events("client.asked"); len(events) != 2 || !strings.Contains(string(events[0].Data), made.ID) {
			t.Errorf("%+v", events)
		}
	})
}

// CB. What a device says about itself names no device and nobody.
func TestCB_ItSaysNoName(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		phone := w.As(w.Enroll("phone", "standalone", []string{"report"}, nil).Secret)
		for _, bad := range []map[string]any{
			{"kind": "app", "senses": senses(), "model": "Example 9"},
			{"kind": "app", "senses": senses("wifi", "on"), "version": "0.5 on an Example 9"},
			{"kind": "Example 9", "senses": senses("wifi", "on")},
			{"kind": "app", "senses": senses("camera", "on")},
			{"kind": "app", "senses": senses("wifi", "maybe")},
			{"kind": "app", "senses": senses("wifi", "on", "wifi", "off")},
			{"kind": "app", "senses": senses("wifi", "on"), "pace_seconds": 0},
			{"kind": "app"},
		} {
			phone.Refused(400, "invalid_parameter", "PUT", mePath, "", bad)
		}
		if d := devicesOf(w.Owner())["phone"]; d.Said != nil {
			t.Errorf("%+v", d)
		}
	})
}

// CB. One press ends a lost device with everything that belongs to it, and no other one.
func TestCB_ALostDevice(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		phone, key, id, _ := rooted(w)
		root := unlock(phone, byKey(phone, key, id))
		join(phone, "pocket", "The phone")
		testkit.Want[deviceAsked](phone, 200, "PUT", mePath, "", app("wifi", "on"))
		other := w.As(w.Enroll("garden", "standalone", []string{"report"}, nil).Secret)
		testkit.Want[deviceAsked](other, 200, "PUT", mePath, "", app("wifi", "on"))
		lost := devicesOf(w.Owner())["phone"]
		testkit.Want[deviceLogin](w.Owner(), 200, "PUT", devicesPath+"/"+lost.ClientID+"/asked", "", map[string]any{"paused": true, "off": []string{}})

		testkit.Want[testkit.Client](w.Owner(), 200, "POST", loginsPath+"/"+lost.ClientID+"/revoke", "", nil)
		root.Refused(401, "unauthenticated", "PUT", mePath, "", app("wifi", "on"))
		all := devicesOf(w.Owner())
		if len(all) != 1 || all["garden"].Said == nil {
			t.Errorf("%+v", all)
		}
		if got := detailsOf(w.Owner()); len(got.Keys)+len(got.Sessions) != 0 || len(meshOf(w.Owner()).Sources) != 0 {
			t.Errorf("%+v", got)
		}
		var n int
		if raw, err := w.Dump(); err != nil {
			t.Fatal(err)
		} else if n = strings.Count(raw, `"version":"0.5.0"`); n != 1 {
			t.Errorf("%d descriptions of devices are kept", n)
		}
	})
}

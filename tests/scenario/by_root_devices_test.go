package scenario

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// BY. Ending a login ends its key and its root at once. Removing the last key does not open the station.
func TestBY_ALostPhoneIsLockedOut(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		phone, key, id, _ := rooted(w)
		root := unlock(phone, byKey(phone, key, id))
		tablet := w.As(w.Enroll("tablet", "owner", nil, nil).Secret)
		tabletKey := testkit.NewKey(t)
		mine := unlock(tablet, byCode(setupCode(root, "usual"))) // A further device, by who is root.
		tabletID := addKey(mine, tabletKey, "Tablet")
		tablet.Refused(403, "forbidden", "POST", rootPath+"/unlock", "", byKey(tablet, key, id)) // The key of another login.

		lost := detailsOf(mine)
		if len(lost.Keys) != 2 || len(lost.Sessions) != 2 {
			t.Fatalf("%+v", lost)
		}
		for _, k := range lost.Keys {
			if k.ID == id {
				testkit.Want[testkit.Client](mine, 200, "POST", loginsPath+"/"+k.ClientID+"/revoke", "", nil)
			}
		}
		root.Refused(401, "unauthenticated", "GET", rootPath, "", nil)
		left := detailsOf(mine)
		if len(left.Keys) != 1 || left.Keys[0].ID != tabletID || len(left.Sessions) != 1 {
			t.Errorf("%+v", left)
		}
		testkit.Want[any](mine, 204, "DELETE", rootAdmin+"/keys/"+tabletID, "", nil)
		testkit.Want[any](mine, 204, "DELETE", rootAdmin+"/sessions/"+left.Sessions[0].ID, "", nil)
		mine.Refused(403, "root_needed", "GET", "/v1/admin/devices", "", nil)
		if got := stateOf(tablet); !got.On || !slices.Equal(got.Ways, []string{"code"}) {
			t.Errorf("%+v", got)
		}
	})
}

// BY. Stopping never waits for a fingerprint. Going on does.
func TestBY_TheEmergencyStopNeedsNoRoot(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		phone, key, id, _ := rooted(w)
		testkit.Want[any](phone, 200, "POST", "/v1/admin/emergency-stop", "", nil)
		phone.Refused(403, "root_needed", "DELETE", "/v1/admin/emergency-stop", "", nil)
		testkit.Want[any](unlock(phone, byKey(phone, key, id)), 200, "DELETE", "/v1/admin/emergency-stop", "", nil)
	})
}

// BY. A login with fewer rights can become root with a key of its own. A broker, its agents and MCP never can.
func TestBY_WhoCanBeRoot(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.MCP.Enabled = true
		w.Start()
		defer w.Stop()
		_, _, _, codes := rooted(w)
		made := w.Enroll("app", "standalone", []string{"observe"}, nil)
		app, key := w.As(made.Secret), testkit.NewKey(t)
		app.Refused(403, "forbidden", "GET", "/v1/admin/devices", "", nil)
		app.Refused(403, "forbidden", "POST", "/v1/admin/emergency-stop", "", nil)
		root := unlock(app, byCode(codes[0]))
		id := addKey(root, key, "App")
		app.Refused(403, "root_needed", "GET", "/v1/admin/devices", "", nil)
		testkit.Want[any](app, 200, "POST", "/v1/admin/emergency-stop", "", nil)
		token := testkit.Want[struct{ Token string }](app, 200, "POST", rootPath+"/unlock", "", byKey(app, key, id)).Token
		testkit.Want[any](app.WithRoot(token), 200, "DELETE", "/v1/admin/emergency-stop", "", nil)

		_, broker := w.Broker("system")
		agent := w.As(broker.Mint("mint-0001", testkit.ForRun("run", "observe", "submit")).Token)
		for _, c := range []testkit.Caller{broker, agent} {
			c.Refused(403, "forbidden", "GET", rootPath, "", nil)
			c.Refused(403, "forbidden", "POST", rootPath+"/unlock", "", byCode(codes[1]))
			c.WithRoot(token).Refused(403, "forbidden", "GET", "/v1/admin/devices", "", nil)
		}
		answer := w.Agent(made.Secret).Post("tools/list", "", map[string]any{}, func(r *http.Request) { r.Header.Set("AetherRF-Root", token) })
		if body := answer.Body.String(); answer.Code != 200 || !strings.Contains(body, `"name":"aetherrf_get_status"`) || strings.Contains(body, `"name":"aetherrf_submit_scan"`) {
			t.Errorf("%d, and the token for root changed what the agent may do", answer.Code)
		}
	})
}

// BY. When everything is lost, the station's own computer opens it again. What happened is in the events.
func TestBY_ResetAtTheStation(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		phone, key, id, codes := rooted(w)
		root := unlock(phone, byKey(phone, key, id))
		testkit.Want[any](w.Owner(), 204, "DELETE", rootAdmin, "", nil)
		if got := detailsOf(w.Owner()); got.On || len(got.Keys)+len(got.Sessions)+got.CodesLeft != 0 {
			t.Errorf("%+v", got)
		}
		if got := stateOf(root); got.On || got.Unlocked {
			t.Errorf("%+v", got)
		}
		phone.Refused(403, "forbidden", "POST", rootPath+"/unlock", "", byCode(codes[0]))
		testkit.Want[testkit.Client](phone, 201, "POST", loginsPath, "", newLogin)

		var what []string
		for _, e := range w.Events("root.changed") {
			what = append(what, string(e.Data))
		}
		for i, change := range []string{"key_added", "codes_made", "on", "off"} {
			if len(what) != 4 || !strings.Contains(what[i], `"`+change+`"`) {
				t.Fatalf("%v", what)
			}
		}
		if n := len(w.Events("root.unlocked")); n != 2 {
			t.Errorf("%d unlocked", n)
		}
		if n := len(w.Events("root.locked")); n != 1 {
			t.Errorf("%d locked", n)
		}
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		for _, e := range testkit.Want[testkit.EventPage](reader, 200, "GET", "/v1/events?limit=1000", "", nil).Events {
			if strings.HasPrefix(e.Type, "root.") {
				t.Errorf("a login that only reads sees %+v", e)
			}
		}
	})
}

// BY. In a browser it is a passkey, which works only at the address it was made for and with a finger or PIN.
func TestBY_APasskeyInTheBrowser(t *testing.T) {
	world(t, func(w *testkit.World) {
		const name, page = "my-pc.example.net", "https://my-pc.example.net"
		w.Cfg.Network = config.Network{Addresses: []string{page + "/"}}
		w.Start()
		defer w.Stop()
		plain, _, _, _ := rooted(w)
		phone, key := plain.From(page), testkit.NewKey(t)
		if !stateAt(phone, page).PasskeysHere {
			t.Error("no passkeys at a configured address")
		}
		for _, elsewhere := range []string{"https://evil.example.net", "https://192.168.1.20:8443", "http://127.0.0.1:8437", "http://" + name} {
			if stateAt(phone, elsewhere).PasskeysHere {
				t.Errorf("passkeys at %s", elsewhere)
			}
		}
		root := unlock(phone, byCode(setupCode(w.Owner(), "usual")))
		q := challengeFor(root, "enroll")
		made := func(q challenge, origin string) map[string]any {
			return map[string]any{"kind": "passkey", "name": "Browser", "challenge_id": q.ID, "credential": key.Made(name, origin, q.Passkey.Challenge)}
		}
		root.Refused(400, "invalid_parameter", "POST", rootAdmin+"/keys", "", made(q, "https://evil.example.net"))
		q = challengeFor(root, "enroll")
		testkit.Want[any](root, 201, "POST", rootAdmin+"/keys", "", made(q, page))
		w.Stop()
		w.Start()

		used := func(origin string, checked bool) map[string]any {
			q := challengeFor(phone, "unlock")
			return map[string]any{"way": "passkey", "challenge_id": q.ID, "credential": key.Used(name, origin, q.Passkey.Challenge, checked)}
		}
		if got := stateAt(phone, page).Ways; !slices.Contains(got, "passkey") {
			t.Errorf("%v", got)
		}
		phone.Refused(403, "forbidden", "POST", rootPath+"/unlock", "", used("https://evil.example.net", true))
		phone.Refused(403, "forbidden", "POST", rootPath+"/unlock", "", used(page, false))
		root = unlock(phone, used(page, true))
		if got := detailsOf(root); len(got.Keys) != 2 || got.Keys[1].Address != name {
			t.Errorf("%+v", got)
		}
	})
}

// BY. A key that is removed ends what it had unlocked, at once.
func TestBY_ARemovedKeyEndsItsRoot(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		phone, key, id, _ := rooted(w)
		root := unlock(phone, byKey(phone, key, id))
		testkit.Want[any](w.Owner(), 204, "DELETE", rootAdmin+"/keys/"+id, "", nil)
		root.Refused(403, "root_needed", "GET", "/v1/admin/devices", "", nil)
	})
}

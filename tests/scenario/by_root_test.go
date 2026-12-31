package scenario

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

const rootPath, rootAdmin = "/v1/root", "/v1/admin/root"

type rootState struct {
	On, Unlocked bool
	Until        string
	Ways         []string
	PasskeysHere bool `json:"passkeys_here"`
}

type rootDetails struct {
	On   bool
	Keys []struct {
		ID, Kind, Name, Address string
		ClientID                string `json:"client_id"`
	}
	Sessions []struct {
		ID, Way  string
		ClientID string `json:"client_id"`
	}
	CodesLeft int `json:"codes_left"`
}

type challenge struct {
	ID      string `json:"challenge_id"`
	Sign    string
	Passkey struct{ Challenge, RPID string }
}

func stateOf(c testkit.Caller) rootState {
	return testkit.Want[rootState](c, 200, "GET", rootPath, "", nil)
}

func stateAt(c testkit.Caller, page string) rootState {
	return testkit.Want[rootState](c, 200, "GET", rootPath+"?at="+url.QueryEscape(page), "", nil)
}

func detailsOf(c testkit.Caller) rootDetails {
	return testkit.Want[rootDetails](c, 200, "GET", rootAdmin, "", nil)
}

func challengeFor(c testkit.Caller, purpose string) challenge {
	return testkit.Want[challenge](c, 200, "POST", rootPath+"/challenge", "", map[string]any{"purpose": purpose})
}

func setupCode(c testkit.Caller, lasts string) string {
	return testkit.Want[struct{ Code string }](c, 201, "POST", rootAdmin+"/setup-code", "", map[string]any{"lasts": lasts}).Code
}

// unlock proves root and returns c with it.
func unlock(c testkit.Caller, proof map[string]any) testkit.Caller {
	return c.WithRoot(testkit.Want[struct{ Token string }](c, 200, "POST", rootPath+"/unlock", "", proof).Token)
}

func byCode(code string) map[string]any { return map[string]any{"way": "code", "code": code} }

func recoveryCodes(c testkit.Caller) []string {
	return testkit.Want[struct{ Codes []string }](c, 201, "POST", rootAdmin+"/recovery-codes", "", map[string]any{"replace": true}).Codes
}

// addKey keeps a key of the login of c, which has root, and returns its ID.
func addKey(c testkit.Caller, k *testkit.Key, name string) string {
	q := challengeFor(c, "enroll")
	return testkit.Want[struct{ ID string }](c, 201, "POST", rootAdmin+"/keys", "", map[string]any{
		"kind": "device_key", "name": name, "challenge_id": q.ID, "public_key": k.Public(), "signature": k.Sign(q.Sign)}).ID
}

func byKey(c testkit.Caller, k *testkit.Key, id string) map[string]any {
	q := challengeFor(c, "unlock")
	return map[string]any{"way": "device_key", "key_id": id, "challenge_id": q.ID, "signature": k.Sign(q.Sign)}
}

// rooted is a station with root on, set up from an owner's phone as the documents say.
func rooted(w *testkit.World) (phone testkit.Caller, key *testkit.Key, keyID string, codes []string) {
	phone, key = w.As(w.Enroll("phone", "owner", nil, nil).Secret), testkit.NewKey(w.T)
	root := unlock(phone, byCode(setupCode(w.Owner(), "usual")))
	keyID, codes = addKey(root, key, "My phone"), recoveryCodes(root)
	testkit.Want[rootDetails](root, 200, "POST", rootAdmin, "", nil)
	testkit.Want[any](root, 204, "POST", rootPath+"/lock", "", nil)
	return phone, key, keyID, codes
}

var newLogin = map[string]any{"name": "tablet", "kind": "standalone", "level": "read"}

// BY. Until somebody at the station sets it up, nothing changes, and nobody else can begin.
func TestBY_NothingChangesUntilItIsSetUp(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		phone := w.As(w.Enroll("phone", "owner", nil, nil).Secret)
		if got := stateOf(phone); got.On || got.Unlocked {
			t.Errorf("%+v", got)
		}
		testkit.Want[testkit.Client](phone, 201, "POST", loginsPath, "", newLogin)
		phone.Refused(403, "root_needed", "POST", rootAdmin+"/recovery-codes", "", map[string]any{"replace": true})
		phone.Refused(403, "root_needed", "POST", rootAdmin+"/setup-code", "", map[string]any{"lasts": "usual"})
		w.Owner().Refused(409, "invalid_state", "POST", rootAdmin, "", nil) // Nobody could get back in.
		if got := stateOf(w.Owner()); got.On || !got.Unlocked {
			t.Errorf("%+v on the socket", got)
		}

		code := setupCode(w.Owner(), "usual")
		root := unlock(phone, byCode(code))
		phone.Refused(403, "forbidden", "POST", rootPath+"/unlock", "", byCode(code)) // It works once.
		recoveryCodes(root)
		phone.Refused(403, "root_needed", "POST", rootAdmin, "", nil)
		testkit.Want[rootDetails](root, 200, "POST", rootAdmin, "", nil)
		phone.Refused(403, "root_needed", "POST", loginsPath, "", newLogin)
	})
}

// BY. With root on, a login is an everyday one until its owner proves who they are, and for 15 minutes.
func TestBY_RootIsUnlockedForAWhile(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		phone, key, id, _ := rooted(w)
		if got := stateOf(phone); !got.On || got.Unlocked || len(got.Ways) != 2 {
			t.Errorf("%+v", got)
		}
		for path, method := range map[string]string{
			loginsPath: "POST", "/v1/admin/agent-access": "PUT", "/v1/admin/limits": "PUT", "/v1/admin/retention": "PUT",
			"/v1/admin/devices": "GET", "/v1/admin/people": "POST", "/v1/admin/tool-servers/x": "PUT", rootAdmin: "DELETE",
		} {
			phone.Refused(403, "root_needed", method, path, "", nil)
		}
		// Everyday work goes on.
		phone.Submit("scan-0001", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		testkit.Want[any](phone, 200, "PUT", "/v1/admin/ui-settings", "", map[string]any{"advanced_rf_controls": true})

		proof := byKey(phone, key, id)
		root := unlock(phone, proof)
		phone.Refused(409, "invalid_state", "POST", rootPath+"/unlock", "", proof) // Seen by somebody, it is worth nothing.
		if got := stateOf(root); !got.Unlocked || got.Until == "" {
			t.Errorf("%+v", got)
		}
		testkit.Want[testkit.Client](root, 201, "POST", loginsPath, "", newLogin)
		phone.Refused(403, "root_needed", "POST", loginsPath, "", newLogin)

		other := w.As(w.Enroll("other", "owner", nil, nil).Secret)
		stolen := unlock(phone, byKey(phone, key, id))
		_ = stolen
		token := testkit.Want[struct{ Token string }](phone, 200, "POST", rootPath+"/unlock", "", byKey(phone, key, id)).Token
		other.WithRoot(token).Refused(403, "root_needed", "GET", "/v1/admin/devices", "", nil)

		w.Sleep(15*time.Minute + time.Second)
		root.Refused(403, "root_needed", "GET", "/v1/admin/devices", "", nil)

		q := challengeFor(phone, "unlock")
		w.Sleep(61 * time.Second)
		phone.Refused(409, "invalid_state", "POST", rootPath+"/unlock", "", map[string]any{
			"way": "device_key", "key_id": id, "challenge_id": q.ID, "signature": key.Sign(q.Sign)})
		// A signature for adding a key does not unlock, and one of another key does nothing.
		q = challengeFor(phone, "enroll")
		phone.Refused(409, "invalid_state", "POST", rootPath+"/unlock", "", map[string]any{
			"way": "device_key", "key_id": id, "challenge_id": q.ID, "signature": key.Sign(q.Sign)})
		phone.Refused(403, "forbidden", "POST", rootPath+"/unlock", "", byKey(phone, testkit.NewKey(t), id))
	})
}

// BY. The page on the station's own computer is unlocked for longer, and only the socket can do that.
func TestBY_ADayAtTheStation(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		phone, key, id, _ := rooted(w)
		root := unlock(phone, byKey(phone, key, id))
		root.Refused(403, "forbidden", "POST", rootAdmin+"/setup-code", "", map[string]any{"lasts": "day"})
		desk := w.As(w.Enroll("desk", "owner", nil, nil).Secret)
		day := unlock(desk, byCode(setupCode(w.Owner(), "day")))
		w.Sleep(11 * time.Hour)
		detailsOf(day)
		testkit.Want[testkit.Client](day, 201, "POST", loginsPath, "", newLogin)
		w.Sleep(61 * time.Minute)
		day.Refused(403, "root_needed", "GET", "/v1/admin/devices", "", nil)
		late := setupCode(w.Owner(), "usual")
		w.Sleep(16 * time.Minute)
		desk.Refused(403, "forbidden", "POST", rootPath+"/unlock", "", byCode(late))
	})
}

// BY. A recovery code works once, also over a restart, which ends every session and leaves root on.
func TestBY_RecoveryCodes(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		phone, key, id, codes := rooted(w)
		if len(codes) != 10 {
			t.Fatalf("%d codes", len(codes))
		}
		// Typed by hand, without the hyphens and in another case.
		root := unlock(phone, byCode(" "+strings.ToUpper(strings.ReplaceAll(codes[0], "-", " "))))
		if got := detailsOf(root); !got.On || got.CodesLeft != 9 || len(got.Keys) != 1 || len(got.Sessions) != 1 {
			t.Errorf("%+v", got)
		}
		w.Stop()
		w.Start()
		root.Refused(403, "root_needed", "GET", "/v1/admin/devices", "", nil)
		phone.Refused(403, "forbidden", "POST", rootPath+"/unlock", "", byCode(codes[0]))
		root = unlock(phone, byKey(phone, key, id))
		root.Refused(409, "invalid_state", "POST", rootAdmin+"/recovery-codes", "", map[string]any{"replace": false})
		fresh := recoveryCodes(root)
		phone.Refused(403, "forbidden", "POST", rootPath+"/unlock", "", byCode(codes[1]))
		unlock(phone, byCode(fresh[1]))

		raw, err := w.Dump()
		if err != nil {
			t.Fatal(err)
		}
		for _, secret := range append(append(codes, fresh...), strings.ReplaceAll(fresh[2], "-", "")) {
			if strings.Contains(raw+w.Logged(), secret) {
				t.Error("a recovery code is in the journal or in the log")
			}
		}
	})
}

// BY. Wrong attempts have to wait longer and longer, and keep nobody else out who has a key.
func TestBY_WrongAttemptsWait(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		phone, key, id, codes := rooted(w)
		thief := w.As(w.Enroll("stolen", "owner", nil, nil).Secret)
		wrong := func(n int) map[string]any { return byCode(fmt.Sprintf("aaaa-bbbb-cccc-%04d", n)) }
		for i := range 5 {
			thief.Refused(403, "forbidden", "POST", rootPath+"/unlock", "", wrong(i))
		}
		thief.Refused(429, "too_many_attempts", "POST", rootPath+"/unlock", "", byCode(codes[0])) // Also a right one.
		phone.Refused(429, "too_many_attempts", "POST", rootPath+"/unlock", "", byCode(codes[0])) // Codes wait for all.
		unlock(phone, byKey(phone, key, id))
		wait := time.Second
		for i := range 12 {
			w.Sleep(wait + time.Millisecond)
			thief.Refused(403, "forbidden", "POST", rootPath+"/unlock", "", wrong(i))
			thief.Refused(429, "too_many_attempts", "POST", rootPath+"/unlock", "", wrong(i))
			wait = min(2*wait, 15*time.Minute)
		}
		w.Sleep(wait + time.Millisecond)
		unlock(phone, byCode(codes[0]))
		if e := w.Events("root.refused"); len(e) != 3 || e[0].ClientID == "" {
			t.Errorf("%+v", e)
		}
	})
}

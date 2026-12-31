package scenario

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

type (
	phoneAsked struct {
		ID   string `json:"request_id"`
		Kind string
		Tap  bool
		For  string
		Look *struct {
			Senses    []string
			NewerThan time.Time `json:"newer_than"`
		}
		Find *struct {
			Every int `json:"every_seconds"`
			Ring  int
		}
		Until  time.Time
		State  string
		Open   bool
		Reason string
		Answer string
	}
	phoneReplied struct {
		Open    bool
		Request *phoneAsked
	}
	phoneFix struct {
		Latitude, Longitude float64
		Battery             int `json:"battery_percent"`
	}
	phoneSearch struct {
		Searching bool
		Request   *phoneAsked
		Found     *phoneFix
		From      string
	}
	deviceAnswer struct {
		Name    string
		Trusted bool
	}
)

const requestsPath, lastPath = mePath + "/requests", mePath + "/last-place"

func offering(kinds ...string) map[string]any {
	said, list := app("wifi", "on", "bluetooth", "cannot", "cellular", "off"), []map[string]string{}
	for i := 0; i < len(kinds); i += 2 {
		list = append(list, map[string]string{"offer": kinds[i], "how": kinds[i+1]})
	}
	said["offers"] = list
	return said
}

func tells(phone testkit.Caller, said map[string]any) deviceAnswer {
	return testkit.Want[deviceAnswer](phone, 200, "PUT", mePath, "", said)
}

func pending(phone testkit.Caller) []phoneAsked {
	return testkit.Want[struct{ Requests []phoneAsked }](phone, 200, "GET", requestsPath, "", nil).Requests
}

func answers(phone testkit.Caller, id string, body map[string]any) phoneReplied {
	return testkit.Want[phoneReplied](phone, 200, "POST", requestsPath+"/"+id, "", body)
}

func exactly(w *testkit.World, more map[string]any) map[string]any {
	at := map[string]any{"latitude": 51.4779, "longitude": -0.0015, "accuracy_m": 12, "found_at": w.Now().UTC().Format(time.RFC3339Nano)}
	for k, v := range more {
		at[k] = v
	}
	return at
}

var anyLook = map[string]any{"kind": "look"}

// askable is a station with root on, and a phone that can only report. root is an owner who unlocked it.
func askable(w *testkit.World) (root, everyday, phone testkit.Caller, id string) {
	everyday, key, keyID, _ := rooted(w)
	made := w.Enroll("whisper", "standalone", []string{"report"}, nil)
	return unlock(everyday, byKey(everyday, key, keyID)), everyday, w.As(made.Secret), made.ID
}

func trust(root testkit.Caller, id string, on bool) {
	testkit.Want[deviceLogin](root, 200, "PUT", devicesPath+"/"+id+"/trust", "", map[string]any{"trusted": on})
}

// CC. A trusted phone looks again without a tap, and any other one asks its person.
func TestCC_LookAgain(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		root, everyday, phone, id := askable(w)
		ask := "/v1/device-logins/" + id + "/requests"
		if got := tells(phone, app("wifi", "on")); got.Name != "whisper" || got.Trusted {
			t.Errorf("%+v", got)
		}
		everyday.Refused(409, "invalid_state", "POST", ask, "", anyLook) // It offers nothing.
		tells(phone, offering("look", "itself"))

		made := testkit.Want[phoneAsked](everyday, 201, "POST", ask, "", anyLook)
		if !made.Tap || made.State != "waiting" || made.For != "owner" || !slices.Equal(made.Look.Senses, []string{"wifi", "bluetooth"}) {
			t.Fatalf("%+v", made)
		}
		if again := testkit.Want[phoneAsked](everyday, 200, "POST", ask, "", anyLook); again.ID != made.ID {
			t.Errorf("%+v is one more", again)
		}
		if got := pending(phone); len(got) != 1 || got[0].ID != made.ID {
			t.Fatalf("%+v", got)
		}
		if got := answers(phone, made.ID, map[string]any{"state": "taken"}); !got.Open || got.Request == nil || got.Request.ID != made.ID {
			t.Errorf("%+v", got)
		}
		phone.Refused(400, "invalid_parameter", "POST", requestsPath+"/"+made.ID, "", map[string]any{"state": "done"})
		phone.Refused(400, "invalid_parameter", "POST", requestsPath+"/"+made.ID, "", map[string]any{"state": "done", "looked_at": w.Now().Add(-time.Hour).UTC().Format(time.RFC3339)})
		done := map[string]any{"state": "done", "looked_at": w.Now().UTC().Format(time.RFC3339)}
		for range 2 { // The second is for a reply that was lost.
			if got := answers(phone, made.ID, done); got.Open || got.Request != nil {
				t.Errorf("%+v", got)
			}
		}
		if got := testkit.Want[phoneAsked](everyday, 200, "POST", ask, "", anyLook); got.State != "done" || got.ID != made.ID {
			t.Errorf("%+v, although it just looked", got)
		}

		w.Sleep(3 * time.Minute)
		everyday.Refused(403, "root_needed", "PUT", devicesPath+"/"+id+"/trust", "", map[string]any{"trusted": true})
		trust(root, id, true)
		if got := tells(phone, offering("look", "itself")); !got.Trusted {
			t.Errorf("%+v", got)
		}
		if got := testkit.Want[phoneAsked](everyday, 201, "POST", ask, "", anyLook); got.Tap {
			t.Errorf("%+v needs a tap", got)
		}
		// Either side takes it back at once.
		trust(root, id, false)
		open := testkit.Want[struct{ Requests []phoneAsked }](everyday, 200, "GET", ask, "", nil).Requests
		if len(pending(phone)) != 0 || open[0].State != "ended" || open[0].Reason != "trust_ended" {
			t.Errorf("%+v", open)
		}
		phone.Refused(409, "invalid_state", "POST", requestsPath+"/"+open[0].ID, "", done)
		trust(root, id, true)
		tells(phone, offering("look", "tap"))
		if got := testkit.Want[phoneAsked](everyday, 201, "POST", ask, "", anyLook); !got.Tap {
			t.Errorf("%+v needs no tap", got)
		}
		if n := len(w.Events("client.trusted")); n != 3 {
			t.Errorf("%d events", n)
		}
	})
}

// CC. A phone that does not answer is not a phone that found nothing, and a request does not wait for ever.
func TestCC_ASilentPhone(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		_, everyday, phone, id := askable(w)
		ask := "/v1/device-logins/" + id + "/requests"
		tells(phone, offering("look", "tap", "ask", "tap", "show", "tap"))
		made := testkit.Want[phoneAsked](everyday, 201, "POST", ask, "", anyLook)
		w.Stop()
		w.Start()
		if got := pending(phone); len(got) != 1 || got[0].ID != made.ID {
			t.Errorf("%+v after a restart", got)
		}
		w.Sleep(61 * time.Minute)
		got := testkit.Want[struct{ Requests []phoneAsked }](everyday, 200, "GET", ask, "", nil).Requests
		if len(got) != 1 || got[0].State != "ended" || got[0].Reason != "too_late" || len(pending(phone)) != 0 {
			t.Errorf("%+v", got)
		}

		question := map[string]any{"kind": "ask", "ask": map[string]any{"question": "receive_here", "frequency_hz": 98_500_000}}
		asks := testkit.Want[phoneAsked](everyday, 201, "POST", ask, "", question)
		phone.Refused(400, "invalid_parameter", "POST", requestsPath+"/"+asks.ID, "", map[string]any{"state": "done"})
		answers(phone, asks.ID, map[string]any{"state": "done", "answer": "yes"})
		show := map[string]any{"kind": "show", "show": map[string]any{"screen": "map"}}
		shows := testkit.Want[phoneAsked](everyday, 201, "POST", ask, "", show)
		answers(phone, shows.ID, map[string]any{"state": "cannot", "reason": "not_open"})
		got = testkit.Want[struct{ Requests []phoneAsked }](everyday, 200, "GET", ask, "", nil).Requests
		if got[1].Answer != "yes" || got[0].State != "cannot" || got[0].Reason != "not_open" {
			t.Errorf("%+v", got)
		}
		looks := testkit.Want[phoneAsked](everyday, 201, "POST", ask, "", anyLook)
		answers(phone, looks.ID, map[string]any{"state": "cannot", "reason": "try_later"})
		if again := testkit.Want[phoneAsked](everyday, 201, "POST", ask, "", anyLook); again.ID == looks.ID {
			t.Error("a phone that could not look counts as one that just looked")
		} else {
			answers(phone, again.ID, map[string]any{"state": "refused"})
		}
		for _, bad := range []map[string]any{
			{"kind": "find"}, {"kind": "run"}, {"kind": "look", "show": map[string]any{"screen": "map"}}, {"kind": "ask"},
			{"kind": "ask", "ask": map[string]any{"question": "Who are you?", "frequency_hz": 98_500_000}},
			{"kind": "show", "show": map[string]any{"screen": "https://example.com"}}, {"kind": "show", "show": map[string]any{"screen": "record"}},
			{"kind": "look", "look": map[string]any{"senses": []string{"camera"}}}, {"kind": "look", "text": "Hello"},
		} {
			everyday.Refused(400, "invalid_parameter", "POST", ask, "", bad)
		}
		everyday.Refused(404, "not_found", "POST", ask, "", map[string]any{"kind": "show", "show": map[string]any{"screen": "record", "observation_id": "obs_unknown"}})
		everyday.Refused(409, "invalid_state", "POST", ask, "", map[string]any{"kind": "look", "look": map[string]any{"senses": []string{"cellular"}}}) // It is off there.
		for i := range 8 {
			question["ask"].(map[string]any)["frequency_hz"] = 100_000_000 + i
			testkit.Want[phoneAsked](everyday, 201, "POST", ask, "", question)
		}
		everyday.Refused(409, "invalid_state", "POST", ask, "", question)
		testkit.Want[deviceLogin](everyday, 200, "PUT", devicesPath+"/"+id+"/asked", "", map[string]any{"paused": true, "off": []string{}})
		everyday.Refused(409, "invalid_state", "POST", ask, "", anyLook)
	})
}

// CC. Nobody but an owner asks a phone, and a phone answers only for itself.
func TestCC_OnlyItsOwner(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		_, everyday, phone, id := askable(w)
		ask := "/v1/device-logins/" + id + "/requests"
		tells(phone, offering("look", "tap"))
		made := testkit.Want[phoneAsked](everyday, 201, "POST", ask, "", anyLook)
		other := w.As(w.Enroll("garden", "standalone", []string{"report"}, nil).Secret)
		trusted := w.As(w.Enroll("trusted", "standalone", []string{"observe", "audit", "manage", "discuss", "locate", "report"}, nil).Secret)
		for _, c := range []testkit.Caller{phone, other, trusted} {
			c.Refused(403, "forbidden", "POST", ask, "", anyLook)
			c.Refused(403, "forbidden", "GET", ask, "", nil)
			c.Refused(403, "forbidden", "GET", devicesPath+"/"+id+"/find", "", nil)
		}
		other.Refused(404, "not_found", "POST", requestsPath+"/"+made.ID, "", map[string]any{"state": "taken"})
		if got := pending(other); len(got) != 0 {
			t.Errorf("%+v", got)
		}
		for _, bad := range [][]string{{"look", "always"}, {"find", "tap"}, {"show", "itself"}, {"record_sound", "itself"}, {"look", "tap", "look", "itself"}} {
			phone.Refused(400, "invalid_parameter", "PUT", mePath, "", offering(bad...))
		}
	})
}

// CC. A login of another kind may ask a phone while it has unlocked root, and neither before nor afterwards.
func TestCC_WhoUnlockedRootMayAsk(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		_, _, phone, id := askable(w)
		ask := "/v1/device-logins/" + id + "/requests"
		tells(phone, offering("look", "tap"))
		manager := w.As(w.Enroll("tablet", "standalone", []string{"observe", "audit", "manage"}, nil).Secret)
		refused := func(when string) {
			manager.Refused(403, "forbidden", "POST", ask, "", anyLook)
			manager.Refused(403, "forbidden", "GET", ask, "", nil)
			if n := len(pending(phone)); n != 0 {
				t.Errorf("%s: %d requests", when, n)
			}
		}
		refused("locked")
		root := unlock(manager, byCode(setupCode(w.Owner(), "usual")))
		if got := testkit.Want[phoneAsked](root, 201, "POST", ask, "", anyLook); got.For != "owner" {
			t.Errorf("%+v", got)
		}
		answers(phone, pending(phone)[0].ID, map[string]any{"state": "refused"})
		refused("without the proof")
		w.Sleep(16 * time.Minute)
		if status, _ := root.Call("POST", ask, "", anyLook); status != 403 || len(pending(phone)) != 0 {
			t.Errorf("after root ended: %d", status)
		}
	})
}

// CC. A phone that waits gets a request at once, and the end of its login too.
func TestCC_AnswerAtOnce(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		root, everyday, phone, id := askable(w)
		tells(phone, offering("look", "tap"))
		wait := func(seconds string) <-chan []byte {
			out := make(chan []byte, 1)
			go func() { _, body := phone.Call("GET", requestsPath+"?wait_seconds="+seconds, "", nil); out <- body }()
			w.Sleep(time.Second)
			return out
		}
		phone.Refused(400, "invalid_parameter", "GET", requestsPath+"?wait_seconds=301", "", nil)
		start := w.Now()
		older := wait("300")
		newer := wait("300")
		if got := string(<-older); !strings.Contains(got, `"requests":[]`) {
			t.Errorf("the older one got %s", got)
		}
		testkit.Want[phoneAsked](everyday, 201, "POST", "/v1/device-logins/"+id+"/requests", "", anyLook)
		if got := string(<-newer); !strings.Contains(got, `"kind":"look"`) || w.Now().Sub(start) > 10*time.Second {
			t.Errorf("%s after %s", got, w.Now().Sub(start))
		}
		answers(phone, pending(phone)[0].ID, map[string]any{"state": "taken"})
		start = w.Now()
		if <-wait("60"); w.Now().Sub(start) < 59*time.Second {
			t.Errorf("what it took already ended the wait after %s", w.Now().Sub(start))
		}
		last := wait("300")
		testkit.Want[testkit.Client](root, 200, "POST", loginsPath+"/"+id+"/revoke", "", nil)
		if got := string(<-last); !strings.Contains(got, "unauthenticated") {
			t.Errorf("%s", got)
		}
	})
}

package scenario

import (
	"net/http"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// service is a login of a system that runs agents, such as Mycelis.
func service(w *testkit.World, name string, scopes ...string) (testkit.Client, testkit.Caller) {
	c := w.Enroll(name, "broker", append([]string{"observe", "discuss"}, scopes...), []string{"fm_baseline"})
	return c, w.As(c.Secret)
}

// AG. Waiting ends with the answer, or with its time, and never with the answer of someone else.
func TestAG_WaitingForAnAnswer(t *testing.T) {
	s := says(testkit.ModelSay{Text: "It took me a while [1].", Wait: 30 * time.Second})
	discussing(t, s, func(w *testkit.World) {
		_, own := service(w, "mycelis")
		_, other := service(w, "other")
		d := testkit.Want[discussion](own, http.StatusAccepted, "POST", discussPath, "", question("Hello?", nil))
		at := w.Now()
		path := discussPath + "/" + d.ID + "?wait_seconds="
		if got := testkit.Want[discussion](own, 200, "GET", path+"20", "", nil); got.State != "answering" || w.Now().Sub(at) != 20*time.Second {
			t.Errorf("%s after %v", got.State, w.Now().Sub(at))
		}
		if got := testkit.Want[discussion](own, 200, "GET", path+"20", "", nil); got.State != "answered" || w.Now().Sub(at) > 32*time.Second {
			t.Errorf("%s after %v", got.State, w.Now().Sub(at))
		}
		at = w.Now()
		if got := testkit.Want[discussion](own, 200, "GET", path+"20", "", nil); got.State != "answered" || w.Now() != at {
			t.Error("it waited for an answer that is there")
		}
		other.Refused(404, "not_found", "GET", path+"20", "", nil)
		for _, bad := range []string{"21", "-1", "x"} {
			own.Refused(400, "invalid_parameter", "GET", path+bad, "", nil)
		}
	})
}

// AG. Someone who loses access while waiting gets nothing.
func TestAG_RevokedWhileWaiting(t *testing.T) {
	s := says(testkit.ModelSay{Text: "A secret [1].", Wait: 30 * time.Second})
	discussing(t, s, func(w *testkit.World) {
		who, own := service(w, "mycelis")
		d := testkit.Want[discussion](own, http.StatusAccepted, "POST", discussPath, "", question("Hello?", nil))
		got := make(chan int, 1)
		go func() {
			code, _ := own.Call("GET", discussPath+"/"+d.ID+"?wait_seconds=20", "", nil)
			got <- code
		}()
		w.Sleep(5 * time.Second)
		w.Owner().Call("POST", "/v1/admin/clients/"+who.ID+"/revoke", "", nil)
		if code := <-got; code != http.StatusUnauthorized {
			t.Errorf("got %d", code)
		}
	})
}

// AG. A lost reply never leads to a second question or a second scan, also after a restart.
func TestAG_AskingAgainAsksOnce(t *testing.T) {
	s := says(uses("start_scan", lookAgain), testkit.ModelSay{Text: "I looked [3]."})
	discussing(t, s, func(w *testkit.World) {
		_, own := service(w, "mycelis", "submit")
		_, other := service(w, "other", "submit")
		d := testkit.Want[discussion](own, http.StatusAccepted, "POST", discussPath, "ask-00001", allowed("Look!"))
		// While it is being answered, and not a 409.
		if again := testkit.Want[discussion](own, 200, "POST", discussPath, "ask-00001", allowed("Look!")); again.ID != d.ID {
			t.Errorf("%s is not %s", again.ID, d.ID)
		}
		ended(w, own, d.ID)
		w.Stop()
		w.Start()
		again := testkit.Want[discussion](own, 200, "POST", discussPath, "ask-00001", allowed("Look!"))
		if again.ID != d.ID || again.State != "answered" || len(s.asks()) != 2 || len(scans(w)) != 1 {
			t.Errorf("%+v, %d requests, %d scans", again, len(s.asks()), len(scans(w)))
		}
		own.Refused(409, "idempotency_conflict", "POST", discussPath, "ask-00001", question("Look!", nil))
		own.Refused(400, "invalid_parameter", "POST", discussPath, "short", question("Look!", nil))

		more := discussPath + "/" + d.ID + "/questions"
		testkit.Want[discussion](own, http.StatusAccepted, "POST", more, "ask-00002", map[string]any{"question": "And?"})
		ended(w, own, d.ID)
		if again := testkit.Want[discussion](own, 200, "POST", more, "ask-00002", map[string]any{"question": "And?"}); len(again.Turns) != 2 {
			t.Errorf("%d questions", len(again.Turns))
		}
		// The key belongs to who used it.
		mine := testkit.Want[discussion](other, http.StatusAccepted, "POST", discussPath, "ask-00001", allowed("Look!"))
		if mine.ID == d.ID {
			t.Error("a key of someone else led to their discussion")
		}
		ended(w, other, mine.ID)
		testkit.Want[struct{}](own, http.StatusNoContent, "DELETE", discussPath+"/"+d.ID, "", nil)
		own.Refused(404, "not_found", "POST", discussPath, "ask-00001", allowed("Look!"))
	})
}

// AG. The reason of a refusal says whether trying again helps.
func TestAG_WhyNotNow(t *testing.T) {
	reason := func(c testkit.Caller, want, method, path string, body any) {
		t.Helper()
		if p := c.Refused(409, "invalid_state", method, path, "", body); p.Reason != want {
			t.Errorf("%s %s: reason %q, want %q", method, path, p.Reason, want)
		}
	}
	s := says(testkit.ModelSay{Text: "Well.", Wait: 5 * time.Second})
	discussing(t, s, func(w *testkit.World) {
		_, own := service(w, "mycelis")
		d := testkit.Want[discussion](own, http.StatusAccepted, "POST", discussPath, "", question("Hello?", nil))
		reason(own, "model_busy", "POST", discussPath, question("Me too?", nil))
		reason(own, "still_answering", "DELETE", discussPath+"/"+d.ID, nil)
		ended(w, own, d.ID)
		reason(own, "no_model", "POST", discussPath, map[string]any{"question": "Hello?", "connection": "elsewhere"})
		for range 19 {
			ask(w, own, discussPath+"/"+d.ID+"/questions", map[string]any{"question": "And?"})
		}
		reason(own, "discussion_full", "POST", discussPath+"/"+d.ID+"/questions", map[string]any{"question": "And?"})
	})
}

// AG. A system of agents lets the model scan within its own login, and never without saying so.
func TestAG_NoMoreThanItsLogin(t *testing.T) {
	s := says(uses("start_scan", `{"profile_id":"other_band","why":"x"}`), uses("start_scan", lookAgain), testkit.ModelSay{Text: "I looked [3]."})
	discussing(t, s, func(w *testkit.World) {
		_, reader := service(w, "reader")
		reader.Refused(403, "forbidden", "POST", discussPath, "", allowed("Look!"))
		client, own := service(w, "mycelis", "submit", "cancel")
		d := operatedOn(own, ask(w, own, discussPath, allowed("Look!")).ID)
		jobs := scans(w)
		if len(jobs) != 1 || len(d.Turns[0].Scans) != 1 || d.Turns[0].Scans[0].State != "succeeded" {
			t.Fatalf("%+v, jobs %+v", d, jobs)
		}
		j := own.Job(d.Turns[0].Scans[0].JobID)
		if j.ClientID != client.ID || j.AgentID != "local-agent" || j.RunID != d.ID {
			t.Errorf("attribution %+v", j.Attribution)
		}
		reader.Refused(404, "not_found", "GET", "/v1/jobs/"+j.ID, "", nil)

		before := len(s.asks())
		ask(w, own, discussPath, question("Hello?", nil))
		if a := s.asks()[before]; offered(a, "start_scan") {
			t.Errorf("it may scan without being allowed to: %v", a.Tools)
		}
		// It still cannot scan by itself, and its agents cannot ask.
		own.Refused(403, "forbidden", "POST", "/v1/jobs", "scan-0001", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		agent := w.As(own.Mint("mint-0001", testkit.ForRun("run-1", "observe", "submit")).Token)
		agent.Refused(403, "forbidden", "POST", discussPath, "", question("Hello?", nil))
	})
}

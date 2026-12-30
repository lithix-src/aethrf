package scenario

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type logEntry struct {
	ID                         int64
	At                         time.Time
	Level, Part, Code, Message string
	Fields                     map[string]any
	Repeated                   int
}

type logPage struct {
	Entries   []logEntry
	Next      string    `json:"next_page_token"`
	KeptSince time.Time `json:"kept_since"`
	OnDisk    bool      `json:"on_disk"`
	Limited   bool
}

type logProblem struct {
	Code, Part, Level, Message, Means, Advice string
	Times                                     int
	FirstAt                                   time.Time  `json:"first_at"`
	LastAt                                    time.Time  `json:"last_at"`
	OverAt                                    *time.Time `json:"over_at"`
	Fields                                    map[string]any
}

type logProblems struct {
	Problems []logProblem
	OnDisk   bool `json:"on_disk"`
	Limited  bool
}

type mcpLogs struct {
	Problems []logProblem
	Entries  []logEntry
	LeftOut  int `json:"left_out"`
	Limited  bool
	Next     []testkit.NextAction `json:"next_actions"`
}

func problems(c testkit.Caller) logProblems {
	return testkit.Want[logProblems](c, http.StatusOK, "GET", "/v1/logs/problems", "", nil)
}

func entries(c testkit.Caller, query string) []logEntry {
	return testkit.Want[logPage](c, http.StatusOK, "GET", "/v1/logs?"+query, "", nil).Entries
}

func problem(all logProblems, code string) *logProblem {
	for i, p := range all.Problems {
		if p.Code == code {
			return &all.Problems[i]
		}
	}
	return nil
}

func failWith(w *testkit.World, detail string) {
	w.Rx.Script(func(context.Context, receiver.Request) (evidence.Evidence, error) {
		return evidence.Evidence{}, &evidence.Fault{Kind: evidence.HardwareFault, Reason: evidence.ReasonToolFailure, Detail: detail}
	})
}

// AD. A failure is there once, in words, with what to do, and it says when it was over.
func TestAD_AFailureIsExplained(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		w.Sleep(30 * time.Second)
		if got := problems(w.Owner()); len(got.Problems) != 0 || !got.OnDisk || got.Limited {
			t.Fatalf("a healthy station: %+v", got)
		}
		w.Rx.Fail(evidence.HardwareFault, evidence.ReasonUSBDisconnected)
		w.Sleep(4 * time.Minute)
		p := problem(problems(w.Owner()), "receiver_fault")
		if p == nil || p.Times != 1 || p.Fields["reason"] != "usb_disconnected" || p.Part != "receiver" || p.Means == "" || p.Advice == "" || p.OverAt != nil {
			t.Fatalf("%+v", p)
		}
		w.Rx.Script(nil)
		w.Sleep(time.Minute)
		if p = problem(problems(w.Owner()), "receiver_fault"); p.OverAt == nil || !p.OverAt.After(p.LastAt) {
			t.Errorf("it works again, but %+v", p)
		}

		calls, before := len(w.Rx.Calls()), w.Now()
		all := entries(w.Owner(), "")
		for i, e := range all {
			if i > 0 && e.ID >= all[i-1].ID {
				t.Errorf("entry %d comes after %d", e.ID, all[i-1].ID)
			}
		}
		if last := all[len(all)-1]; last.Code != "station_started" {
			t.Errorf("the oldest entry is %+v", last)
		}
		if got := entries(w.Owner(), "level=warn"); len(got) != 1 || got[0].Code != "receiver_fault" {
			t.Errorf("warnings: %+v", got)
		}
		if got := entries(w.Owner(), "part=receiver"); len(got) != 2 || got[0].Code != "receiver_recovered" {
			t.Errorf("receiver: %+v", got)
		}
		future := url.Values{"from": {testkit.Stamp(before.Add(time.Hour))}}.Encode()
		if got := entries(w.Owner(), future); len(got) != 0 {
			t.Errorf("later: %+v", got)
		}
		one := testkit.Want[logPage](w.Owner(), 200, "GET", "/v1/logs?limit=1", "", nil)
		two := testkit.Want[logPage](w.Owner(), 200, "GET", "/v1/logs?limit=1&page_token="+one.Next, "", nil)
		if len(one.Entries) != 1 || len(two.Entries) != 1 || two.Entries[0].ID != all[1].ID {
			t.Errorf("pages: %+v %+v", one, two)
		}
		for _, bad := range []string{"level=loud", "part=kitchen", "code=No", "color=red", "page_token=x"} {
			w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/logs?"+bad, "", nil)
		}
		if len(w.Rx.Calls()) != calls {
			t.Error("reading the log used the receiver")
		}
	})
}

// AD. A radio that works says nothing about another one.
func TestAD_EachRadioHasItsOwnProblems(t *testing.T) {
	twoRadios(t, func(w *testkit.World, attic *testkit.Receiver) {
		both := func() map[any]logProblem {
			out := map[any]logProblem{}
			for _, p := range problems(w.Owner()).Problems {
				if p.Code == "receiver_fault" {
					out[p.Fields["receiver_id"]] = p
				}
			}
			return out
		}
		w.Rx.Fail(evidence.HardwareFault, evidence.ReasonUSBDisconnected)
		attic.Fail(evidence.HardwareFault, evidence.ReasonTimeout)
		w.Owner().Submit("fails-0001", on("main"))
		w.Owner().Submit("fails-0002", on("attic"))
		w.Sleep(20 * time.Second)
		w.Rx.Script(nil)
		w.Owner().Submit("works-0001", on("main"))
		w.Sleep(20 * time.Second)
		got := both()
		if len(got) != 2 || got["main"].OverAt == nil || got["attic"].OverAt != nil || got["attic"].Fields["reason"] != "timeout" {
			t.Errorf("only main works again, but %+v", got)
		}
	})
}

// AD. The serial number of an RTL-SDR can look like anything, and is not in the log either.
func TestAD_NoSerialOfAnRTLSDR(t *testing.T) {
	withStick(t, func(w *testkit.World, rtl *testkit.Receiver) {
		rtl.Script(func(context.Context, receiver.Request) (evidence.Evidence, error) {
			return evidence.Evidence{}, &evidence.Fault{Kind: evidence.HardwareFault, Reason: evidence.ReasonDeviceNotFound, Detail: "RTL-SDR " + stick + " was not found."}
		})
		w.Owner().Submit("fails-0001", on("stick"))
		w.Sleep(20 * time.Second)
		for _, code := range []string{"receiver_fault", "job_failed"} {
			got := entries(w.Owner(), "code="+code)
			if len(got) != 1 || got[0].Fields["receiver_id"] != "stick" || got[0].Fields["detail"] != "RTL-SDR [number] was not found." {
				t.Errorf("%s: %+v", code, got)
			}
		}
	})
}

// AD. What must not be read by a model is on no disk, on no screen and in no answer.
func TestAD_NothingSecretIsLogged(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		secret := w.Enroll("x", "standalone", []string{"observe"}, nil).Secret
		hidden := []string{secret, "0123456789abcdef0123456789abcdef", "47.60621", "erik", "hunter2", "sign-in="}
		failWith(w, "found "+hidden[1]+" at 47.60621, -122.33207 for "+secret+"\nin /home/erik/x: http://me:hunter2@host.lan:1/a?key=hunter2#sign-in=1")
		w.Sleep(90 * time.Second)
		if len(entries(w.Owner(), "code=receiver_fault")) != 1 {
			t.Fatal("the fault is not in the log")
		}
		_, answer := w.Owner().Call("GET", "/v1/logs", "", nil)
		disk, err := os.ReadFile(filepath.Join(filepath.Dir(w.JournalPath()), "log.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		for where, text := range map[string]string{"answer": string(answer), "disk": string(disk), "screen": w.Logged()} {
			if !strings.Contains(text, "host.lan") {
				t.Errorf("%s: what may be there is gone too", where)
			}
			for _, h := range hidden {
				if strings.Contains(text, h) {
					t.Errorf("%s holds %q", where, h)
				}
			}
		}
	})
}

// AD. An agent learns why its own scan failed, and nothing about the logins and jobs of others.
func TestAD_WhoSeesWhat(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		scopes := []string{"observe", "submit"}
		mine := w.As(w.Enroll("mine", "standalone", scopes, []string{"fm_baseline"}).Secret)
		other := w.As(w.Enroll("other", "standalone", scopes, []string{"fm_baseline"}).Secret)
		auditor := w.As(w.Enroll("auditor", "standalone", []string{"observe", "audit"}, nil).Secret)
		failWith(w, "The board does not answer.")
		job := mine.Submit("first-key", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		w.Sleep(10 * time.Second)
		w.As("wrong").Refused(401, "unauthenticated", "GET", "/v1/station", "", nil)
		for _, c := range []struct {
			name        string
			who         testkit.Caller
			job, logins bool
		}{{"mine", mine, true, false}, {"other", other, false, false}, {"auditor", auditor, true, true}, {"owner", w.Owner(), true, true}} {
			all := problems(c.who)
			if (problem(all, "job_failed") != nil) != c.job || (problem(all, "login_refused") != nil) != c.logins || all.Limited == c.logins {
				t.Errorf("%s: %+v", c.name, all)
			}
			if problem(all, "receiver_fault") == nil {
				t.Errorf("%s does not see that the receiver failed", c.name)
			}
			if got := entries(c.who, "job_id="+job.ID); (len(got) > 0) != c.job {
				t.Errorf("%s: %+v", c.name, got)
			}
			if _, raw := c.who.Call("GET", "/v1/logs", "", nil); !c.job && strings.Contains(string(raw), job.ID) || !c.logins && strings.Contains(string(raw), "cli_") {
				t.Errorf("%s sees %s", c.name, raw)
			}
		}
	})
}

// AD. The log is there after a restart and a power cut, says that there was one, and names a crash.
func TestAD_ItSurvivesWhatItTellsAbout(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		w.Rx.Fail(evidence.HardwareFault, evidence.ReasonUSBDisconnected)
		w.Sleep(90 * time.Second)
		w.Stop()
		w.Start()
		if got := problems(w.Owner()); problem(got, "receiver_fault") == nil || problem(got, "ended_abruptly") != nil {
			t.Errorf("after a restart: %+v", got)
		}
		w.PowerLoss()
		w.Start()
		if got := problems(w.Owner()); problem(got, "ended_abruptly") == nil || problem(got, "receiver_fault") == nil {
			t.Errorf("after a power cut: %+v", got)
		}
		w.PowerLoss()
		crash := "panic: something odd\n\ngoroutine 7 [running]:\ngithub.com/lithix-src/aetherrf/internal/station.(*Station).land(0xc0)\n\t/src/x.go:1\n"
		if err := os.WriteFile(filepath.Join(filepath.Dir(w.JournalPath()), "crash.txt"), []byte(crash), 0o600); err != nil {
			t.Fatal(err)
		}
		w.Start()
		p := problem(problems(w.Owner()), "crashed")
		if p == nil || p.Times != 1 || !strings.Contains(p.Fields["error"].(string), "something odd") || !strings.Contains(p.Fields["error"].(string), "(*Station).land") {
			t.Errorf("after a crash: %+v", p)
		}
		w.Stop()
		w.Start()
		defer w.Stop()
		if p := problem(problems(w.Owner()), "crashed"); p == nil || p.Times != 1 {
			t.Errorf("one crash is told again: %+v", p)
		}
	})
}

// AD. A log that cannot be written stops nothing, and says so.
func TestAD_ALogThatCannotBeWrittenStopsNothing(t *testing.T) {
	world(t, func(w *testkit.World) {
		if err := os.MkdirAll(filepath.Join(filepath.Dir(w.JournalPath()), "log.jsonl"), 0o750); err != nil {
			t.Fatal(err)
		}
		w.Start()
		defer w.Stop()
		w.Sleep(90 * time.Second)
		if got := problems(w.Owner()); got.OnDisk || problem(got, "log_not_kept") == nil {
			t.Errorf("%+v", got)
		}
		if len(w.Observations()) != 2 {
			t.Error("the station did not observe")
		}
	})
}

// AD. Whoever knocks a thousand times is one entry, and pushes out no other.
func TestAD_AFloodIsOneEntry(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		for range 1000 {
			w.As("wrong").Call("GET", "/v1/station", "", nil)
		}
		got := entries(w.Owner(), "code=login_refused")
		if len(got) != 1 || got[0].Repeated != 999 {
			t.Fatalf("%+v", got)
		}
		w.Sleep(2 * time.Minute)
		w.As("wrong").Call("GET", "/v1/station", "", nil)
		if p := problem(problems(w.Owner()), "login_refused"); p == nil || p.Times != 1001 {
			t.Errorf("%+v", p)
		}
		w.Stop()
		w.Start()
		if p := problem(problems(w.Owner()), "login_refused"); p == nil || p.Times != 1001 {
			t.Errorf("after a restart: %+v", p)
		}
	})
}

// AD. An agent is led from a failed scan to the reason, in an answer that a small model can read.
func TestAD_AnAgentFindsOutWhy(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		agent := w.Agent(w.Enroll("scout", "standalone", []string{"observe", "submit"}, []string{"fm_baseline"}).Secret)
		failWith(w, strings.Repeat("The board does not answer. ", 100))
		j := testkit.Use[mcpSubmitted](agent, "aetherrf_submit_scan", args{"profile_id": "fm_baseline", "idempotency_key": "task-1-key"}).Job
		w.Sleep(10 * time.Second)
		done := testkit.Use[mcpJobs](agent, "aetherrf_read_jobs", args{"job_id": j.ID})
		if done.Jobs[0].State != "failed" || !suggests(done.Next, "aetherrf_read_logs") {
			t.Fatalf("%+v", done)
		}
		raw := testkit.Use[json.RawMessage](agent, "aetherrf_read_logs", args{"job_id": j.ID})
		var why mcpLogs
		if err := json.Unmarshal(raw, &why); err != nil {
			t.Fatal(err)
		}
		if len(why.Entries) == 0 || why.Entries[0].Code != "job_failed" || why.Entries[0].Fields["reason"] != "tool_failure" || !why.Limited {
			t.Errorf("%s", raw)
		}
		all := testkit.Use[mcpLogs](agent, "aetherrf_read_logs", args{})
		if len(all.Problems) != 2 || all.Problems[0].Advice == "" || !suggests(all.Next, "aetherrf_get_status") {
			t.Errorf("%+v", all)
		}
		if s := testkit.Use[struct {
			Next []testkit.NextAction `json:"next_actions"`
		}](agent, "aetherrf_get_status", args{}); !suggests(s.Next, "aetherrf_read_logs") {
			t.Errorf("the status does not lead to the log: %+v", s.Next)
		}
		for i := range 60 {
			failWith(w, strings.Repeat("Another problem. ", 30)+strings.Repeat("x", i))
			testkit.Use[mcpSubmitted](agent, "aetherrf_submit_scan", args{"profile_id": "fm_baseline", "idempotency_key": "many-keys-" + strings.Repeat("k", i+1)})
			w.Sleep(10 * time.Second)
		}
		raw = testkit.Use[json.RawMessage](agent, "aetherrf_read_logs", args{"code": "job_failed"})
		why = mcpLogs{}
		if err := json.Unmarshal(raw, &why); err != nil {
			t.Fatal(err)
		}
		if len(raw) > 7500 || why.LeftOut == 0 || len(why.Entries) == 0 {
			t.Errorf("%d characters, %d entries, %d left out", len(raw), len(why.Entries), why.LeftOut)
		}
	})
}

// AD. The owner's own model can look into the log, also for why it did not answer before.
func TestAD_TheLocalAgentReadsTheLog(t *testing.T) {
	s := says(uses("aetherrf_read_logs", `{}`), testkit.ModelSay{Text: "The receiver was unplugged [4]."})
	discussing(t, s, func(w *testkit.World) {
		w.Rx.Fail(evidence.HardwareFault, evidence.ReasonUSBDisconnected)
		w.Sleep(2 * time.Minute)
		d := testkit.Want[discussion](w.Owner(), http.StatusAccepted, "POST", discussPath, "", question("Why are there no new records?", nil))
		w.Sleep(5 * time.Second)
		d = testkit.Want[discussion](w.Owner(), http.StatusOK, "GET", discussPath+"/"+d.ID, "", nil)
		if d.State != "answered" || len(d.Sources) != 4 || d.Sources[3].Tool != "aetherrf_read_logs" {
			t.Fatalf("%+v", d)
		}
		if got := told(s.asks()[1]); !strings.Contains(got, "usb_disconnected") || !strings.Contains(got, "receiver_fault") {
			t.Errorf("the model was told %s", got)
		}
		if strings.Contains(w.Logged(), "no new records") {
			t.Error("a question is in the log")
		}
	})
}

// AD. A model that fails leaves the reason, and nothing of what was said.
func TestAD_AModelThatFailsIsLogged(t *testing.T) {
	m := &testkit.Model{Script: says(testkit.ModelSay{Text: ""}).next}
	withModel(t, m, nil, func(w *testkit.World) {
		w.Sleep(time.Minute)
		testkit.Want[discussion](w.Owner(), http.StatusAccepted, "POST", discussPath, "", question("Is this normal?", nil))
		w.Sleep(time.Minute)
		p := problem(problems(w.Owner()), "answer_failed")
		if p == nil || p.Part != "models" || p.Fields["reason"] == nil || p.Fields["connection"] != "local-model" {
			t.Errorf("%+v", p)
		}
	})
}

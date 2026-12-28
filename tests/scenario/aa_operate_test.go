package scenario

import (
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

type operated struct {
	ID, State string
	Turns     []struct {
		State, Reason string
		Operate       bool
		Parts         []part
		Scans         []struct {
			JobID         string `json:"job_id"`
			ProfileID     string `json:"profile_id"`
			Title, Why    string
			State, Reason string
			ObservationID string `json:"observation_id"`
		}
	}
	Sources []struct {
		Tool      string
		Arguments map[string]any
	}
}

func allowed(text string) map[string]any { return map[string]any{"question": text, "operate": true} }

func operatedOn(c testkit.Caller, id string) operated {
	return testkit.Want[operated](c, 200, "GET", discussPath+"/"+id, "", nil)
}

// scans are the jobs that somebody asked for.
func scans(w *testkit.World) (out []testkit.Job) {
	for _, j := range w.Jobs() {
		if j.Kind != "standing_duty" {
			out = append(out, j)
		}
	}
	return out
}

const lookAgain = `{"profile_id":"fm_baseline","why":"The newest one is old."}`

// AA. With the checkbox the model starts a scan, waits for it, and reads what it measured.
func TestAA_AllowedToScan(t *testing.T) {
	s := says(uses("start_scan", lookAgain), testkit.ModelSay{Text: "I looked again [3]."})
	discussing(t, s, func(w *testkit.World) {
		d := operatedOn(w.Owner(), ask(w, w.Owner(), discussPath, allowed("Look now!")).ID)
		turn, jobs := d.Turns[0], scans(w)
		if d.State != "answered" || !turn.Operate || len(turn.Scans) != 1 || len(jobs) != 1 {
			t.Fatalf("%+v, jobs %+v", d, jobs)
		}
		got, j := turn.Scans[0], jobs[0]
		if got.JobID != j.ID || got.State != "succeeded" || got.ObservationID != j.ObservationID || got.Title != "FM baseline" || got.Why != "The newest one is old." {
			t.Errorf("%+v is not %+v", got, j)
		}
		if j.AgentID != "local-agent" || j.RunID != d.ID || j.GrantID == "" || j.ClientID != "owner" {
			t.Errorf("attribution %+v", j.Attribution)
		}
		if last := d.Sources[len(d.Sources)-1]; last.Tool != "aetherrf_read_observations" || last.Arguments["observation_id"] != j.ObservationID {
			t.Errorf("sources %+v", d.Sources)
		}
		if asks := s.asks(); !strings.Contains(asks[1].Last(), j.ObservationID) || !offered(asks[0], "start_scan") || offered(asks[0], "aetherrf_submit_scan") {
			t.Errorf("it got %q, tools %v", asks[1].Last(), asks[0].Tools)
		}
	})
}

func offered(a testkit.ModelAsk, tool string) bool {
	for _, one := range a.Tools {
		if one == tool {
			return true
		}
	}
	return false
}

// AA. It is allowed for one question at a time, only by who may scan, and only with their recipes.
func TestAA_WhoMayAllowIt(t *testing.T) {
	s := says(uses("start_scan", lookAgain), uses("start_scan", `{"profile_id":"other_band","why":"x"}`), testkit.ModelSay{Text: "Done."})
	discussing(t, s, func(w *testkit.World) {
		ann := w.As(w.Enroll("ann", "standalone", []string{"observe", "discuss"}, nil).Secret)
		ann.Refused(403, "forbidden", "POST", discussPath, "", allowed("Look!"))
		bob := w.As(w.Enroll("bob", "standalone", []string{"observe", "discuss", "submit"}, []string{"finder"}).Secret)
		d := operatedOn(bob, ask(w, bob, discussPath, allowed("Look!")).ID)
		if len(scans(w)) != 0 || len(d.Turns[0].Scans) != 0 || d.State != "answered" {
			t.Errorf("%+v, %+v", d, scans(w))
		}
		// The next question has no permission any more.
		before := len(s.asks())
		ask(w, bob, discussPath+"/"+d.ID+"/questions", map[string]any{"question": "And now?"})
		if a := s.asks()[before]; offered(a, "start_scan") || !offered(a, "propose_scan") {
			t.Errorf("tools %v", a.Tools)
		}
	})
}

// AA. It cannot scan without end, and nothing but scanning is allowed.
func TestAA_OperatingHasLimits(t *testing.T) {
	s := says(
		uses("aetherrf_set_duty", `{}`), uses("aetherrf_submit_scan", `{"profile_id":"fm_baseline","idempotency_key":"key-00001"}`),
		uses("start_scan", `{"profile_id":"no_such","why":"x"}`),
		uses("start_scan", lookAgain), uses("start_scan", lookAgain), uses("start_scan", lookAgain), uses("start_scan", lookAgain),
		testkit.ModelSay{Text: "Enough."},
	)
	discussing(t, s, func(w *testkit.World) {
		d := operatedOn(w.Owner(), ask(w, w.Owner(), discussPath, allowed("Look and look!")).ID)
		if n := len(scans(w)); n != 3 || len(d.Turns[0].Scans) != 3 {
			t.Errorf("%d scans, %+v", n, d)
		}
	})
}

// AA. The emergency stop, stopping the answer and the end of the login end its scans.
func TestAA_ItsScansCanBeEnded(t *testing.T) {
	s := says(uses("start_scan", lookAgain), testkit.ModelSay{Text: "It is held."})
	discussing(t, s, func(w *testkit.World) {
		w.Owner().Call("POST", "/v1/admin/emergency-stop", "", nil)
		if d := operatedOn(w.Owner(), ask(w, w.Owner(), discussPath, allowed("Look!")).ID); d.State != "answered" || !strings.Contains(s.asks()[1].Last(), "emergency_stop") {
			t.Errorf("%+v", d)
		}
	})
	for name, end := range map[string]func(w *testkit.World, c testkit.Caller, clientID, discussionID string){
		"stopped": func(_ *testkit.World, c testkit.Caller, _, id string) {
			c.Call("POST", discussPath+"/"+id+"/stop", "", nil)
		},
		"revoked": func(w *testkit.World, _ testkit.Caller, id, _ string) {
			w.Owner().Call("POST", "/v1/admin/clients/"+id+"/revoke", "", nil)
		},
	} {
		t.Run(name, func(t *testing.T) {
			discussing(t, says(uses("start_scan", lookAgain), testkit.ModelSay{Text: "Done."}), func(w *testkit.World) {
				who := w.Enroll("bob", "standalone", []string{"observe", "discuss", "submit"}, []string{"fm_baseline"})
				bob := w.As(who.Secret)
				w.Rx.Took = 20 * time.Second
				d := testkit.Want[discussion](bob, 202, "POST", discussPath, "", allowed("Look!"))
				w.Sleep(5 * time.Second)
				if jobs := scans(w); len(jobs) != 1 || jobs[0].State != "running" {
					t.Fatalf("%+v", jobs)
				}
				end(w, bob, who.ID, d.ID)
				w.Sleep(10 * time.Second)
				if jobs := scans(w); jobs[0].State != "cancelled" || jobs[0].ObservationID != "" {
					t.Errorf("%+v", jobs)
				}
				if got := operatedOn(w.Owner(), d.ID); got.State != "stopped" {
					t.Errorf("%+v", got)
				}
			})
		})
	}
}

// AA. It can look anywhere with the closer look, within its limits.
func TestAA_ACloserLookWhereItChooses(t *testing.T) {
	s := says(
		uses("start_scan", `{"profile_id":"look-closer","why":"Too wide.","range":{"from_hz":100000000,"to_hz":900000000}}`),
		uses("start_scan", `{"profile_id":"look-closer","why":"Nobody has a name for it.","range":{"from_hz":380000000,"to_hz":390000000}}`),
		testkit.ModelSay{Text: "I looked closer [3]."},
	)
	discussing(t, s, func(w *testkit.World) {
		d := operatedOn(w.Owner(), ask(w, w.Owner(), discussPath, allowed("Decide yourself!")).ID)
		if jobs := scans(w); len(jobs) != 1 || jobs[0].State != "succeeded" || len(d.Turns[0].Scans) != 1 || !strings.Contains(d.Turns[0].Scans[0].Title, "380 to 390 MHz") {
			t.Errorf("%+v, %+v", jobs, d)
		}
	})
}

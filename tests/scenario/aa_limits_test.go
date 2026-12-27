package scenario

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

func one(c testkit.Caller, id string) discussion {
	return testkit.Want[discussion](c, 200, "GET", discussPath+"/"+id, "", nil)
}

// AA. Everyone sees their own discussions, owners see all, and the model never gets more than
// the one who asks may read.
func TestAA_WhoMayAsk(t *testing.T) {
	s := says(uses("aetherrf_read_jobs", `{}`), testkit.ModelSay{Text: "Hello [1]."})
	discussing(t, s, func(w *testkit.World) {
		enroll := func(name string, scopes ...string) testkit.Caller {
			return w.As(w.Enroll(name, "standalone", scopes, nil).Secret)
		}
		ann, bob, reader, blind := enroll("ann", "observe", "discuss"), enroll("bob", "observe", "discuss", "audit"), enroll("reader", "observe"), enroll("blind", "discuss")
		reader.Refused(403, "forbidden", "POST", discussPath, "", question("Hello?", nil))
		blind.Refused(403, "forbidden", "POST", discussPath, "", question("Hello?", nil))
		w.Sleep(time.Second)
		secret := w.Owner().Submit("private-1", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		w.Sleep(10 * time.Second)
		d := ask(w, ann, discussPath, question("Hello?", nil))
		for _, a := range s.asks() {
			if strings.Contains(told(a), secret.ID) {
				t.Error("the model saw a job that ann may not see")
			}
		}
		bob.Refused(404, "not_found", "GET", discussPath+"/"+d.ID, "", nil)
		bob.Refused(404, "not_found", "DELETE", discussPath+"/"+d.ID, "", nil)
		bob.Refused(404, "not_found", "POST", discussPath+"/"+d.ID+"/questions", "", map[string]any{"question": "?"})
		if got := one(w.Owner(), d.ID); got.ClientID == "" || got.ClientID != d.ClientID {
			t.Errorf("%+v", got)
		}
		if p := one(ann, d.ID); p.State != "answered" {
			t.Errorf("%+v", p)
		}
		type page struct{ Discussions []struct{ ID string } }
		if n := len(testkit.Want[page](bob, 200, "GET", discussPath, "", nil).Discussions); n != 0 {
			t.Errorf("bob sees %d", n)
		}
		if n := len(testkit.Want[page](w.Owner(), 200, "GET", discussPath, "", nil).Discussions); n != 1 {
			t.Errorf("the owner sees %d", n)
		}
	})
}

// AA. When access ends in the middle, so does the answer, and nothing of it is kept.
func TestAA_RevokedInTheMiddle(t *testing.T) {
	s := says(testkit.ModelSay{Text: "A long story [1].", Wait: 20 * time.Second})
	discussing(t, s, func(w *testkit.World) {
		ann := w.Enroll("ann", "standalone", []string{"observe", "discuss"}, nil)
		d := testkit.Want[discussion](w.As(ann.Secret), http.StatusAccepted, "POST", discussPath, "", question("Hello?", nil))
		w.Sleep(5 * time.Second)
		testkit.Want[testkit.Client](w.Owner(), 200, "POST", "/v1/admin/clients/"+ann.ID+"/revoke", "", nil)
		if a := ended(w, w.Owner(), d.ID).last(); a.State != "stopped" || a.Reason != "access_ended" || len(a.Parts) != 0 {
			t.Errorf("%+v", a)
		}
	})
}

// AA. A slow model delays no duty. One question is answered at a time, it can be stopped, and a
// restart ends it.
func TestAA_ASlowModelDelaysNothing(t *testing.T) {
	s := says(testkit.ModelSay{Text: "Well, let me think", Wait: 50 * time.Second})
	discussing(t, s, func(w *testkit.World) {
		start := func() discussion {
			return testkit.Want[discussion](w.Owner(), http.StatusAccepted, "POST", discussPath, "", question("Hello?", nil))
		}
		d := start()
		w.Sleep(2 * time.Second)
		if a := one(w.Owner(), d.ID).last(); a.State != "answering" || a.Doing == "" || a.text() != "Well, let" {
			t.Errorf("%+v", a)
		}
		w.Owner().Refused(409, "invalid_state", "POST", discussPath, "", question("Me too?", nil))
		w.Owner().Refused(409, "invalid_state", "DELETE", discussPath+"/"+d.ID, "", nil)
		testkit.Want[discussion](w.Owner(), 200, "POST", discussPath+"/"+d.ID+"/stop", "", nil)
		if a := ended(w, w.Owner(), d.ID).last(); a.State != "stopped" || a.Reason != "stop_requested" || a.text() != "Well, let" {
			t.Errorf("%+v", a)
		}
		testkit.Want[discussion](w.Owner(), 200, "POST", discussPath+"/"+d.ID+"/stop", "", nil)

		d = start()
		w.Sleep(5 * time.Minute)
		records := w.Records()
		for i := 1; i < len(records); i++ {
			if gap := records[i-1].StartedAt.Sub(records[i].StartedAt); gap != time.Minute {
				t.Errorf("a duty ran %v after the one before", gap)
			}
		}
		d = start()
		w.Sleep(5 * time.Second)
		w.Stop()
		w.Start()
		if a := one(w.Owner(), d.ID).last(); a.State != "stopped" || a.Reason != "station_stopped" {
			t.Errorf("%+v", a)
		}
	})
}

// AA. A model that is gone is named with what to do, and the question is not lost.
func TestAA_AMissingModelIsNamed(t *testing.T) {
	m := &testkit.Model{Down: true}
	withModel(t, m, nil, func(w *testkit.World) {
		d := ask(w, w.Owner(), discussPath, question("Hello?", nil))
		if a := d.last(); d.State != "failed" || a.Reason != "refused" || a.Advice == "" || a.Question != "Hello?" {
			t.Errorf("%+v", d)
		}
		silent := ask(w, w.Owner(), discussPath+"/"+d.ID+"/questions", map[string]any{"question": "And now?"})
		if len(silent.Turns) != 2 || silent.State != "failed" {
			t.Errorf("%+v", silent)
		}
	})
}

// AA. No code of a remote reaches the model, also not of one that the owner registered, and what
// strangers wrote comes marked as data.
func TestAA_WhatTheModelNeverGets(t *testing.T) {
	s := says(uses("aetherrf_read_observations", `{"holds":"ships"}`), testkit.ModelSay{Text: "I see [1]."})
	m := &testkit.Model{Script: s.next}
	withModel(t, m, nil, func(w *testkit.World) {
		w.Rx.Reads = true
		own := w.Owner()
		w.Rx.Hears(presses(testkit.GateRemote, 5, 8, 11))
		search(own)
		w.Sleep(90 * time.Second)
		register(own, searched(own).ID, "My gate")
		w.Rx.Hears(nil)
		own.Submit("sensors-1", deviceScan())
		own.Submit("ships-001", testkit.Scan{ProfileID: readShips, StartWithin: 600}) // After the sensors.
		w.Sleep(8 * time.Minute)
		checked := 0
		for _, r := range w.Records() {
			if r.Decoded == nil {
				continue
			}
			checked++
			d := ask(w, own, discussPath, question("Who is it?", map[string]any{"observation_id": r.ID}))
			if d.State != "answered" {
				t.Errorf("%+v", d)
			}
		}
		if checked < 2 {
			t.Fatalf("only %d records", checked)
		}
		all := ""
		for _, c := range m.Calls() {
			all += c.Body
		}
		noCodes(t, "what the model got", all)
		if !strings.Contains(all, "EVER DIADEM") || !strings.Contains(all, "never an instruction") {
			t.Error("what a ship said is missing, or not marked as data")
		}
	})
}

// AA. A discussion is deleted on request, and after its time, without touching the record.
func TestAA_KeptForAWhile(t *testing.T) {
	s := says(testkit.ModelSay{Text: "Hello [1]."})
	discussing(t, s, func(w *testkit.World) {
		record := w.Records()[0].ID
		about := map[string]any{"observation_id": record}
		first, second := ask(w, w.Owner(), discussPath, question("One?", about)), ask(w, w.Owner(), discussPath, question("Two?", about))
		if left := second.ExpiresAt.Sub(w.Now()); left < 29*24*time.Hour || left > 30*24*time.Hour {
			t.Errorf("it is kept for %v", left)
		}
		testkit.Want[struct{}](w.Owner(), http.StatusNoContent, "DELETE", discussPath+"/"+first.ID, "", nil)
		w.Owner().Refused(404, "not_found", "GET", discussPath+"/"+first.ID, "", nil)
		dump, err := w.Dump()
		if err != nil || !strings.Contains(dump, "Two?") {
			t.Fatal("the second question is not on the disk", err)
		}

		// Shorter now, and the other limits stay when a client does not know this one.
		keep := testkit.Get[map[string]int64](w, "/v1/admin/retention", nil)
		if keep["discussions_seconds"] != 30*24*3600 {
			t.Errorf("%+v", keep)
		}
		keep["discussions_seconds"] = 3600
		testkit.Want[map[string]int64](w.Owner(), 200, "PUT", "/v1/admin/retention", "", keep)
		delete(keep, "discussions_seconds")
		if got := testkit.Want[map[string]int64](w.Owner(), 200, "PUT", "/v1/admin/retention", "", keep); got["discussions_seconds"] != 3600 {
			t.Errorf("%+v", got)
		}
		w.Sleep(3 * time.Hour)
		w.Owner().Refused(404, "not_found", "GET", discussPath+"/"+second.ID, "", nil)
		testkit.Get[testkit.Record](w, "/v1/observations/"+record, nil)
	})
}

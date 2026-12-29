package scenario

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type interpretation struct {
	ID       string
	Record   string `json:"observation_id"`
	Author   string
	Model    string
	Question string
	Parts    []part
	Sources  []struct {
		Number int
		Tool   string
	}
	FollowUps []struct {
		ProfileID  string `json:"profile_id"`
		Title, Why string
		Range      *profile.Range
		Approved   *struct {
			State, Reason string
			ObservationID string `json:"observation_id"`
		}
	} `json:"follow_ups"`
	ClientID string `json:"client_id"`
	AgentID  string `json:"agent_id"`
}

func (i interpretation) text() string {
	var out strings.Builder
	for _, p := range i.Parts {
		out.WriteString(p.Text)
	}
	return out.String()
}

func interpretationsPath(record string) string {
	return "/v1/observations/" + record + "/interpretations"
}

func interpretationsOf(c testkit.Caller, record string) []interpretation {
	return testkit.Want[struct{ Interpretations []interpretation }](c, 200, "GET", interpretationsPath(record), "", nil).Interpretations
}

func keep(c testkit.Caller, status int, record string, body any) interpretation {
	return testkit.Want[interpretation](c, status, "POST", interpretationsPath(record), "", body)
}

// opinion is a text of an agent that recommends another look at the FM band.
func opinion(text string) map[string]any {
	return map[string]any{"text": text, "follow_ups": []any{map[string]any{"profile_id": "fm_baseline", "why": "To see whether it is still there."}}}
}

// J. An answer is kept next to the record. The record does not change, and the copy outlives the discussion.
func TestJ_AnAnswerIsKeptApartFromTheEvidence(t *testing.T) {
	s := says(
		uses("propose_scan", `{"profile_id":"fm_baseline","why":"The newest one is old."}`),
		testkit.ModelSay{Text: "One strong signal at 98.5 MHz [1], and another at 123.4 MHz [9]. Look again."},
		testkit.ModelSay{Text: "Nothing more."},
	)
	discussing(t, s, func(w *testkit.World) {
		owner, record := w.Owner(), w.Records()[0].ID
		_, before := owner.Call("GET", "/v1/observations/"+record, "", nil)
		_, highlights := owner.Call("GET", "/v1/observations/"+record+"/highlights", "", nil)
		d := ask(w, owner, discussPath, question("What is this?", map[string]any{"observation_id": record}))
		if n := interpretationsOf(owner, record); len(n) != 0 {
			t.Errorf("kept without being asked: %+v", n)
		}
		body := map[string]any{"discussion_id": d.ID, "turn": 1}
		kept := keep(owner, http.StatusCreated, record, body)
		if kept.Author != "local_agent" || kept.Model == "" || kept.Question != "What is this?" || kept.Record != record || !strings.Contains(kept.text(), "98.5 MHz [1]") {
			t.Fatalf("%+v", kept)
		}
		if !slices.ContainsFunc(kept.Parts, func(p part) bool { return p.Kind == "not_found" }) || !slices.ContainsFunc(kept.Parts, func(p part) bool { return p.Kind == "unknown_source" }) {
			t.Errorf("the marks are gone: %+v", kept.Parts)
		}
		if len(kept.Sources) != 1 || kept.Sources[0].Number != 1 {
			t.Errorf("sources %+v", kept.Sources)
		}
		if f := kept.FollowUps; len(f) != 1 || f[0].ProfileID != "fm_baseline" || f[0].Title != "FM baseline" || f[0].Approved != nil {
			t.Errorf("follow-ups %+v", f)
		}
		if again := keep(owner, http.StatusOK, record, body); again.ID != kept.ID {
			t.Errorf("kept twice: %+v", again)
		}
		for _, wrong := range []map[string]any{{"discussion_id": d.ID, "turn": 2}, {"discussion_id": "dis_none", "turn": 1}} {
			owner.Refused(404, "not_found", "POST", interpretationsPath(record), "", wrong)
		}
		owner.Refused(404, "not_found", "POST", interpretationsPath("obs_none"), "", body)

		testkit.Want[any](owner, http.StatusNoContent, "DELETE", discussPath+"/"+d.ID, "", nil)
		if all := interpretationsOf(owner, record); len(all) != 1 || all[0].text() != kept.text() {
			t.Errorf("after the discussion was deleted: %+v", all)
		}
		if _, after := owner.Call("GET", "/v1/observations/"+record, "", nil); string(after) != string(before) {
			t.Errorf("the record changed:\n%s\n%s", before, after)
		}
		if _, after := owner.Call("GET", "/v1/observations/"+record+"/highlights", "", nil); string(after) != string(highlights) {
			t.Error("the highlights changed")
		}
		if n := len(scans(w)); n != 0 {
			t.Errorf("%d scans started", n)
		}
		if e := w.Events("interpretation.added"); len(e) != 1 || strings.Contains(string(e[0].Data), "98.5") {
			t.Errorf("events %+v", e)
		}
	})
}

// J. While the model answers there is nothing to keep, and an answer that failed is none.
func TestJ_OnlyAnAnswerCanBeKept(t *testing.T) {
	s := says(testkit.ModelSay{Breaks: "out of memory"})
	discussing(t, s, func(w *testkit.World) {
		record := w.Records()[0].ID
		d := ask(w, w.Owner(), discussPath, question("What is this?", nil))
		w.Owner().Refused(409, "invalid_state", "POST", interpretationsPath(record), "", map[string]any{"discussion_id": d.ID, "turn": 1})
	})
}

// J. A follow-up runs once someone approves it, names the job that led to it, and stays in the budget.
func TestJ_AnApprovedFollowUp(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		first := w.Owner().Submit("first-scan", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		w.Sleep(10 * time.Second)
		record := w.Observations()[0].ID
		_, broker := w.Broker("broker")
		thinker := w.As(broker.Mint("mint-thinker", testkit.ForRun("thinker", "observe", "submit")).Token)
		note := keep(thinker, http.StatusCreated, record, opinion("A new carrier. I cannot tell whose."))
		if note.Author != "agent" || note.AgentID == "" || note.Model != "" || len(note.Sources) != 0 {
			t.Errorf("%+v", note)
		}
		w.Sleep(time.Minute)
		if n := len(w.Rx.Calls()); n != 1 {
			t.Fatalf("the receiver ran %d times before anyone approved it", n)
		}

		// Another agent approves it, although it may not see the first job. It has one scan.
		limited := testkit.ForRun("worker", "observe", "submit")
		limited.MaxJobs = 1
		worker := w.As(broker.Mint("mint-worker", limited).Token)
		yes := testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60, Approves: note.ID}
		j := worker.Submit("approve-1", yes)
		if j.ParentJobID != first.ID || j.Interpreted != note.ID || j.FollowUpDepth != 1 {
			t.Errorf("job %+v", j)
		}
		worker.Refused(429, "budget_exhausted", "POST", "/v1/jobs", "approve-2", yes)
		w.Sleep(10 * time.Second)
		done := interpretationsOf(thinker, record)[0].FollowUps[0].Approved
		if done == nil || done.State != "succeeded" || done.ObservationID == "" || done.ObservationID == record {
			t.Errorf("approved %+v", done)
		}

		// Only what was recommended, and as it was recommended.
		owner := w.Owner()
		for name, wrong := range map[string]testkit.Scan{
			"another recipe":   {ProfileID: "weather", StartWithin: 60, Approves: note.ID},
			"other settings":   {ProfileID: "fm_baseline", StartWithin: 60, Approves: note.ID, BinWidthHz: 50_000},
			"live":             {ProfileID: "fm_baseline", StartWithin: 60, Approves: note.ID, Live: true},
			"a parent as well": {ProfileID: "fm_baseline", StartWithin: 60, Approves: note.ID, Parent: first.ID},
			"nothing there":    {ProfileID: "fm_baseline", StartWithin: 60, Approves: "int_none"},
		} {
			if name == "another recipe" {
				wrong.ProfileID = "look-closer"
				wrong.Range = &profile.Range{FromHz: 100e6, ToHz: 110e6}
			}
			if p := owner.Refused(400, "invalid_parameter", "POST", "/v1/jobs", "wrong-"+strings.ReplaceAll(name, " ", "-"), wrong); p.Detail == "" {
				t.Errorf("%s: %+v", name, p)
			}
		}
	})
}

// J. Follow-ups of follow-ups end at a depth that the owner sets. The owner may go on.
func TestJ_AChainEnds(t *testing.T) {
	depth := 2
	quietWith(t, func(w *testkit.World) { w.Cfg.Policy.FollowUps = &depth }, func(t *testing.T, w *testkit.World) {
		alone := w.As(w.Enroll("alone", "standalone", []string{"observe", "submit"}, []string{"fm_baseline"}).Secret)
		scan := testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60}
		last := alone.Submit("chain-key-0", scan)
		for i := 1; i <= 2; i++ {
			scan.Parent = last.ID
			if last = alone.Submit("chain-key-"+string(rune('0'+i)), scan); last.FollowUpDepth != i {
				t.Errorf("depth %d: %+v", i, last)
			}
			w.Sleep(5 * time.Second)
		}
		runs := len(w.Rx.Calls())
		scan.Parent = last.ID
		if p := alone.Refused(422, "declined", "POST", "/v1/jobs", "chain-key-3", scan); p.Reason != "follow_up_too_deep" {
			t.Errorf("%+v", p)
		}
		scan.Parent, scan.Approves = "", keep(alone, http.StatusCreated, w.Owner().Job(last.ID).ObservationID, opinion("Again.")).ID
		if p := alone.Refused(422, "declined", "POST", "/v1/jobs", "chain-key-4", scan); p.Reason != "follow_up_too_deep" {
			t.Errorf("%+v", p)
		}
		w.Sleep(10 * time.Second)
		if n := len(w.Rx.Calls()); n != runs {
			t.Errorf("%d more scans", n-runs)
		}
		if j := w.Owner().Submit("chain-key-5", scan); j.FollowUpDepth != 3 {
			t.Errorf("the owner: %+v", j)
		}
	})
}

// J. Who may write, remove and see what.
func TestJ_WhoMayInterpret(t *testing.T) {
	s := says(testkit.ModelSay{Text: "Nothing special."})
	discussing(t, s, func(w *testkit.World) {
		every, record := []string{"fm_baseline"}, w.Records()[0].ID
		client := func(name string, scopes ...string) testkit.Caller {
			return w.As(w.Enroll(name, "standalone", scopes, every).Secret)
		}
		writer, asker, reader := client("writer", "observe", "submit"), client("asker", "observe", "discuss"), client("reader", "observe")
		note := keep(writer, http.StatusCreated, record, map[string]any{"text": "Mine."})
		if note.Author != "login" || note.ClientID == "" {
			t.Errorf("%+v", note)
		}
		reader.Refused(403, "forbidden", "POST", interpretationsPath(record), "", map[string]any{"text": "x"})
		asker.Refused(403, "forbidden", "POST", interpretationsPath(record), "", map[string]any{"text": "x"})

		d := ask(w, asker, discussPath, question("?", nil))
		answer := map[string]any{"discussion_id": d.ID, "turn": 1}
		writer.Refused(403, "forbidden", "POST", interpretationsPath(record), "", answer)
		client("other", "observe", "discuss").Refused(404, "not_found", "POST", interpretationsPath(record), "", answer)
		answered := keep(asker, http.StatusCreated, record, answer)

		all := interpretationsOf(reader, record)
		if len(all) != 2 || all[0].ID != answered.ID || all[0].ClientID != "" || all[1].ClientID != "" {
			t.Errorf("a reader sees %+v", all)
		}
		for _, id := range []string{note.ID, "int_none"} {
			asker.Refused(404, "not_found", "DELETE", interpretationsPath(record)+"/"+id, "", nil)
		}
		testkit.Want[any](writer, http.StatusNoContent, "DELETE", interpretationsPath(record)+"/"+note.ID, "", nil)
		testkit.Want[any](w.Owner(), http.StatusNoContent, "DELETE", interpretationsPath(record)+"/"+answered.ID, "", nil)
		if left := interpretationsOf(reader, record); len(left) != 0 {
			t.Errorf("left %+v", left)
		}
		if n := len(w.Events("interpretation.removed")); n != 2 {
			t.Errorf("%d events", n)
		}
		for i := range 20 {
			keep(writer, http.StatusCreated, record, map[string]any{"text": strings.Repeat("a", i+1)})
		}
		writer.Refused(409, "invalid_state", "POST", interpretationsPath(record), "", map[string]any{"text": "one too many"})
		for _, bad := range []map[string]any{
			{}, {"text": ""}, {"text": " "}, {"text": strings.Repeat("a", 4001)}, {"text": "x", "discussion_id": d.ID, "turn": 1}, {"discussion_id": d.ID},
			{"text": "x", "follow_ups": []any{map[string]any{"profile_id": "nope", "why": "x"}}},
			{"text": "x", "follow_ups": []any{map[string]any{"profile_id": "fm_baseline"}}},
			{"text": "x", "follow_ups": []any{map[string]any{"profile_id": "look-closer", "why": "x"}}},
		} {
			w.Owner().Refused(400, "invalid_parameter", "POST", interpretationsPath(record), "", bad)
		}
	})
}

// J. It goes when its record goes, and never with it into another.
func TestJ_ItGoesWithItsRecord(t *testing.T) {
	quietWith(t, func(w *testkit.World) { w.Cfg.Retention.Observations = 48 * time.Hour }, func(t *testing.T, w *testkit.World) {
		owner := w.Owner()
		owner.Submit("first-scan", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		w.Sleep(10 * time.Second)
		record := w.Observations()[0].ID
		keep(owner, http.StatusCreated, record, opinion("Something."))
		w.Stop()
		w.Start()
		if n := len(interpretationsOf(owner, record)); n != 1 {
			t.Errorf("%d after a restart", n)
		}
		w.Sleep(72 * time.Hour)
		owner.Refused(404, "not_found", "GET", interpretationsPath(record), "", nil)
	})
}

// J. An agent does all of it with its tools, and the local agent does not read opinions as if they were data.
func TestJ_AgentsInterpretWithTools(t *testing.T) {
	s := says(testkit.ModelSay{Text: "Nothing special."})
	discussing(t, s, func(w *testkit.World) {
		record := w.Records()[0].ID
		_, broker := w.Broker("broker")
		agent := w.Agent(broker.Mint("mint-agent", testkit.ForRun("run", "observe", "submit")).Token)
		type shown struct {
			ID        string `json:"interpretation_id"`
			Author    string
			Text      string
			FollowUps []map[string]any `json:"follow_ups"`
		}
		body := opinion("A steady carrier.")
		body["observation_id"] = record
		added := testkit.Use[struct{ Interpretation shown }](agent, "aetherrf_add_interpretation", body).Interpretation
		if added.Author != "agent" || added.Text != "A steady carrier." || len(added.FollowUps) != 1 {
			t.Errorf("%+v", added)
		}
		read := testkit.Use[struct{ Interpretations []shown }](agent, "aetherrf_read_interpretations", map[string]any{"observation_id": record}).Interpretations
		if len(read) != 1 || read[0].ID != added.ID {
			t.Errorf("%+v", read)
		}
		got := testkit.Use[struct {
			Job struct {
				Interpreted string `json:"interpretation_id"`
				Depth       int    `json:"follow_up_depth"`
			}
		}](agent, "aetherrf_submit_scan", map[string]any{"profile_id": "fm_baseline", "idempotency_key": "agent-approves", "interpretation_id": added.ID})
		if got.Job.Interpreted != added.ID || got.Job.Depth != 1 {
			t.Errorf("%+v", got)
		}
		ask(w, w.Owner(), discussPath, question("What is this?", map[string]any{"observation_id": record}))
		for _, a := range s.asks() {
			if strings.Contains(told(a), "A steady carrier.") || slices.Contains(a.Tools, "aetherrf_read_interpretations") {
				t.Error("the local agent got an opinion as a source")
			}
		}
	})
}

// J. Where the owner sets no depth, there is one anyway.
func TestJ_TheUsualDepth(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		c := testkit.Want[struct {
			Policy struct {
				Depth *int `json:"follow_up_depth"`
			}
		}](w.Owner(), 200, "GET", "/v1/admin/configuration", "", nil)
		if c.Policy.Depth == nil || *c.Policy.Depth != 3 {
			t.Errorf("%+v", c)
		}
	})
}

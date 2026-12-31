package scenario

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type refreshed struct {
	Summary  string
	LookedAt *time.Time `json:"looked_at"`
	Every    int        `json:"every_seconds"`
	NextAt   *time.Time `json:"next_at"`
	MovedAt  *time.Time `json:"moved_at"`
	Round    *struct {
		ID, State, By, Reason string
		Done, Total           int
		Left                  *int `json:"seconds_left"`
		Steps                 []struct {
			Kind, State, Reason string
			ProfileID           string `json:"profile_id"`
			JobID               string `json:"job_id"`
			ObservationID       string `json:"observation_id"`
		}
	}
	Kinds []struct {
		Kind, Title, Summary string
		Can                  bool
		LookedAt             *time.Time `json:"looked_at"`
		Now                  *int
		Usual                *float64
	}
	News []struct {
		Kind, State, Title, Why string
		Now                     int
		Usual                   float64
		Hz                      int64  `json:"frequency_hz"`
		SignalType              string `json:"signal_type"`
		ObservationID           string `json:"observation_id"`
		Actions                 []string
	}
	NewsSummary string `json:"news_summary"`
}

func current(w *testkit.World) refreshed { return testkit.Get[refreshed](w, "/v1/refresh", nil) }

func startRefresh(c testkit.Caller, status int, body any) refreshed {
	return testkit.Want[refreshed](c, status, "POST", "/v1/refresh", "", body)
}

// steps is what became of each step, in short.
func (r refreshed) steps() string {
	if r.Round == nil {
		return ""
	}
	out := []string{}
	for _, s := range r.Round.Steps {
		out = append(out, strings.TrimPrefix(s.ProfileID, "find-")+" "+s.State)
	}
	return strings.Join(out, ", ")
}

const everyStep = "television-uhf done, television-vhf done, television-low done, fm-radio done, weather-radio done, aircraft-short done, ship-short done, devices-433-short done, reception-check done"

// anything is a station that can receive everything a refresh looks for, and has no schedule.
func anything(t *testing.T, f func(w *testkit.World, a *air)) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.Radio("listen"))
		w.Rx.Reads = true
		a := &air{tv: []int{25, 33}}
		a.over(w)
		f(w, a)
	})
}

// BS. One request looks for everything, one step after the other, and says how far it is.
func TestBS_OneRequestForEverything(t *testing.T) {
	anything(t, func(w *testkit.World, _ *air) {
		w.Start()
		defer w.Stop()
		r := current(w)
		if r.Round != nil || r.LookedAt != nil || r.Every != 0 || r.NextAt != nil || len(r.Kinds) != 7 || len(r.News) != 0 || r.Kinds[0].Now != nil || !r.Kinds[3].Can {
			t.Errorf("before %+v", r)
		}
		if len(w.Rx.Calls()) != 0 {
			t.Fatal("it looked without being asked")
		}
		first := startRefresh(w.Owner(), 202, nil)
		if first.Round == nil || first.Round.State != "running" || first.Round.By != "request" || first.Round.Total != 9 || first.Round.Left == nil || *first.Round.Left < 60 {
			t.Fatalf("started %+v", first.Round)
		}
		w.Sleep(12 * time.Second)
		again := startRefresh(w.Owner(), 200, nil) // A lost reply.
		if again.Round.ID != first.Round.ID || again.Round.Done != 2 || again.Round.Steps[2].State != "running" || again.Round.Steps[2].JobID == "" {
			t.Errorf("again %+v", again.Round)
		}
		w.Sleep(3 * time.Minute)
		r = current(w)
		if r.steps() != everyStep || r.Round.State != "done" || r.Round.Done != 9 || r.LookedAt == nil || r.Round.Left != nil {
			t.Errorf("afterwards %q, %+v", r.steps(), r)
		}
		if k := r.Kinds; *k[0].Now != 2 || *k[3].Now != 2 || k[3].Usual != nil || k[6].LookedAt == nil {
			t.Errorf("kinds %+v", k)
		}
		if len(r.News) != 0 || !strings.Contains(r.NewsSummary, "first") {
			t.Errorf("a first look has news: %+v, %q", r.News, r.NewsSummary)
		}
		if l := channelsNow(w, ""); l.said(0) != "25 here, 33 here" {
			t.Errorf("channels %q", l.said(0))
		}
		if n := w.Rx.Peak(); n != 1 {
			t.Errorf("%d at once", n)
		}
		jobs := w.Jobs()
		if len(jobs) != 9 || slices.ContainsFunc(jobs, func(j testkit.Job) bool {
			return j.RefreshID != first.Round.ID || j.State != "succeeded" || j.ClientID != "owner"
		}) {
			t.Errorf("jobs %+v", jobs)
		}
		// Only some of it, and nothing wrong.
		if r = startRefresh(w.Owner(), 202, map[string]any{"kinds": []string{"weather_radio", "television"}}); r.Round.Total != 4 || r.Round.Steps[0].Kind != "television" {
			t.Errorf("some %+v", r.Round)
		}
		for _, bad := range []any{map[string]any{"kinds": []string{"wifi"}}, map[string]any{"kinds": []string{}}, map[string]any{"kinds": []string{"ships", "ships"}}, map[string]any{"what": 1}} {
			w.Owner().Refused(400, "invalid_parameter", "POST", "/v1/refresh", "", bad)
		}
	})
}

// Whoever wants the radio gets it at once. The step is taken again afterwards.
func TestBS_ItGivesWay(t *testing.T) {
	anything(t, func(w *testkit.World, _ *air) {
		w.Start()
		defer w.Stop()
		startRefresh(w.Owner(), 202, map[string]any{"kinds": []string{"fm_radio", "ships"}})
		w.Sleep(7 * time.Second)
		stopped := current(w).Round.Steps[1]
		// Now or not at all, and it is now.
		j := w.Owner().Submit("live-0001", testkit.Scan{ProfileID: "listen", Live: true})
		w.Sleep(2 * time.Second)
		if j = w.Owner().Job(j.ID); j.State != "running" {
			t.Fatalf("live %+v", j)
		}
		if old := w.Owner().Job(stopped.JobID); old.State != "cancelled" || old.Reason != "made_way" || old.ObservationID != "" {
			t.Errorf("the step %+v", old)
		}
		w.Sleep(10 * time.Second)
		if r := current(w); r.steps() != "fm-radio done, ship-short waiting" || r.Round.State != "waiting" || !strings.Contains(r.Summary, "goes on") {
			t.Errorf("meanwhile %q, %+v", r.steps(), r.Round)
		}
		testkit.Want[testkit.Job](w.Owner(), 200, "POST", "/v1/jobs/"+j.ID+"/finish", "", nil)
		w.Sleep(70 * time.Second)
		if r := current(w); r.steps() != "fm-radio done, ship-short done" || r.Round.State != "done" {
			t.Errorf("afterwards %q", r.steps())
		}

		// Stopping its job stops all of it, and so does DELETE.
		for i, stop := range []func(id string){
			func(id string) { testkit.Want[testkit.Job](w.Owner(), 200, "POST", "/v1/jobs/"+id+"/cancel", "", nil) },
			func(string) { testkit.Want[refreshed](w.Owner(), 200, "DELETE", "/v1/refresh", "", nil) },
		} {
			r := startRefresh(w.Owner(), 202, nil)
			w.Sleep(time.Second)
			stop(current(w).Round.Steps[0].JobID)
			w.Sleep(time.Minute)
			if end := current(w); end.Round.ID != r.Round.ID || end.Round.State != "ended" || end.Round.Reason != "cancel_requested" || end.Round.Steps[8].State != "skipped" {
				t.Errorf("stop %d: %+v", i, end.Round)
			}
		}
		testkit.Want[refreshed](w.Owner(), 200, "DELETE", "/v1/refresh", "", nil)

		// The emergency stop ends it too, and declines a new one.
		startRefresh(w.Owner(), 202, nil)
		w.Sleep(time.Second)
		w.Owner().Call("POST", "/v1/admin/emergency-stop", "", nil)
		w.Sleep(time.Second)
		if r := current(w).Round; r.State != "ended" || r.Reason != "emergency_stop" {
			t.Errorf("held %+v", r)
		}
		w.Owner().Refused(422, "declined", "POST", "/v1/refresh", "", nil)
	})
}

// The station keeps itself current, and never holds anybody up.
func TestBS_ByItself(t *testing.T) {
	anything(t, func(w *testkit.World, _ *air) {
		w.Cfg.Refresh.Every = 30 * time.Minute
		w.Start()
		defer func() { w.Stop() }()
		w.Sleep(3 * time.Minute)
		r := current(w)
		if r.steps() != everyStep || r.Round.By != "station" || r.Every != 1800 || r.NextAt == nil || r.NextAt.Sub(w.Now()) > 30*time.Minute {
			t.Fatalf("after the start %q, %+v", r.steps(), r)
		}
		if l := channelsNow(w, ""); l.Kinds[0].Every != 1800 || l.Kinds[2].Every != 1800 {
			t.Errorf("the list does not say that it is renewed: %+v", l)
		}
		n := len(w.Rx.Calls())
		w.Sleep(25 * time.Minute)
		if len(w.Rx.Calls()) != n {
			t.Error("it looked again too early")
		}
		w.Sleep(6 * time.Minute)
		if got := len(w.Rx.Calls()); got != n+9 {
			t.Errorf("%d calls after half an hour, want 9 more than %d", got, n)
		}
		// Somebody watches for longer than that.
		j := w.Owner().Submit("live-0001", testkit.Scan{ProfileID: "listen", Live: true, StartWithin: 60})
		n = len(w.Rx.Calls()) + 1
		w.Sleep(time.Second)
		watching := w.Owner().Watch(j.ID)
		if watching.Status != 200 {
			t.Fatalf("watching answered %d", watching.Status)
		}
		w.Sleep(50 * time.Minute)
		if got := len(w.Rx.Calls()); got != n {
			t.Errorf("%d calls while someone listened, want %d", got, n)
		}
		testkit.Want[testkit.Job](w.Owner(), 200, "POST", "/v1/jobs/"+j.ID+"/finish", "", nil)
		watching.Leave()
		w.Sleep(5 * time.Second)
		// A round of the station becomes the one of who asks.
		if r = startRefresh(w.Owner(), 200, nil); r.Round.By != "request" || r.Round.Total != 9 {
			t.Errorf("taken over %+v", r.Round)
		}
		w.Sleep(3 * time.Minute)
		if r = current(w); r.steps() != everyStep {
			t.Errorf("taken over: %q", r.steps())
		}

		// A radio that is gone fails once, and not nine times.
		w.Rx.Fail(evidence.HardwareFault, evidence.ReasonDeviceNotFound)
		n = len(w.Rx.Calls())
		w.Sleep(35 * time.Minute)
		if r = current(w); len(w.Rx.Calls()) != n+1 || r.Round.State != "ended" || r.Round.Reason != "device_not_found" {
			t.Errorf("%d calls, %+v", len(w.Rx.Calls())-n, r.Round)
		}
		w.Rx.Script(nil)

		// Off, and still off after a restart.
		manager := w.As(w.Enroll("manager", "standalone", []string{"observe", "manage"}, nil).Secret)
		for _, bad := range []any{map[string]any{}, map[string]any{"every_seconds": 5}, map[string]any{"every_seconds": 90000}} {
			manager.Refused(400, "invalid_parameter", "PUT", "/v1/admin/refresh", "", bad)
		}
		testkit.Want[struct{}](manager, 204, "PUT", "/v1/admin/refresh", "", map[string]any{"every_seconds": 0})
		w.Sleep(time.Minute)
		w.Stop()
		w.Start()
		n = len(w.Rx.Calls())
		w.Sleep(2 * time.Hour)
		if r = current(w); len(w.Rx.Calls()) != n || r.Every != 0 || r.NextAt != nil {
			t.Errorf("%d calls while it is off, %+v", len(w.Rx.Calls())-n, r)
		}
		if e := w.Events("refresh.changed"); len(e) != 1 || e[0].ClientID == "" || !strings.Contains(string(e[0].Data), "every_seconds") {
			t.Errorf("events %+v", e)
		}
	})
}

// Schedules take their turn between two steps.
func TestBS_SchedulesGoOn(t *testing.T) {
	anything(t, func(w *testkit.World, _ *air) {
		w.Cfg.Duties = testkit.NewWorld(t).Cfg.Duties // Every minute.
		w.Cfg.Refresh.Every = 30 * time.Minute
		w.Start()
		defer w.Stop()
		w.Sleep(10 * time.Minute)
		done := 0
		for _, j := range w.Jobs() {
			if j.DutyID != "" && j.State == "succeeded" {
				done++
			}
		}
		if e := w.Events("duty.slots_missed"); done < 10 || len(e) != 0 || current(w).steps() != everyStep {
			t.Errorf("%d scans of the schedule, missed %+v, refresh %q", done, e, current(w).steps())
		}
	})
}

// An agent refreshes within its permissions, and nobody gets around theirs.
func TestBS_Permissions(t *testing.T) {
	anything(t, func(w *testkit.World, _ *air) {
		w.Start()
		defer w.Stop()
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		reader.Refused(403, "forbidden", "POST", "/v1/refresh", "", nil)
		none := w.As(w.Enroll("none", "standalone", []string{"observe", "submit"}, []string{"fm_baseline"}).Secret)
		none.Refused(403, "forbidden", "POST", "/v1/refresh", "", nil)
		scout := w.As(w.Enroll("scout", "standalone", []string{"observe", "submit", "cancel"}, []string{"find-fm-radio", "find-ship-short"}).Secret)
		scout.Refused(403, "forbidden", "POST", "/v1/refresh", "", map[string]any{"moved": true})
		r := startRefresh(scout, 202, nil)
		if r.Round.Steps[0].State != "skipped" || r.Round.Steps[0].Reason != "forbidden" {
			t.Errorf("steps %+v", r.Round.Steps)
		}
		w.Sleep(time.Second)
		// Others see that it runs, and not whose it is.
		if s := testkit.Want[refreshed](reader, 200, "GET", "/v1/refresh", "", nil).Round.Steps[3]; s.State != "running" || s.JobID != "" {
			t.Errorf("a stranger sees %+v", s)
		}
		other := w.As(w.Enroll("other", "standalone", []string{"observe", "submit", "cancel"}, []string{"finder"}).Secret)
		if o := startRefresh(other, 200, nil); o.Round.ID != r.Round.ID {
			t.Errorf("a second round began")
		}
		other.Refused(403, "forbidden", "DELETE", "/v1/refresh", "", nil)
		w.Sleep(2 * time.Minute)
		if got := testkit.Want[refreshed](scout, 200, "GET", "/v1/refresh", "", nil); got.Round.State != "done" || len(w.Rx.Calls()) != 2 {
			t.Errorf("%d calls, %+v", len(w.Rx.Calls()), got.Round)
		}
	})
}

func finderGrant(jobs int) testkit.GrantRequest {
	g := testkit.ForRun("run-1", "observe", "submit")
	g.Profiles, g.MaxJobs = []string{"finder"}, jobs
	return g
}

// Each step is one of the scans of a grant.
func TestBS_AgentsPayForIt(t *testing.T) {
	anything(t, func(w *testkit.World, _ *air) {
		w.Start()
		defer w.Stop()
		broker := w.As(w.Enroll("agents", "broker", testkit.AllScopes, []string{"finder"}).Secret)
		g := broker.Mint("grant-01", finderGrant(3))
		agent := w.Agent(g.Token)
		if r := testkit.Use[refreshed](agent, "aetherrf_refresh", map[string]any{}); r.Round.Total != 9 {
			t.Fatalf("round %+v", r.Round)
		}
		w.Sleep(2 * time.Minute)
		r := testkit.Use[refreshed](agent, "aetherrf_read_refresh", map[string]any{})
		if r.Round.State != "ended" || r.Round.Reason != "budget_exhausted" || r.Round.Done != 3 || len(w.Rx.Calls()) != 3 {
			t.Errorf("%d calls, %+v", len(w.Rx.Calls()), r.Round)
		}
		w.As(g.Token).Refused(429, "budget_exhausted", "POST", "/v1/refresh", "", nil)

		g = broker.Mint("grant-02", finderGrant(20))
		testkit.Use[refreshed](w.Agent(g.Token), "aetherrf_refresh", map[string]any{"kinds": []string{"ships", "aircraft"}})
		w.Sleep(time.Second)
		testkit.Want[testkit.Grant](broker, 200, "POST", "/v1/grants/"+g.ID+"/revoke", "", nil)
		w.Sleep(time.Minute)
		if r = current(w); r.Round.State != "ended" || r.Round.Reason != "grant_revoked" || len(w.Rx.Calls()) != 4 {
			t.Errorf("revoked: %d calls, %+v", len(w.Rx.Calls()), r.Round)
		}
	})
}

package scenario

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type tuning struct {
	Program bool
	Ranges  []struct {
		From   int64 `json:"from_hz"`
		To     int64 `json:"to_hz"`
		Signal string
	}
}

type classStart struct {
	Class     string
	Available bool
	Profiles  []string
	Total     int `json:"profiles_total"`
	Tune      *tuning
}

type startList struct {
	Start struct {
		Method, Path, Once, Live string
		Classes                  []classStart
	}
	Outputs []output
}

func (l startList) class(t *testing.T, name string) classStart {
	t.Helper()
	i := slices.IndexFunc(l.Start.Classes, func(c classStart) bool { return c.Class == name })
	if i < 0 {
		t.Fatalf("no class %s in %+v", name, l.Start.Classes)
	}
	return l.Start.Classes[i]
}

func starts(c testkit.Caller) startList {
	return testkit.Want[startList](c, http.StatusOK, "GET", "/v1/outputs", "", nil)
}

// plentiful is a station with a recipe for listening and one for television.
func plentiful(w *testkit.World) {
	w.Rx.Reads, w.Rx.Shows, w.Rx.Space, w.Rx.Says, w.Cfg.Duties = true, true, true, songs, nil
	w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.Radio("listen"), testkit.Watch("watch"))
}

var mycelisScopes = []string{"observe", "submit", "cancel", "live", "discuss"}

// BF. The list says for each login what it may start, and how.
func TestBF_TheListSaysHowToStart(t *testing.T) {
	world(t, func(w *testkit.World) {
		plentiful(w)
		w.Start()
		defer w.Stop()
		_, broker := w.Broker("other")
		for _, c := range []struct {
			who        string
			caller     testkit.Caller
			once, live string
			listen     []string
		}{
			{"owner", w.Owner(), "self", "self", []string{"listen"}},
			{"broker", w.As(w.Enroll("mycelis", "broker", mycelisScopes, []string{"listen"}).Secret), "grant", "grant", []string{"listen"}},
			{"program", w.As(w.Enroll("program", "standalone", []string{"observe", "submit"}, []string{"fm_baseline"}).Secret), "self", "no", nil},
			{"reader", w.As(w.Enroll("reader", "standalone", []string{"observe"}, []string{"listen"}).Secret), "no", "no", []string{"listen"}},
			{"agent", w.As(broker.Mint("mint-run-1", testkit.ForRun("run-1", "observe", "submit")).Token), "self", "no", nil},
		} {
			got := starts(c.caller)
			if got.Start.Method != "POST" || got.Start.Path != "/v1/jobs" || got.Start.Once != c.once || got.Start.Live != c.live {
				t.Errorf("%s: %+v", c.who, got.Start)
			}
			if audio := got.class(t, "broadcast_audio"); !audio.Available || !slices.Equal(audio.Profiles, c.listen) {
				t.Errorf("%s: %+v", c.who, audio)
			}
			for _, o := range got.Outputs {
				for _, m := range o.MadeBy {
					if got.class(t, m.Class).Available != m.Available {
						t.Errorf("%s: %s of %s is said to be there and not", c.who, m.Class, o.Name)
					}
				}
			}
		}
		finds := starts(w.As(w.Enroll("finds", "standalone", []string{"observe", "submit"}, []string{"finder"}).Secret))
		if got := finds.class(t, "iss_sstv"); got.Tune != nil || !slices.Contains(got.Profiles, "find-pictures-437") {
			t.Errorf("%+v", got)
		}
		if n := len(w.Rx.Calls()); n != 0 {
			t.Errorf("%d receiver calls", n)
		}
	})
}

// BF. Without a radio for it, nothing is available, and the class still says what it would take.
func TestBF_WithoutARadioForIt(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		if tv := starts(w.Owner()).class(t, "broadcast_tv"); tv.Available || len(tv.Profiles) != 0 || tv.Tune == nil || !tv.Tune.Program {
			t.Errorf("%+v", tv)
		}
	})
}

// BF. Every end of every range that the list names can be asked for, and the frequency beyond cannot.
func TestBF_TheRangesAreRight(t *testing.T) {
	world(t, func(w *testkit.World) {
		plentiful(w)
		w.Start()
		defer w.Stop()
		n := 0
		for class, by := range map[string]string{"broadcast_audio": "listen", "broadcast_tv": "watch"} {
			c := starts(w.Owner()).class(t, class)
			if c.Tune == nil || c.Tune.Program != (by == "watch") {
				t.Fatalf("%+v", c)
			}
			for _, r := range c.Tune.Ranges {
				for hz, code := range map[int64]int{r.From: 202, r.To: 202, r.From - 100_000: 400, r.To + 100_000: 400} {
					n++
					scan := testkit.Scan{ProfileID: by, StartWithin: 60, Tune: &profile.Tune{FrequencyHz: hz, Seconds: 5}}
					if got, body := w.Owner().Call("POST", "/v1/jobs", fmt.Sprintf("range-%04d", n), scan); got != code {
						t.Errorf("%s at %d: got %d, want %d: %s", class, hz, got, code, body)
					}
				}
			}
		}
	})
}

// BF. From the list to a stored output, through a grant, with nothing that the list does not say.
func TestBF_FromTheListToTheOutput(t *testing.T) {
	world(t, func(w *testkit.World) {
		plentiful(w)
		w.Start()
		defer w.Stop()
		login := w.Enroll("mycelis", "broker", mycelisScopes, []string{"listen", "watch", "finder"})
		broker := w.As(login.Secret)
		list := starts(broker)
		onAir := map[string]int64{"broadcast_audio": 98_500_000, "broadcast_tv": 539_000_000} // An even channel is off the air.
		for _, name := range []string{"sound", "station_text", "video", "pictures", "messages", "spectrum"} {
			i := slices.IndexFunc(list.Outputs, func(o output) bool { return o.Name == name })
			o := list.Outputs[i]
			with := list.class(t, o.MadeBy[0].Class)
			scan := testkit.Scan{ProfileID: with.Profiles[0], StartWithin: 600}
			if name == "pictures" { // Nothing is sent on the other of the two frequencies.
				scan.ProfileID = with.Profiles[slices.Index(with.Profiles, "find-pictures-437")]
			}
			if with.Tune != nil {
				scan.Tune = &profile.Tune{FrequencyHz: onAir[with.Class], Seconds: 10}
			}
			ask := testkit.ForRun("run-"+strings.ReplaceAll(name, "_", "-"), "observe", "submit", "live")
			ask.Profiles, ask.TTL = []string{scan.ProfileID}, 3600
			agent := w.As(broker.Mint("mint-"+name, ask).Token)
			broker.Refused(http.StatusForbidden, "forbidden", "POST", "/v1/jobs", "self-"+name, scan)
			j := agent.Submit("start-"+name, scan)
			for range 200 {
				if j = broker.Job(j.ID); j.ObservationID != "" {
					break
				}
				w.Sleep(5 * time.Second)
			}
			if j.State != "succeeded" {
				t.Fatalf("%s: %+v", name, j)
			}
			got := testkit.Want[struct{ Holds []string }](broker, 200, "GET", "/v1/observations/"+j.ObservationID, "", nil)
			if !slices.ContainsFunc(o.Holds, func(h string) bool { return slices.Contains(got.Holds, h) }) {
				t.Errorf("%s: the record holds %v, and not one of %v", name, got.Holds, o.Holds)
			}
		}
	})
}

// BF. An agent gets the same for one output.
func TestBF_AnAgentGetsIt(t *testing.T) {
	quietWith(t, plentiful, func(t *testing.T, w *testkit.World) {
		agent := w.Agent(w.Enroll("agent", "standalone", []string{"observe", "submit"}, []string{"listen", "finder"}).Secret)
		one := testkit.Use[startList](agent, listTool, args{"name": "sound"})
		if got := one.class(t, "broadcast_audio"); one.Start.Once != "self" || one.Start.Live != "no" || len(one.Start.Classes) != 1 ||
			got.Total != 1 || got.Tune == nil || got.Tune.Ranges[0].From < 87_000_000 {
			t.Errorf("%+v", one.Start)
		}
		if got := testkit.Use[startList](agent, listTool, args{"name": "spectrum"}).class(t, "spectrum_sweep"); len(got.Profiles) != 10 || got.Total <= 10 {
			t.Errorf("%+v", got)
		}
		for _, a := range []args{{}, {"name": "coverage"}} {
			if got := testkit.Use[map[string]any](agent, listTool, a); got["start"] != nil {
				t.Errorf("%v: %v", a, got["start"])
			}
		}
	})
}

// BF. The local agent counts what a broker may pass on, and an agent with a grant does it.
func TestBF_AnActionForABroker(t *testing.T) {
	s := says(fine)
	onPage(t, s, func(w *testkit.World) {
		broker := w.As(w.Enroll("mycelis", "broker", mycelisScopes, []string{"listen"}).Secret)
		d := askPage(w, broker, discussPath, say("play 98.5", true))
		do := d.action()
		if do == nil || do.Action != "listen" || do.ProfileID != "listen" || do.FrequencyHz != 98_500_000 {
			t.Fatalf("%+v: %s", do, told(s.asks()[0]))
		}
		if len(d.Turns[0].Scans) != 0 {
			t.Errorf("the station started %+v", d.Turns[0].Scans)
		}
		ask := testkit.ForRun("run-1", "observe", "submit", "live")
		ask.Profiles = []string{do.ProfileID}
		agent := w.As(broker.Mint("mint-run-1", ask).Token)
		j := agent.Submit("listen-01", testkit.Scan{ProfileID: do.ProfileID, StartWithin: 60, Live: true, Tune: &profile.Tune{FrequencyHz: do.FrequencyHz}})
		w.Sleep(time.Second)
		stream := broker.Watch(j.ID)
		w.Sleep(30 * time.Second) // Longer than a session that nobody watches.
		if got := broker.Job(j.ID); got.State != "running" {
			t.Fatalf("%+v", got)
		}
		testkit.Want[map[string]any](broker, 200, "PUT", "/v1/jobs/"+j.ID+"/recording", "", map[string]any{"on": true})
		w.Sleep(5 * time.Second)
		testkit.Want[testkit.Job](broker, 200, "POST", "/v1/jobs/"+j.ID+"/finish", "", nil)
		w.Sleep(5 * time.Second)
		if !stream.Ended() {
			t.Error("the stream goes on")
		}
		if got := testkit.Want[struct{ Holds []string }](broker, 200, "GET", "/v1/observations/"+broker.Job(j.ID).ObservationID, "", nil); !slices.Contains(got.Holds, "audio") {
			t.Errorf("%+v", got)
		}
	})
}

// BF. A broker that may not pass something on is told so, and its list does not deny what it may.
func TestBF_WhatABrokerIsTold(t *testing.T) {
	s := says(testkit.ModelSay{Text: "Many things."})
	onPage(t, s, func(w *testkit.World) {
		list := func(scopes ...string) string {
			c := w.As(w.Enroll("b-"+strings.Join(scopes, "-"), "broker", append([]string{"observe", "discuss"}, scopes...), []string{"listen"}).Secret)
			ask(w, c, discussPath, say("what can you do?", false))
			return s.asks()[len(s.asks())-1].Messages[0].Content
		}
		if got := list("submit", "live"); strings.Contains(got, "login may not") {
			t.Errorf("%s", got)
		}
		if got := list("submit"); strings.Contains(got, "login may not scan") || !strings.Contains(got, "may not go live") {
			t.Errorf("%s", got)
		}
		if got := list(); !strings.Contains(got, "login may not scan") {
			t.Errorf("%s", got)
		}
	})
}

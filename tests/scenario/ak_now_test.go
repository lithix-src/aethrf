package scenario

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type nowTurn struct {
	State, Reason string
	Looked        *struct{ From, At, Detail string }
	Show          *struct {
		Visual        string
		ObservationID string `json:"observation_id"`
	}
	Scans []struct {
		ProfileID     string `json:"profile_id"`
		State, Why    string
		Reason        string
		ObservationID string `json:"observation_id"`
	}
	Proposals []struct {
		ProfileID string `json:"profile_id"`
		MayStart  bool   `json:"may_start"`
	}
}

type nowTalk struct {
	ID, State string
	Turns     []nowTurn
	Sources   []struct {
		Title, Tool string
		Arguments   map[string]any
	}
}

func looking(text string, operate bool) map[string]any {
	return map[string]any{"question": text, "look": true, "operate": operate}
}

func askNow(w *testkit.World, c testkit.Caller, path string, body any) nowTalk {
	w.T.Helper()
	return testkit.Want[nowTalk](c, 200, "GET", discussPath+"/"+ask(w, c, path, body).ID, "", nil)
}

func (d nowTalk) recipes() (out []string) {
	for _, s := range d.Turns[len(d.Turns)-1].Scans {
		out = append(out, s.ProfileID)
	}
	return out
}

// everything shows a signal without a name at 385 MHz in every scan that covers it.
func everything(w *testkit.World) {
	w.Rx.Script(func(_ context.Context, req receiver.Request) (evidence.Evidence, error) {
		start := w.Rx.Now()
		time.Sleep(2 * time.Second)
		p := req.Profile
		s := testkit.Band(p.Sweep.StartHz, 100_000, int((p.Sweep.StopHz-p.Sweep.StartHz)/100_000), 385_050_000)
		return evidence.Evidence{Mode: w.Rx.AsMode, HardwareSerial: testkit.Serial, StartedAt: start, EndedAt: w.Rx.Now(), Spectrum: s, Sweeps: 1, AppliedGains: p.Gains(),
			Summary: &evidence.Summary{PeakDB: -40, PeakHz: 385_050_000, MedianDB: -80}}, nil
	})
}

// AK. The station looks at everything, follows up on what has no name, and gives the model both.
func TestAK_OneQuestionLooksAndFollowsUp(t *testing.T) {
	s := says(testkit.ModelSay{Text: "One signal without a name [1]."})
	discussing(t, s, func(w *testkit.World) {
		everything(w)
		d := askNow(w, w.Owner(), discussPath, looking("What are the strongest signals right now, besides Wi-Fi?", true))
		turn := d.Turns[0]
		if got := d.recipes(); !slices.Equal(got, []string{"reception-check", "look-closer"}) || turn.Scans[0].State != "succeeded" || turn.Scans[1].Why == "" {
			t.Fatalf("%+v", turn)
		}
		if turn.Looked == nil || turn.Looked.From != "scan" || turn.Looked.At == "" || turn.State != "answered" {
			t.Errorf("looked %+v", turn.Looked)
		}
		if len(d.Sources) != 2 || d.Sources[0].Tool != "aetherrf_read_snapshot" || d.Sources[0].Arguments["observation_id"] != turn.Scans[0].ObservationID || d.Sources[1].Arguments["observation_id"] != turn.Scans[1].ObservationID {
			t.Errorf("sources %+v", d.Sources)
		}
		asks := s.asks()
		if got := told(asks[0]); len(asks) != 1 || !strings.Contains(got, "385.05") || !strings.Contains(got, "just now for this question") {
			t.Errorf("asked %d times, the model was told %s", len(asks), got)
		}
	})
}

// AK. The scan fits the question.
func TestAK_TheScanFitsTheQuestion(t *testing.T) {
	for text, want := range map[string]string{
		"What is on the air?":                              "reception-check",
		"which aircraft do you hear right now?":            "find-aircraft-messages",
		"Are there any ships near now?":                    "find-ship-messages",
		"Is there anything at 433.92 MHz at the moment?":   "look-closer",
		"Which FM radio stations can you receive?":         "find-fm-radio",
		"Is a weather radio station on the air right now?": "find-weather-radio",
		"Is there a weather radio station on the air?":     "find-weather-radio",
		"try again with active scanning":                   "reception-check",
		"strongest signals now, not FM radio":              "reception-check",
		"Which aircraft did you hear yesterday?":           "",
		"What stands out in the newest scan?":              "",
		"How does a signal become a record?":               "",
		"What is 1090 MHz for?":                            "",
	} {
		t.Run(text, func(t *testing.T) {
			discussing(t, says(testkit.ModelSay{Text: "Done."}), func(w *testkit.World) {
				w.Rx.Reads = true
				d := askNow(w, w.Owner(), discussPath, looking(text, true))
				got := d.recipes()
				if want == "" && (len(got) != 0 || d.Turns[0].Looked != nil) || want != "" && (len(got) == 0 || got[0] != want) {
					t.Errorf("scans %v, looked %+v", got, d.Turns[0].Looked)
				}
			})
		})
	}
}

// AK. A live view that runs is used as it is. It needs no permission to scan.
func TestAK_FromTheLiveView(t *testing.T) {
	s := says(testkit.ModelSay{Text: "FM radio [1]."})
	discussing(t, s, func(w *testkit.World) {
		j := w.Owner().Submit("live-0001", testkit.Scan{ProfileID: "fm_baseline", Live: true, StartWithin: 60})
		w.Sleep(time.Second)
		watching := w.Owner().Watch(j.ID)
		defer watching.Leave()
		before := len(w.Jobs())
		d := askNow(w, w.Owner(), discussPath, looking("What do you see right now?", false))
		if l := d.Turns[0].Looked; l == nil || l.From != "live" || l.At == "" || len(w.Jobs()) != before || len(d.Turns[0].Proposals) != 0 {
			t.Fatalf("%+v", d.Turns[0])
		}
		if d.Sources[0].Tool != "live_view" || d.Sources[0].Arguments["job_id"] != j.ID {
			t.Errorf("sources %+v", d.Sources)
		}
		if got := told(s.asks()[0]); !strings.Contains(got, "94.95") || !strings.Contains(got, `"pattern":"steady"`) {
			t.Errorf("the model was told %s", got)
		}
		if got := w.Owner().Job(j.ID).State; got != "running" {
			t.Errorf("the live view is %s", got)
		}
		// Someone who may not see that job does not get it either.
		ann := w.As(w.Enroll("ann", "standalone", []string{"observe", "discuss"}, nil).Secret)
		if l := askNow(w, ann, discussPath, looking("What do you see right now?", false)).Turns[0].Looked; l == nil || l.From != "records" {
			t.Errorf("another login got %+v", l)
		}
	})
}

// AK. The live view may run on any radio of the station.
func TestAK_FromTheLiveViewOfAnotherRadio(t *testing.T) {
	discussing(t, says(testkit.ModelSay{Text: "FM radio [1]."}), func(w *testkit.World) {
		w.Host.Plug(atticBoard)
		w.Register("attic", atticBoard, "In the attic")
		scan := on("attic")
		scan.Live, scan.StartWithin = true, 60
		j := w.Owner().Submit("live-0001", scan)
		w.Sleep(time.Second)
		watching := w.Owner().Watch(j.ID)
		defer watching.Leave()
		d := askNow(w, w.Owner(), discussPath, looking("What do you see right now?", false))
		if l := d.Turns[0].Looked; l == nil || l.From != "live" || d.Sources[0].Arguments["job_id"] != j.ID {
			t.Errorf("%+v from %+v", l, d.Sources)
		}
	})
}

// AK. Without permission it proposes the look, and old records are not passed off as new.
func TestAK_ItProposesTheLook(t *testing.T) {
	for text, want := range map[string]string{
		"What is on the air?":                              "reception-check",
		"Is a weather radio station on the air right now?": "find-weather-radio",
	} {
		t.Run(text, func(t *testing.T) { proposesTheLook(t, text, want) })
	}
}

func proposesTheLook(t *testing.T, text, want string) {
	s := says(testkit.ModelSay{Text: "From the records [2]."})
	discussing(t, s, func(w *testkit.World) {
		d := askNow(w, w.Owner(), discussPath, looking(text, false))
		turn := d.Turns[0]
		if len(scans(w)) != 0 || turn.Looked == nil || turn.Looked.From != "records" || turn.Looked.Detail == "" {
			t.Errorf("%+v", turn)
		}
		if len(turn.Proposals) != 1 || turn.Proposals[0].ProfileID != want || !turn.Proposals[0].MayStart {
			t.Errorf("proposals %+v", turn.Proposals)
		}
	})
}

// AK. If it cannot look, everyone is told why.
func TestAK_WhenItCannotLook(t *testing.T) {
	s := says(testkit.ModelSay{Text: "It could not look."})
	discussing(t, s, func(w *testkit.World) {
		w.Owner().Call("POST", "/v1/admin/emergency-stop", "", nil)
		turn := askNow(w, w.Owner(), discussPath, looking("What is on the air?", true)).Turns[0]
		if turn.Looked == nil || turn.Looked.From != "records" || !strings.Contains(turn.Looked.Detail, "emergency_stop") || turn.State != "answered" {
			t.Errorf("%+v", turn)
		}
		if got := told(s.asks()[0]); !strings.Contains(got, "emergency_stop") {
			t.Errorf("the model was not told: %s", got)
		}
	})
}

// AK. Nothing looks unless it was asked to.
func TestAK_NoLookByDefault(t *testing.T) {
	discussing(t, says(testkit.ModelSay{Text: "Done."}), func(w *testkit.World) {
		turn := askNow(w, w.Owner(), discussPath, allowed("What is on the air?")).Turns[0]
		if turn.Looked != nil || len(scans(w)) != 0 {
			t.Errorf("%+v", turn)
		}
	})
}

// AK. The owner's switch only says how the page starts, survives a restart, and older programs
// that do not know it do not change it.
func TestAK_TheSwitchOfThePage(t *testing.T) {
	type ui struct {
		Advanced bool  `json:"advanced_rf_controls"`
		Looks    *bool `json:"agent_looks_live"`
	}
	const path = "/v1/admin/ui-settings"
	world(t, func(w *testkit.World) {
		w.Start()
		defer func() { w.Stop() }()
		shown := func() ui {
			return testkit.Want[struct{ UI ui }](w.Owner(), 200, "GET", "/v1/admin/configuration", "", nil).UI
		}
		if got := shown(); got.Looks == nil || !*got.Looks {
			t.Errorf("at first %+v", got)
		}
		testkit.Want[ui](w.Owner(), 200, "PUT", path, "", map[string]any{"advanced_rf_controls": false, "agent_looks_live": false})
		testkit.Want[ui](w.Owner(), 200, "PUT", path, "", map[string]any{"advanced_rf_controls": true})
		w.Stop()
		w.Start()
		if got := shown(); !got.Advanced || got.Looks == nil || *got.Looks {
			t.Errorf("after a restart %+v", got)
		}
	})
}

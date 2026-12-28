package scenario

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

type output struct {
	Name, Title, Form string
	Shows, How, Page  string
	When, Needs       []string
	Signals, Holds    []string
	MadeBy            []struct {
		Class     string
		Available bool
	} `json:"made_by"`
	Available bool
	Reason    string
	Data      []struct {
		When, Method, Path string
		MediaType          string `json:"media_type"`
		Field, Tool        string
	}
}

type outputList struct {
	Version  string
	Revision int
	Outputs  []output
	Changes  []struct {
		Revision       int
		Change, Detail string
		Outputs        []string
	}
}

func (l outputList) of(t *testing.T, name string) output {
	t.Helper()
	i := slices.IndexFunc(l.Outputs, func(o output) bool { return o.Name == name })
	if i < 0 {
		t.Fatalf("no output %s", name)
	}
	return l.Outputs[i]
}

func outputs(w *testkit.World, q url.Values) outputList {
	w.T.Helper()
	return testkit.Get[outputList](w, "/v1/outputs", q)
}

// BA. A service learns every output, and how to get and show each, without using the receiver.
func TestBA_EveryOutputSaysHowToGetAndShowIt(t *testing.T) {
	reading(t, func(w *testkit.World) {
		_, own := service(w, "mycelis", "observe")
		list := testkit.Want[outputList](own, http.StatusOK, "GET", "/v1/outputs", "", nil)
		for _, name := range []string{"record", "highlights", "changes", "map", "spectrum", "waterfall", "level", "activity", "messages", "sound", "answer", "coverage", "events"} {
			list.of(t, name)
		}
		for _, o := range list.Outputs {
			if !slices.Contains([]string{"text", "picture", "sound", "list"}, o.Form) || o.Title == "" || o.Shows == "" || o.How == "" || len(o.Data) == 0 {
				t.Errorf("%+v", o)
			}
			if o.Available != (o.Reason == "") {
				t.Errorf("%s is available: %v, %q", o.Name, o.Available, o.Reason)
			}
		}
		sound := list.of(t, "sound")
		if sound.Form != "sound" || !slices.Equal(sound.Holds, []string{"audio"}) || !slices.Equal(sound.When, []string{"live", "stored"}) ||
			!slices.Equal(sound.Signals, []string{"fm_broadcast", "weather_radio"}) {
			t.Errorf("%+v", sound)
		}
		if n := len(w.Rx.Calls()); n != 0 {
			t.Errorf("%d receiver calls", n)
		}
	})
}

// BA. One number says that there is something new, and the list says what.
func TestBA_OnlyWhatIsNew(t *testing.T) {
	reading(t, func(w *testkit.World) {
		all := outputs(w, nil)
		station := testkit.Get[struct {
			Version  string
			Revision int `json:"outputs_revision"`
		}](w, "/v1/station", nil)
		if station.Revision != all.Revision || station.Version != all.Version {
			t.Errorf("the status says %+v, and the list %d of %s", station, all.Revision, all.Version)
		}
		if len(all.Changes) != all.Revision || all.Changes[0].Revision != 1 || all.Changes[0].Change != "added" {
			t.Fatalf("changes %+v", all.Changes)
		}
		before := outputs(w, url.Values{"after": {strconv.Itoa(all.Revision - 1)}})
		if len(before.Changes) != 1 || before.Changes[0].Revision != all.Revision || len(before.Outputs) != len(all.Outputs) {
			t.Errorf("after the one before: %+v", before.Changes)
		}
		// A service may also know a newer station than this one.
		for _, known := range []int{all.Revision, all.Revision + 5} {
			if now := outputs(w, url.Values{"after": {strconv.Itoa(known)}}); len(now.Changes) != 0 || now.Revision != all.Revision {
				t.Errorf("after %d: %+v", known, now.Changes)
			}
		}
		testkit.GetStatus[testkit.Problem](w, http.StatusBadRequest, "/v1/outputs", url.Values{"after": {"-1"}})
	})
}

// BA. What this station cannot make now says why. It is not left out, because old ones may be stored.
func TestBA_WhatThisStationCanMake(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties, w.Rx.Deaf = nil, true
		w.Start()
		defer w.Stop()
		list := outputs(w, nil)
		for name, reason := range map[string]string{
			"sound": "adapter_unavailable", "messages": "adapter_unavailable", "map": "adapter_unavailable", "answer": "no_model",
			"spectrum": "", "coverage": "", "record": "",
		} {
			if o := list.of(t, name); o.Reason != reason {
				t.Errorf("%s: %q", name, o.Reason)
			}
		}
		if made := list.of(t, "sound").MadeBy; len(made) != 1 || made[0].Class != "broadcast_audio" || made[0].Available {
			t.Errorf("sound is made by %+v", made)
		}
	})
	discussing(t, says(testkit.ModelSay{Text: "Hello."}), func(w *testkit.World) {
		if o := outputs(w, nil).of(t, "answer"); !o.Available || !slices.Equal(o.Needs, []string{"observe", "discuss"}) {
			t.Errorf("%+v", o)
		}
	})
}

// BA. The data of an output is where the list says it is.
func TestBA_TheDataIsWhereTheListSays(t *testing.T) {
	reading(t, func(w *testkit.World) {
		id := readPlanes(w, "planes-01")
		for _, name := range []string{"record", "highlights", "spectrum"} {
			o := outputs(w, nil).of(t, name)
			for _, d := range o.Data {
				if d.When != "stored" || !strings.Contains(d.Path, "{observation_id}") {
					continue
				}
				got := testkit.Get[map[string]any](w, strings.ReplaceAll(d.Path, "{observation_id}", id), nil)
				if d.MediaType != "application/json" || d.Field != "" && got[d.Field] == nil {
					t.Errorf("%s: %+v is not in the answer", name, d)
				}
			}
		}
	})
}

const listTool = "aetherrf_list_outputs"

// BA. An agent gets a short list, one output in full, and what is new.
func TestBA_AnAgentGetsTheSame(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		_, broker := w.Broker("broker")
		agent := w.Agent(broker.Mint("mint-run-1", testkit.ForRun("run-1", "observe")).Token)
		all := outputs(w, nil)
		status := testkit.Use[struct {
			Revision int `json:"outputs_revision"`
		}](agent, "aetherrf_get_status", args{})
		short := testkit.Use[outputList](agent, listTool, args{})
		if short.Revision != all.Revision || status.Revision != all.Revision || len(short.Outputs) != len(all.Outputs) || short.Changes != nil {
			t.Fatalf("status %+v, list %+v", status, short)
		}
		if o := short.of(t, "sound"); o.How != "" || o.Data != nil {
			t.Errorf("the short list has all of %+v", o)
		}
		one := testkit.Use[outputList](agent, listTool, args{"name": "messages"})
		if len(one.Outputs) != 1 || one.Outputs[0].How == "" || len(one.Outputs[0].Data) == 0 {
			t.Errorf("one: %+v", one.Outputs)
		}
		if news := testkit.Use[outputList](agent, listTool, args{"after": 0}); len(news.Changes) != len(all.Changes) {
			t.Errorf("news: %+v", news.Changes)
		}
		if e := agent.UseRefused("not_found", listTool, args{"name": "smell"}); !strings.Contains(e.Error.Detail, "waterfall") {
			t.Errorf("%+v", e.Error)
		}
		if n := len(w.Rx.Calls()); n != 0 {
			t.Errorf("%d receiver calls", n)
		}
	})
}

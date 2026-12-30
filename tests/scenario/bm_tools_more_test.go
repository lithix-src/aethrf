package scenario

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// BM. General words leave, records only where the owner allows it, and serial numbers never.
func TestBM_WhatIsSent(t *testing.T) {
	long := strings.Repeat("The signal is there. ", 20)
	private := []string{`{"text":"37.80512, -122.41"}`, `{"text":"` + long + `"}`, `{"latitude":37.8}`, `{"text":{"deep":["48.85661"]}}`}
	never := []string{`{"text":"` + testkit.Serial + `"}`, `{"text":"a1b2c3d4e5f60718"}`, `{"a1b2c3d4e5f60718":1}`}
	s, tools := says(), workshop()
	owning(t, s, tools, func(w *testkit.World) {
		ready(w, nil, map[string]string{"look_book": "itself"})
		try := func(arguments string) int {
			w.Sleep(time.Minute) // A login may ask the station only so often.
			before := len(tools.Uses())
			s.again(uses(lookBook, arguments), testkit.ModelSay{Text: "No."})
			work(w, w.Owner(), discussPath, question("What?", nil))
			return len(tools.Uses()) - before
		}
		for _, a := range append(slices.Clone(private), never...) {
			if try(a) != 0 {
				t.Errorf("it sent %s", a)
			}
		}
		registerShed(w, map[string]any{"shares": "records"})
		for _, a := range private {
			if try(a) != 1 {
				t.Errorf("it did not send %s", a)
			}
		}
		for _, a := range never {
			if try(a) != 0 {
				t.Errorf("it sent %s", a)
			}
		}
	})
}

// BM. The token goes to its address and nowhere else, and the address is one that the owner allowed.
func TestBM_TokenAndAddress(t *testing.T) {
	s, tools := says(uses(lookBook, `{"text":"a"}`), testkit.ModelSay{Text: "No."}), workshop()
	tools.Token = toolToken
	owning(t, s, tools, func(w *testkit.World) {
		registerShed(w, nil)
		if got := lookIn(w); got.Problem == nil || got.Problem.Reason != "key_refused" || got.Problem.Advice == "" {
			t.Errorf("%+v", got)
		}
		if got := registerShed(w, map[string]any{"token": toolToken}); !got.HasToken {
			t.Errorf("%+v", got)
		}
		lookIn(w)
		chooseTools(w, map[string]string{"look_book": "itself"})
		w.Stop()
		w.Start()
		work(w, w.Owner(), discussPath, question("What?", nil))
		if len(tools.Uses()) != 1 {
			t.Error("the token did not survive a restart")
		}
		dump, err := w.Dump()
		all := dump + w.Logged() + testkit.Want[raw](w.Owner(), 200, "GET", toolsPath, "", nil).text
		for _, one := range s.asks() {
			all += told(one)
		}
		if err != nil || strings.Contains(all, toolToken) {
			t.Error("the token is somewhere", err)
		}
		tools.Set(func(s *testkit.ToolServer) { s.Redirect = "http://192.168.1.99/" })
		if got := lookIn(w); got.Problem == nil {
			t.Errorf("it followed: %+v", got)
		}
		tools.Set(func(s *testkit.ToolServer) { s.Redirect, s.Address = "", "203.0.113.9" })
		if got := lookIn(w); got.Problem == nil || got.Problem.Reason != "public_address" {
			t.Errorf("%+v", got)
		}
		if got := registerShed(w, map[string]any{"allow_public": true}); !got.HasToken || got.use("look_book") != "itself" {
			t.Errorf("%+v", got)
		}
		if got := lookIn(w); got.Problem == nil || got.Problem.Reason != "not_encrypted" {
			t.Errorf("%+v", got)
		}
		if got := registerShed(w, map[string]any{"url": "http://tools.lan:9001/mcp"}); got.HasToken || len(got.Tools) != 0 {
			t.Errorf("another address keeps %+v", got)
		}
	})
}

// BM. A server that only speaks the older form, and a program that speaks no MCP at all.
func TestBM_OtherForms(t *testing.T) {
	s, tools := says(uses(lookBook, `{"text":"a"}`), testkit.ModelSay{Text: "Yes [4]."}), workshop()
	tools.Older = true
	owning(t, s, tools, func(w *testkit.World) {
		ready(w, map[string]any{"kind": "mcp_sse"}, map[string]string{"look_book": "itself"})
		if d := work(w, w.Owner(), discussPath, question("What?", nil)); len(d.Turns[0].Calls) != 1 || d.Turns[0].Calls[0].State != "done" {
			t.Errorf("%+v", d)
		}
	})
	s, tools = says(uses("own_shed_state", `{"entity":"light/one two","verbose":true}`), uses("own_shed_set", `{"entity":"one","level":5}`), testkit.ModelSay{Text: "On [4]."}), &testkit.ToolServer{Token: toolToken}
	tools.Answer = func(c testkit.ToolCall) (int, string) {
		return 200, `{"data":{"state":"on"},"noise":"zzz"}`
	}
	owning(t, s, tools, func(w *testkit.World) {
		value := func(name, in, kind string, required bool) map[string]any {
			return map[string]any{"name": name, "in": in, "type": kind, "required": required}
		}
		ready(w, map[string]any{"kind": "http", "url": "http://tools.lan:8123/api", "token": toolToken, "token_header": "X-Api-Key", "operations": []any{
			map[string]any{"name": "state", "description": "Reads a state.", "method": "GET", "path": "/states/{entity}", "answer_at": "/data", "parameters": []any{value("entity", "path", "string", true), value("verbose", "query", "boolean", false)}},
			map[string]any{"name": "set", "description": "Sets a level.", "method": "POST", "path": "/set", "parameters": []any{value("entity", "body", "string", true), value("level", "body", "integer", true)}},
		}}, map[string]string{"state": "itself", "set": "ask"})
		before := len(tools.Calls())
		d := work(w, w.Owner(), discussPath, question("Is it on?", nil))
		c := tools.Calls()[before:]
		if len(c) != 1 || c[0].Method != http.MethodGet || c[0].Path != "/api/states/light%2Fone%20two" || c[0].Query.Get("verbose") != "true" || c[0].Header.Get("Authorization") != "" {
			t.Fatalf("%+v", c)
		}
		if got := s.asks()[1].Last(); !strings.Contains(got, `"state":"on"`) || strings.Contains(got, "zzz") {
			t.Errorf("%q", got)
		}
		testkit.Want[working](w.Owner(), 200, "POST", discussPath+"/"+d.ID+"/calls/2", "", nil)
		if c := tools.Calls()[before+1:]; len(c) != 1 || c[0].Method != http.MethodPost || c[0].Path != "/api/set" || c[0].Body != `{"entity":"one","level":5}` {
			t.Errorf("%+v", c)
		}
	})
}

// BM. One that is slow, broken or gone has a reason, and nobody pretends to know what it did.
func TestBM_WhenItDoesNotWork(t *testing.T) {
	s, tools := says(), workshop()
	tools.Tools[1].Wait = time.Hour
	owning(t, s, tools, func(w *testkit.World) {
		ready(w, nil, map[string]string{"look_book": "itself", "lamp": "ask"})
		tools.Set(func(s *testkit.ToolServer) { s.Tools[0].Fails = true })
		s.again(uses(lookBook, `{"text":"a"}`), testkit.ModelSay{Text: "It did not work."})
		if d := work(w, w.Owner(), discussPath, question("What?", nil)); d.State != "answered" || d.Turns[0].Calls[0].State != "failed" {
			t.Errorf("%+v", d)
		}
		s.again(uses(lamp, `{"on":true}`), testkit.ModelSay{Text: "Press it."})
		d := work(w, w.Owner(), discussPath, question("Lamp", nil))
		before := len(w.Jobs())
		d = testkit.Want[working](w.Owner(), 200, "POST", discussPath+"/"+d.ID+"/calls/1", "", nil)
		if c := d.Turns[0].Calls[0]; c.State != "unknown" || c.Detail == "" || c.Source != 0 || len(tools.Uses()) != 2 {
			t.Errorf("%+v", d)
		}
		w.Owner().Refused(409, "invalid_state", "POST", discussPath+"/"+d.ID+"/calls/1", "", nil)
		w.Sleep(5 * time.Minute)
		if len(w.Jobs()) <= before {
			t.Error("the duty waited")
		}
		tools.Set(func(s *testkit.ToolServer) { s.Down = true })
		s.again(uses(lookBook, `{"text":"a"}`), testkit.ModelSay{Text: "It did not work."})
		if d := work(w, w.Owner(), discussPath, question("What?", nil)); d.State != "answered" || d.Turns[0].Calls[0].State != "failed" {
			t.Errorf("%+v", d)
		}
		if got := lookIn(w); got.Problem == nil || got.Problem.Reason != "refused" || len(got.Tools) != 2 {
			t.Errorf("%+v", got)
		}
		s.again(slices.Repeat([]testkit.ModelSay{uses(lookBook, `{"text":"a"}`)}, 7)...)
		if d := work(w, w.Owner(), discussPath, question("What?", nil)); len(d.Turns[0].Calls) != 5 {
			t.Errorf("%d calls", len(d.Turns[0].Calls))
		}
	})
}

// BM. Records go to one server by themselves only until something from elsewhere is in the discussion.
func TestBM_RecordsDoNotWander(t *testing.T) {
	s, tools := says(uses(lookBook, `{"text":"a"}`), uses("own_attic_look_book", `{"text":"b"}`), testkit.ModelSay{Text: "Press."}), workshop()
	owning(t, s, tools, func(w *testkit.World) {
		ready(w, nil, map[string]string{"look_book": "itself"})
		attic := toolsPath + "/attic"
		testkit.Want[toolServer](w.Owner(), 200, "PUT", attic, "", shed(map[string]any{"shares": "records"}))
		testkit.Want[toolServer](w.Owner(), 200, "POST", attic+"/look", "", nil)
		testkit.Want[toolServer](w.Owner(), 200, "PUT", attic+"/tools", "", map[string]any{"tools": []any{map[string]string{"name": "look_book", "use": "itself"}}})
		c := work(w, w.Owner(), discussPath, question("What?", nil)).Turns[0].Calls
		if len(c) != 2 || c[0].State != "done" || c[1].State != "waiting" || len(tools.Uses()) != 1 {
			t.Errorf("%+v", c)
		}
	})
}

// BM. Others get such tools only from a server that the owner opened to them.
func TestBM_WhoseQuestions(t *testing.T) {
	s, tools := says(testkit.ModelSay{Text: "No."}), workshop()
	owning(t, s, tools, func(w *testkit.World) {
		ready(w, nil, map[string]string{"look_book": "itself"})
		guest := w.As(w.Enroll("guest", "standalone", []string{"observe", "discuss"}, nil).Secret)
		type self struct {
			Discuss struct {
				ToolServers []string `json:"tool_servers"`
			}
		}
		work(w, guest, discussPath, question("What?", nil))
		if offered(s.asks()[0], lookBook) || len(testkit.Want[self](guest, 200, "GET", "/v1/me", "", nil).Discuss.ToolServers) != 0 {
			t.Error("a guest uses the owner's tools")
		}
		registerShed(w, map[string]any{"everyone": true})
		s.again(testkit.ModelSay{Text: "No."})
		work(w, guest, discussPath, question("What?", nil))
		if !offered(s.asks()[0], lookBook) || !slices.Equal(testkit.Want[self](guest, 200, "GET", "/v1/me", "", nil).Discuss.ToolServers, []string{"The shed"}) {
			t.Error("it is open, and a guest cannot use it")
		}
	})
}

// BM. Two clicks at once send one call, and a station that stops in between knows what it does not know.
func TestBM_OneClickIsOneCall(t *testing.T) {
	s, tools := says(uses(lamp, `{"on":true}`), testkit.ModelSay{Text: "Press it."}), workshop()
	tools.Tools[1].Wait = 10 * time.Second
	owning(t, s, tools, func(w *testkit.World) {
		ready(w, nil, map[string]string{"lamp": "ask"})
		press := func(id string) (string, chan int) {
			codes := make(chan int, 2)
			for range 2 {
				go func() {
					code, _ := w.Owner().Call("POST", discussPath+"/"+id+"/calls/1", "", nil)
					codes <- code
				}()
			}
			time.Sleep(time.Second)
			return testkit.Want[working](w.Owner(), 200, "GET", discussPath+"/"+id, "", nil).Turns[0].Calls[0].State, codes
		}
		d := work(w, w.Owner(), discussPath, question("Lamp", nil))
		state, codes := press(d.ID)
		if a, b := <-codes, <-codes; state != "sending" || a+b != 200+409 || len(tools.Uses()) != 1 {
			t.Errorf("%s %d %d %+v", state, a, b, tools.Uses())
		}
		s.again(uses(lamp, `{"on":true}`), testkit.ModelSay{Text: "Press it."})
		d = work(w, w.Owner(), discussPath, question("Lamp", nil))
		_, codes = press(d.ID)
		w.Stop()
		<-codes
		<-codes
		w.Start()
		d = testkit.Want[working](w.Owner(), 200, "GET", discussPath+"/"+d.ID, "", nil)
		if c := d.Turns[0].Calls[0]; c.State != "unknown" || c.Detail == "" || len(tools.Uses()) != 2 {
			t.Errorf("%+v", c)
		}
	})
}

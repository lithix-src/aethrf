package toolservers

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const serial = "0000000000000000a06063c8234e925f" // Made up.

func TestWhatMayLeave(t *testing.T) {
	words, records := Server{Shares: Words}, Server{Shares: Records}
	for _, c := range []struct {
		arguments      string
		words, records bool
	}{
		{`{"query":"weather satellites"}`, true, true},
		{`{"text":"What is on 131.525 MHz"}`, true, true},
		{`{"frequency_mhz":131.725}`, true, true},
		{`{"level":0.12345}`, false, true},
		{`{"at":["37.8051, -122.41"]}`, false, true},
		{`{"position":{"x":1}}`, false, true},
		{`{"list":[{"a":"` + strings.Repeat("z", 121) + `"}]}`, false, true},
		{`{"page":"1b4e28ba-2fa1-11d2-883f-0016d3cca427","since":"1735600000000"}`, true, true},
		{`{"text":"it is 23C8234E925F"}`, false, false},
		{`{"text":"serial c8234e92"}`, false, false},
		{`{"text":"at my-station"}`, false, false},
		{`{"text":"tok-12345678"}`, false, false},
		{`{"` + serial + `":1}`, false, false},
		{`["a"]`, false, false},
		{`{"a":"` + strings.Repeat("b ", 9000) + `"}`, false, false},
	} {
		secret := []string{"", "my-station", serial, "tok-12345678"}
		if why := words.May(json.RawMessage(c.arguments), secret); (why == "") != c.words {
			t.Errorf("words %.80s: %q", c.arguments, why)
		}
		if why := records.May(json.RawMessage(c.arguments), secret); (why == "") != c.records {
			t.Errorf("records %.80s: %q", c.arguments, why)
		}
	}
}

func TestATokenStaysWithItsAddress(t *testing.T) {
	dir := t.TempDir()
	one := Server{Name: "shed", URL: "http://a.lan/mcp"}
	k, err := openKeys(dir)
	if err != nil || k.set(one, "tok-12345678") != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, keysFile))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("%v %v", info, err)
	}
	if k, err = openKeys(dir); err != nil || k.of(one) != "tok-12345678" || len(k.all()) != 1 {
		t.Error("it is not there after a restart", err)
	}
	if one.URL = "http://b.lan/mcp"; k.of(one) != "" {
		t.Error("it goes to another address")
	}
	if k.set(one, "") != nil || len(k.all()) != 0 {
		t.Error("it is not forgotten")
	}
	if err := os.WriteFile(filepath.Join(dir, keysFile), []byte("tok-12345678"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := openKeys(dir); err == nil || strings.Contains(err.Error(), "tok-") {
		t.Errorf("%v", err)
	}
}

func TestOperations(t *testing.T) {
	value := func(name, in, kind string) Parameter {
		return Parameter{Name: name, In: in, Type: kind, Required: in == "path"}
	}
	form := Operation{
		Name: "set", Description: "Sets.", Method: "POST", Path: "/set/{id}?api=2", SendAs: "form", Fixed: json.RawMessage(`{"mode":"x","n":1}`),
		Parameters: []Parameter{value("id", "path", "string"), value("on", "body", "boolean"), value("q", "query", "number")},
	}
	if err := form.check(); err != nil {
		t.Fatal(err)
	}
	r, wrong := form.request(context.Background(), "http://a.lan/api", json.RawMessage(`{"id":"../{on}?x","on":true,"q":1.5}`))
	if wrong != "" {
		t.Fatal(wrong)
	}
	if body, _ := io.ReadAll(r.Body); r.URL.String() != "http://a.lan/api/set/..%2F%7Bon%7D%3Fx?api=2&q=1.5" || string(body) != "mode=x&n=1&on=true" {
		t.Errorf("%s %s", r.URL, body)
	}
	for _, bad := range []string{`{}`, `{"id":".."}`, `{"id":""}`, `{"id":1}`, `{"id":"a","on":"yes"}`, `{"id":"a","q":"1"}`, `{"id":"a","more":1}`} {
		if _, wrong := form.request(context.Background(), "http://a.lan", json.RawMessage(bad)); wrong == "" {
			t.Errorf("%s was taken", bad)
		}
	}
	for name, change := range map[string]func(*Operation){
		"another host":     func(o *Operation) { o.Path = "//b.lan/{id}" },
		"up":               func(o *Operation) { o.Path = "/a/../{id}" },
		"no such name":     func(o *Operation) { o.Path = "/set" },
		"unknown braces":   func(o *Operation) { o.Path = "/set/{id}/{more}" },
		"values behind ?":  func(o *Operation) { o.Path = "/set/{id}?a={id}" },
		"a body to fetch":  func(o *Operation) { o.Method = "GET" },
		"a method":         func(o *Operation) { o.Method = "TRACE" },
		"fixed as a list":  func(o *Operation) { o.Fixed = json.RawMessage(`[1]`) },
		"optional in path": func(o *Operation) { o.Parameters = []Parameter{{Name: "id", In: "path", Type: "string"}} },
	} {
		one := form
		if change(&one); one.check() == nil {
			t.Errorf("%s was taken", name)
		}
	}
}

func TestAPartOfAnAnswer(t *testing.T) {
	body := []byte(`{"data":{"a/b":[{"x":"one"},{"x":{"y": 2}}]}}`)
	for pointer, want := range map[string]string{"/data/a~1b/0/x": "one", "/data/a~1b/1/x": `{"y":2}`, "/data/no": "", "/data/a~1b/7": "", "/data/a~1b/0/x/z": ""} {
		if got, ok := at(body, pointer); got != want || ok != (want != "") {
			t.Errorf("%s: %q %t", pointer, got, ok)
		}
	}
}

func TestWhatIsNewIsOff(t *testing.T) {
	tool := func(name, description, use string) Tool {
		return Tool{Name: name, Description: description, Parameters: json.RawMessage(`{}`), Use: use}
	}
	s := Server{Tools: []Tool{tool("a", "A.", Itself), tool("b", "B.", Ask), tool("c", "C.", Off)}}
	got := s.Adopt([]Tool{tool("a", "A.", ""), tool("b", "Other.", ""), tool("c", "Other.", ""), tool("d", "D.", "")}).Tools
	if len(got) != 4 || got[0].Use != Itself || got[1].Use != Off || !got[1].Changed || got[2].Changed || got[3].Use != Off || got[3].Changed {
		t.Errorf("%+v", got)
	}
}

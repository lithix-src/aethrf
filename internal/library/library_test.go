package library

import (
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/finder"
)

func builtIn(id string) bool { _, ok := finder.Recipe(id); return ok }

func TestTheBuiltInMethodsHoldTogether(t *testing.T) {
	if err := Library(BuiltIn).Check(builtIn); err != nil {
		t.Error(err)
	}
	for _, m := range BuiltIn {
		if m.Tried.WithRadio == "" {
			t.Errorf("%s does not say whether it was tried", m.ID)
		}
	}
}

// Whoever has a decoder's frequency is led to the method that reads it.
func TestEveryDecoderHasAMethod(t *testing.T) {
	for _, e := range finder.Entries {
		if p, ok := e.Decoder(); ok {
			found := With(nil).Find(e.ID)
			at := With(nil).Find(strings.TrimSpace(e.Title))
			hit := false
			for _, m := range BuiltIn {
				for _, r := range m.Recipes {
					hit = hit || r == p.ID
				}
			}
			if !hit || len(at) == 0 && len(found) == 0 {
				t.Errorf("no method reads %s", e.ID)
			}
		}
	}
}

func TestMistakesAreNamed(t *testing.T) {
	good := func() Method { m, _ := With(nil).Of("read-aircraft"); m.Steps = append([]Step{}, m.Steps...); return m }
	for want, spoil := range map[string]func(*Method){
		"not a lowercase slug": func(m *Method) { m.ID = "Read Aircraft" },
		"use_when is missing":  func(m *Method) { m.UseWhen = "" },
		"no tool":              func(m *Method) { m.Steps[0].Tool = "aetherrf_transmit" },
		"neither in profiles":  func(m *Method) { m.Recipes = append(m.Recipes, "gone") },
		"in recipes too":       func(m *Method) { m.Recipes = nil },
		"arguments":            func(m *Method) { m.Steps[0].Arguments = map[string]any{"limit": 500} },
		`needs "profile_id"`:   func(m *Method) { m.Steps[1].Arguments = nil },
		`no argument "power"`:  func(m *Method) { m.Steps[0].FillIn = map[string]string{"power": "Much"} },
		"leave out idempotency_key": func(m *Method) {
			m.Steps[1].Arguments = map[string]any{"profile_id": "find-aircraft-messages", key: "always-the-same"}
		},
		"no entry":    func(m *Method) { m.Signals = []string{"ufo"} },
		"no method":   func(m *Method) { m.SeeAlso = []string{"magic"} },
		"too long":    func(m *Method) { m.UseWhen = strings.Repeat("word ", 2000) },
		"tried needs": func(m *Method) { m.Tried.WithRadio = "maybe" },
	} {
		m := good()
		spoil(&m)
		if err := (Library{m}).Check(builtIn); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
	if err := (Library{good(), good()}).Check(builtIn); err == nil {
		t.Error("the same id twice was accepted")
	}
}

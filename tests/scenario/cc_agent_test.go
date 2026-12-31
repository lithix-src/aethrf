package scenario

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

const askPhone = "ask_phone"

// withPhone is a station with a scripted model and a phone that offers something.
func withPhone(t *testing.T, s *script, trusted bool, offered []string, f func(w *testkit.World, phone testkit.Caller, id string)) {
	t.Helper()
	discussing(t, s, func(w *testkit.World) {
		made := w.Enroll("whisper", "standalone", []string{"report"}, nil)
		phone := w.As(made.Secret)
		tells(phone, offering(offered...))
		trust(w.Owner(), made.ID, trusted)
		f(w, phone, made.ID)
	})
}

func has(a testkit.ModelAsk, tool string) bool { return slices.Contains(a.Tools, tool) }

// CC. The local agent gets a new look from a trusted phone that listens, while the owner waits for the answer.
func TestCC_TheAgentLooksAgain(t *testing.T) {
	s := says(uses(askPhone, `{"phone":"Whisper","kind":"look"}`), testkit.ModelSay{Text: "It sees 12 networks [2]."})
	withPhone(t, s, true, []string{"look", "itself"}, func(w *testkit.World, phone testkit.Caller, _ string) {
		go func() {
			_, _ = phone.Call("GET", requestsPath+"?wait_seconds=300", "", nil)
			for _, r := range pending(phone) {
				if r.Tap || r.For != "agent" {
					w.T.Errorf("%+v", r)
				}
				time.Sleep(3 * time.Second)
				answers(phone, r.ID, map[string]any{"state": "done", "looked_at": w.Now().UTC().Format(time.RFC3339)})
			}
		}()
		w.Sleep(time.Second)
		if d := ask(w, w.Owner(), discussPath, question("Which networks are around my phone now?", nil)); d.State != "answered" {
			t.Fatalf("%+v", d)
		}
		all := s.asks()
		if !has(all[0], askPhone) || !strings.Contains(all[1].Last(), "whisper looked at") || !strings.Contains(all[1].Last(), "sources") {
			t.Errorf("%v\n%s", all[0].Tools, all[1].Last())
		}
	})
}

// CC. It does not wait for a phone that is silent, or for a tap, and never hears that nothing was found.
func TestCC_TheAgentDoesNotWait(t *testing.T) {
	for _, trusted := range []bool{true, false} {
		s := says(uses(askPhone, `{"phone":"whisper","kind":"look"}`), testkit.ModelSay{Text: "I asked it."})
		withPhone(t, s, trusted, []string{"look", "itself"}, func(w *testkit.World, phone testkit.Caller, _ string) {
			if !trusted { // It listens, and its person has to tap.
				go func() { _, _ = phone.Call("GET", requestsPath+"?wait_seconds=60", "", nil) }()
				w.Sleep(time.Second)
			}
			before := w.Now()
			ask(w, w.Owner(), discussPath, question("What is around my phone?", nil))
			said := s.asks()[1].Last()
			if !strings.Contains(said, "did not answer yet") || !strings.Contains(said, "never that nothing was found") || !strings.Contains(said, "never reported") {
				t.Error(said)
			}
			if strings.Contains(said, "tap on it") == trusted || w.Now().Sub(before) > 10*time.Second {
				t.Errorf("after %s: %s", w.Now().Sub(before), said)
			}
			if got := pending(phone); len(got) != 1 || got[0].Tap == trusted {
				t.Errorf("%+v", got)
			}
		})
	}
}

// CC. The model can ask a phone for an owner only, for nothing that it does not offer, and never where it is.
func TestCC_TheAgentAsksForItsOwnerOnly(t *testing.T) {
	s := says(testkit.ModelSay{Text: "Hm."})
	withPhone(t, s, true, []string{"look", "itself", "find", "itself"}, func(w *testkit.World, phone testkit.Caller, id string) {
		other := w.As(w.Enroll("friend", "standalone", []string{"observe", "discuss", "audit", "manage", "report"}, nil).Secret)
		s.again(uses(askPhone, `{"phone":"whisper","kind":"look"}`), testkit.ModelSay{Text: "I cannot."})
		ask(w, other, discussPath, question("What is around the phone?", nil))
		if has(s.asks()[0], askPhone) || len(pending(phone)) != 0 {
			t.Error("somebody else's question reached the phone")
		}
		for _, arguments := range []string{`{"phone":"whisper","kind":"find"}`, `{"phone":"whisper","kind":"ask","frequency_mhz":98.5}`, `{"phone":"garden","kind":"look"}`, `{"phone":"whisper","kind":"show","screen":"record","observation_id":"obs_unknown"}`} {
			s.again(uses(askPhone, arguments), testkit.ModelSay{Text: "It cannot."})
			ask(w, w.Owner(), discussPath, question("Try it.", nil))
			if said := s.asks()[1].Last(); len(pending(phone)) != 0 || !strings.Contains(strings.ToLower(said), "not") {
				t.Errorf("%s: %s", arguments, said)
			}
		}
		testkit.Want[deviceLogin](w.Owner(), 200, "PUT", devicesPath+"/"+id+"/asked", "", map[string]any{"paused": true, "off": []string{}})
		s.again(uses(askPhone, `{"phone":"whisper","kind":"look"}`), testkit.ModelSay{Text: "It is paused."})
		ask(w, w.Owner(), discussPath, question("Look again.", nil))
		if said := s.asks()[1].Last(); !strings.Contains(said, "is paused") {
			t.Error(said)
		}
	})
}

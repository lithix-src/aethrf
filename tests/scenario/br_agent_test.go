package scenario

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const surroundingsTool = "aetherrf_read_surroundings"

// BR. “Where are we?” is answered from what the station knows, also by a model that looks nothing up.
func TestBR_TheLocalAgentGuides(t *testing.T) {
	s := says(testkit.ModelSay{Text: "We are near London [1]."})
	discussing(t, s, func(w *testkit.World) {
		share(w.Owner(), observatory(25))
		d := ask(w, w.Owner(), discussPath, question("Where are we?", nil))
		if len(d.Sources) == 0 || d.Sources[0].Tool != surroundingsTool || !d.last().has("source", "[1]") {
			t.Fatalf("%+v", d)
		}
		first := s.asks()[0]
		if got := told(first); !strings.Contains(got, "London") || strings.Contains(got, "51.47") || !offered(first, surroundingsTool) {
			t.Errorf("the model got %s", got)
		}
		d = ask(w, w.Owner(), discussPath, question("Which way is it to Edinburgh?", nil))
		if got := told(s.asks()[1]); d.Sources[0].Arguments["name"] != "Edinburgh" || !strings.Contains(got, "north") {
			t.Errorf("%+v", d.Sources)
		}
		// Everybody who reads a record would read it.
		w.Owner().Refused(409, "invalid_state", "POST", "/v1/observations/"+w.Records()[0].ID+"/interpretations", "", map[string]any{"discussion_id": d.ID, "turn": 1})
	})
}

// BR. Without a place, or without the right to know it, the model is told why.
func TestBR_TheModelIsToldWhy(t *testing.T) {
	s := says(testkit.ModelSay{Text: "I do not know."})
	discussing(t, s, func(w *testkit.World) {
		ask(w, w.Owner(), discussPath, question("Where are we?", nil))
		if got := told(s.asks()[0]); !strings.Contains(got, "Use my location") {
			t.Errorf("%s", got)
		}
		share(w.Owner(), observatory(25))
		guest := w.As(w.Enroll("guest", "standalone", []string{"observe", "discuss"}, nil).Secret)
		ask(w, guest, discussPath, question("Where are we?", nil))
		if last := s.asks()[len(s.asks())-1]; !strings.Contains(told(last), "“locate”") || strings.Contains(told(last), "London") || offered(last, surroundingsTool) {
			t.Errorf("%s", told(last))
		}
	})
}

// BR. A model that may be on the internet never gets it.
func TestBR_NotForAModelOutside(t *testing.T) {
	s := says(testkit.ModelSay{Text: "I do not know."})
	withModel(t, &testkit.Model{Script: s.next}, func(c *config.Connection) { c.AllowPublic = true }, func(w *testkit.World) {
		w.Sleep(150 * time.Second)
		share(w.Owner(), observatory(25))
		ask(w, w.Owner(), discussPath, question("Where are we?", nil))
		if first := s.asks()[0]; strings.Contains(told(first), "London") || offered(first, surroundingsTool) || !strings.Contains(told(first), "private network") {
			t.Errorf("%s", told(first))
		}
	})
}

// BR. Once it was read, nothing leaves the station from that discussion.
func TestBR_NothingLeavesAfterwards(t *testing.T) {
	s := says(uses(surroundingsTool, `{}`), seeks("lighthouses near London"), testkit.ModelSay{Text: "London is near [1]."},
		seeks("ACARS"), testkit.ModelSay{Text: "It is a datalink."})
	web := theWeb()
	researching(t, s, web, "", []string{"wikipedia"}, func(w *testkit.World) {
		share(w.Owner(), observatory(25))
		d := ask(w, w.Owner(), discussPath, question("Tell me about lighthouses", nil))
		if n := len(web.Calls()); n != 0 || d.State != "answered" {
			t.Fatalf("%d searches left the station: %+v", n, web.Calls())
		}
		if asks := s.asks(); !offered(asks[0], "search_outside") || offered(asks[1], "search_outside") {
			t.Error("the search is still offered")
		}
		// Another discussion may search.
		ask(w, w.Owner(), discussPath, question("What is ACARS?", nil))
		if n := len(web.Calls()); n != 1 {
			t.Errorf("%d searches", n)
		}
	})
}

// BR. What came from the internet cannot lead to our place being read.
func TestBR_NotAfterTheInternet(t *testing.T) {
	s := says(seeks("ACARS"), uses(surroundingsTool, `{}`), testkit.ModelSay{Text: "It is a datalink."})
	researching(t, s, theWeb(), "", []string{"wikipedia"}, func(w *testkit.World) {
		share(w.Owner(), observatory(25))
		id := testkit.Want[discussion](w.Owner(), http.StatusAccepted, "POST", discussPath, "", question("What is ACARS?", nil)).ID
		ended(w, w.Owner(), id)
		if last := s.asks()[2]; offered(last, surroundingsTool) || strings.Contains(told(last), "London") {
			t.Errorf("%s", told(last))
		}
	})
}

// BR. Where we are goes to no tool of the owner's, and no such tool can lead to it being read.
func TestBR_NotForToolsOfTheOwner(t *testing.T) {
	s, tools := says(uses(surroundingsTool, `{}`), uses(lookBook, `{"text":"lighthouses near London"}`), testkit.ModelSay{Text: "London is near [1]."}), workshop()
	owning(t, s, tools, func(w *testkit.World) {
		ready(w, map[string]any{"shares": "records"}, map[string]string{"look_book": "itself"})
		share(w.Owner(), observatory(25))
		work(w, w.Owner(), discussPath, question("Tell me about lighthouses", nil))
		if n := len(tools.Uses()); n != 0 {
			t.Errorf("%d calls left the station: %+v", n, tools.Uses())
		}
		if asks := s.asks(); !offered(asks[0], lookBook) || offered(asks[1], lookBook) {
			t.Error("the tool is still offered")
		}
		w.Sleep(time.Minute)
		s.again(uses(lookBook, `{"text":"lighthouses"}`), uses(surroundingsTool, `{}`), testkit.ModelSay{Text: "No."})
		work(w, w.Owner(), discussPath, question("What is a lighthouse?", nil))
		if last := s.asks()[len(s.asks())-1]; len(tools.Uses()) != 1 || offered(last, surroundingsTool) || strings.Contains(told(last), "London") {
			t.Errorf("%d calls, and %s", len(tools.Uses()), told(last))
		}
	})
}

package discuss

import (
	"slices"
	"testing"

	"github.com/lithix-src/aetherrf/internal/journal"
)

func TestWhatAPersonAsksToRemember(t *testing.T) {
	for q, want := range map[string]string{
		"remember that the antenna is on the roof":    "the antenna is on the roof",
		"Remember my antenna faces north":             "my antenna faces north",
		"Remember: answer in short sentences.":        "answer in short sentences",
		"Don’t forget that I work at night":           "I work at night",
		"Could you please keep in mind that I sail?":  "I sail",
		"I sail on Sundays. Remember that, please!":   "I sail on Sundays",
		"note: the 915 MHz sensor is in the greenery": "the 915 MHz sensor is in the greenery",
		"remember that": "",
	} {
		if got, ok := asksToRemember(q); !ok || got != want {
			t.Errorf("%s: %q, %t", q, got, ok)
		}
	}
	for _, q := range []string{
		"Do you remember that ship?", "What did I tell you to remember?", "Remember the ship we heard?", "Remember that ship from yesterday?",
		"I can't remember that", "Which stations should I remember?", "Do you remember that?", "Noteworthy signals, please", "Is that a note?", "remember when it rained",
	} {
		if got, ok := asksToRemember(q); ok {
			t.Errorf("%s: %q", q, got)
		}
	}
}

func TestOnlyWhatFitsIsForgotten(t *testing.T) {
	notes := []journal.Note{{ID: "roof", Text: "the antenna is on the roof"}, {ID: "cable", Text: "The antenna cable is 5 m long"}, {ID: "jazz", Text: "I like jazz stations"}}
	for about, want := range map[string][]string{
		"that the antenna is on the roof.": {"roof"}, "the note about the cable": {"cable"}, "about jazz, please": {"jazz"}, "my station": {"jazz"},
		"the antenna": {"roof", "cable"}, "the bicycle": nil, "the red antenna": nil, "it": nil, "that": nil, "everything": nil, "all of it": nil,
	} {
		fit, all := fitting(notes, about)
		var ids []string
		for _, n := range fit {
			ids = append(ids, n.ID)
		}
		if !slices.Equal(ids, want) || all != (about == "everything" || about == "all of it") {
			t.Errorf("%s: %v, %t", about, ids, all)
		}
	}
}

func TestANoteIsRecognizedInAText(t *testing.T) {
	w := &writer{notes: []journal.Note{{Text: "The doorbell of neighbor Smith rings at night"}}}
	for text, want := range map[string]bool{
		`{"query":"Doorbell of neighbor"}`: true, "neighbor smith rings": true, "wireless doorbell": false, "": false, "smith neighbor doorbell": false,
	} {
		if w.repeats(text) != want {
			t.Errorf("%s: %t", text, !want)
		}
	}
}

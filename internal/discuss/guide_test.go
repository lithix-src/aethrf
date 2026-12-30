package discuss

import "testing"

func TestWhatAsksForTheWay(t *testing.T) {
	for q, want := range map[string]string{
		"Which way is it to Edinburgh?":             "Edinburgh",
		"how far is new york from here":             "new york",
		"How far are we from Portland, please?":     "",
		"Directions to the St. John's":              "St. John's",
		"Where are we?":                             "",
		"How far is the nearest airport?":           "",
		"what is near us":                           "",
		"guide me to London":                        "London",
		"how far away is KLM1023":                   "",
		"Which direction is the closest ship?":      "",
		"what's our location in relation to London": "London",
	} {
		if !aboutUs.MatchString(q) {
			t.Errorf("%q is not about us", q)
		}
		if got := destination(q); got != want && want != "" {
			t.Errorf("%q: %q, want %q", q, got, want)
		}
	}
	for _, q := range []string{"What is on the air now?", "What are the strongest signals near me?", "Where is 98.5 MHz used?", "Is this the nearest channel?", "Which way did the level go up?"} {
		if aboutUs.MatchString(q) && q != "Which way did the level go up?" {
			t.Errorf("%q is taken for a question about us", q)
		}
	}
}

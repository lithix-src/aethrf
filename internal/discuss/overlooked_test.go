package discuss

import "testing"

func TestAVisualThatTheModelForgot(t *testing.T) {
	seen := &OnPage{Screen: "station", FrequencyHz: 94_900_000}
	for q, want := range map[string]string{
		"show me the planes":                    `{"kind":"aircraft","visual":"map"}`,
		"Could you show us the ships near here": `{"kind":"ships","visual":"map"}`,
		"let me see planes and ships":           `{"visual":"map"}`,
		"open the map":                          `{"visual":"map"}`,
		"show me 98.5":                          `{"frequency_hz":98500000}`,
		"I would like to see this signal":       `{"frequency_hz":94900000}`,
		// Words are the answer to these.
		"show me how a signal becomes a record": "", "show me a list of the planes": "", "which planes are near?": "", "don't show me the planes": "",
		"show me the history page": "", "what is on 98.5?": "", "show me something nice": "",
	} {
		if got := string(overlooked(q, seen)); got != want {
			t.Errorf("%s: %s, want %s", q, got, want)
		}
	}
}

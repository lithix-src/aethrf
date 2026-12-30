package speech_test

import (
	"testing"

	"github.com/lithix-src/aetherrf/internal/speech"
)

func TestTheNameBeforeARequest(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		{"Maxwell", "Maxwell, play 90.3", "play 90.3"},
		{"Maxwell", "hey maxwell: stop", "stop"},
		{"Maxwell", "Max well, stop", "Max well, stop"}, // “Max, well done” is no call.
		{"Maxwell", "Maxwell", "Maxwell"},
		{"Maxwell", "Who is Maxwell?", "Who is Maxwell?"},
		{"Marconi", "Mark coney what is on the air", "what is on the air"},
		{"Marconi", "Markconi, stop.", "stop."},
		{"Marconi", "Mark, on Sunday we go fishing.", "Mark, on Sunday we go fishing."},
		{"Marconi", "Macaroni is ready.", "Macaroni is ready."},
		{"Katherine", "Okay, Catherine, stop", "stop"},
		{"Udder", "Other people are here.", "Other people are here."},
		{"Hertz", "It hurts.", "It hurts."},
		{"Mary Jane", "Hello Mary Jane, stop", "stop"},
		{"Mary Jane", "Mary went home.", "Mary went home."},
		{"Mark", "Mark, stop", "stop"},
		{"Ada", "Ida went home.", "Ida went home."},
		{"Maxwell", "", ""},
		{"Maxwell", "90.3 Maxwell", "90.3 Maxwell"},
	} {
		if got := speech.Request(c.name, c.in); got != c.want {
			t.Errorf("%s, %q: %q instead of %q", c.name, c.in, got, c.want)
		}
	}
}

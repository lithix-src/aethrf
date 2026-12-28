package discuss

import "testing"

// The page reads a copy while the answer goes on.
func TestACopyDoesNotChangeWithTheAnswer(t *testing.T) {
	d := document{Turns: []Turn{{Tokens: &Tokens{In: 1}}, {}}}
	copied := d.copied()
	d.Turns[0].Tokens.In = 2
	if got := copied.Turns[0].Tokens.In; got != 1 {
		t.Errorf("the copy counts %d tokens after the answer went on, want 1", got)
	}
	if copied.Turns[1].Tokens != nil {
		t.Error("the copy counts tokens that nobody counted")
	}
}

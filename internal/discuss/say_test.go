package discuss

import (
	"slices"
	"strings"
	"testing"
)

func TestWhatIsHeard(t *testing.T) {
	text := func(s string) Turn { return Turn{State: Answered, Parts: parts(s, 3, nil)} }
	for in, want := range map[string][]string{
		"Yes [1].":                             {"Yes."},
		"**Two** things:\n- FM [1][2]\n- *TV*": {"Two things.", "FM.", "TV."},
		"It is approx. 3 of them. Done":        {"It is approx. 3 of them.", "Done."},
		"# Result\n\nSee [the page](https://a.example/b) or https://a.example. Really?": {"Result.", "See the page or.", "Really?"},
		"```json\n{}\n```":                {"The answer is on the page."},
		"One. Two! Three? Four.":          {"One.", "Two!", "Three?"},
		"| a | b |\n|---|---|\n| 1 | 2 |": {"The answer is on the page."},
	} {
		if got := aloud(text(in)); !slices.Equal(got, want) {
			t.Errorf("%q\n got %q\nwant %q", in, got, want)
		}
	}
	if got := aloud(text(strings.Repeat("very long, ", 100))); len(got) != 1 || len(got[0]) > longSentence+1 {
		t.Errorf("%q", got)
	}
	if got := aloud(Turn{State: Stopped, Parts: []Part{{Text: "Half an", Kind: "text"}}}); got != nil {
		t.Errorf("a stopped answer is heard: %q", got)
	}
	offered := text("Nothing is there.")
	offered.Proposals = []Proposal{{Title: "FM"}}
	if got := aloud(offered); len(got) != 2 || !strings.Contains(got[1], "scan") {
		t.Errorf("%q", got)
	}
}

package limits

import (
	"strings"
	"testing"
)

func TestEverySizeIsAllowed(t *testing.T) {
	for _, d := range Sizes {
		if err := (Settings{Size: d.Size}).Check(); err != nil {
			t.Errorf("%s: %v", d.Size, err)
		}
		for _, l := range All {
			if v := l.In(d.Size); v < l.Min || v > l.Max {
				t.Errorf("%s of %s is %d", l.Name, d.Size, v)
			}
		}
	}
}

func TestSettings(t *testing.T) {
	var usual Settings
	if !usual.Equal(Settings{Size: Normal, Own: map[Name]int64{}}) || usual.Of(Scans) != 3 {
		t.Errorf("%+v", usual)
	}
	one := usual.With(Scans, 5)
	two := one.With(Scans, 7)
	if one.Of(Scans) != 5 || two.Of(Scans) != 7 || one.Equal(two) {
		t.Errorf("%+v, %+v", one, two)
	}
	r := one.Reach(Scans, "At most %d.")
	if r.Value != 5 || r.Detail != "At most 5. "+Where {
		t.Errorf("%+v", r)
	}
}

func TestWhatDoesNotFitTogether(t *testing.T) {
	for word, s := range map[string]Settings{
		"a third":            {Own: map[Name]int64{ReplyTokens: 6000}},
		"one reply":          {Size: Small, Own: map[Name]int64{AnswerSeconds: 300}},
		"must be at least":   {Own: map[Name]int64{WaitingEach: 64, Waiting: 32}},
		"no limit called":    {Own: map[Name]int64{"amp": 1}},
		"must be 1 to 10":    {Own: map[Name]int64{Scans: 0}},
		"small, normal or l": {Size: "huge"},
	} {
		if err := s.Check(); err == nil || !strings.Contains(err.Error(), word) {
			t.Errorf("%s: %v", word, err)
		}
	}
}

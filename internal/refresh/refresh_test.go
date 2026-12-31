package refresh

import (
	"slices"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/finder"
)

func TestEveryRecipeExists(t *testing.T) {
	for _, a := range Kinds {
		for _, r := range slices.Concat(a.Recipes, a.Longer) {
			if _, ok := finder.Recipe(r); !ok {
				t.Errorf("%s names %s, which does not exist", a.Kind, r)
			}
		}
	}
}

func TestBusier(t *testing.T) {
	same := func(n, times int) []int { return slices.Repeat([]int{n}, times) }
	for name, c := range map[string]struct {
		now    int
		before []int
		want   bool
	}{
		"too few to know":       {50, same(1, 4), false},
		"as usual":              {5, same(5, 20), false},
		"twice, but only a few": {2, same(1, 20), false},
		"more, but not twice":   {15, same(10, 20), false},
		"suddenly":              {9, same(2, 5), true},
		"from nothing":          {3, same(0, 5), true},
		"like every morning":    {30, append(same(4, 40), same(31, 8)...), false},
		"more than any morning": {60, append(same(4, 40), same(31, 8)...), true},
	} {
		if got := Busier(c.now, c.before); got != c.want {
			t.Errorf("%s: %t", name, got)
		}
	}
}

func TestWhenARoundIsDue(t *testing.T) {
	const every = 30 * time.Minute
	all := func(string) bool { return true }
	noTV := func(r string) bool { return len(r) < 15 || r[:15] != "find-television" }
	looks := Looks{}
	if Due(looks, all, every) != 1 || Due(looks, func(string) bool { return false }, every) != 0 {
		t.Error("nothing was looked at")
	}
	now := int64(100 * time.Minute / time.Millisecond)
	ago := func(m int) int64 { return now - int64(m)*60_000 }
	for _, a := range Kinds {
		for _, r := range a.Recipes {
			looks[r] = ago(29)
		}
	}
	delete(looks, "find-television-low")
	if Due(looks, all, every) != 1 || Due(looks, noTV, every) != ago(-1) {
		t.Error("a part of a kind was not looked at, or cannot be")
	}
	looks["find-television-low"] = ago(40)
	looks["find-ship-messages"], looks["find-fm-radio"] = ago(3), ago(16)
	if Due(looks, all, every) != ago(10) {
		t.Error("the oldest decides")
	}
	if got := Old(looks, all, every, now); slices.Contains(got, Ships) || !slices.Contains(got, FMRadio) || len(got) != 6 {
		t.Errorf("old: %v", got)
	}
}

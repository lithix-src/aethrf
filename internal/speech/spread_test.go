package speech

import "testing"

func TestTheFirstVoicesDiffer(t *testing.T) {
	got := ""
	for _, v := range spread([]Voice{{ID: "a", Group: "1"}, {ID: "b", Group: "1"}, {ID: "c", Group: "1"}, {ID: "d", Group: "2"}, {ID: "e"}}) {
		got += v.ID
	}
	if got != "adebc" || len(spread(nil)) != 0 {
		t.Error(got)
	}
}

package main

import "testing"

func TestVoices(t *testing.T) {
	ids, numbers := map[string]bool{}, map[int]bool{}
	for _, v := range voices {
		if v.ID == "" || v.Title == "" || v.Group == "" || ids[v.ID] || v.ID != quick && (numbers[v.number] || v.number > 27) {
			t.Errorf("%+v", v)
		}
		ids[v.ID] = true
		if v.ID != quick {
			numbers[v.number] = true
		}
	}
	if len(numbers) != 28 { // From 28 on, they speak other languages.
		t.Errorf("%d voices", len(numbers))
	}
	if got := chosen("bm_george"); got.number != 26 {
		t.Errorf("%+v", got)
	}
	if got := chosen("af"); got.ID != "af_heart" { // Of an earlier version.
		t.Errorf("%+v", got)
	}
}

func TestPercent(t *testing.T) {
	for in, want := range map[int]float64{0: 1, 100: 1, 130: 1.3, 10: 0.5, 900: 2} {
		if got := percent(in); got != want {
			t.Errorf("%d: %v", in, got)
		}
	}
}

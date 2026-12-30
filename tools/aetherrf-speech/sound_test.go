package main

import "testing"

func TestTheVoiceAlone(t *testing.T) {
	sound := func(steps ...[2]float32) (out []float32) { // Seconds, and how loud.
		for _, one := range steps {
			for i := range int(one[0] * 16000) {
				x := one[1]
				if i%2 == 1 {
					x = -x
				}
				out = append(out, x)
			}
		}
		return out
	}
	for name, c := range map[string]struct {
		in         []float32
		from, most float32 // Seconds. 0 is nothing.
	}{
		"hiss, a voice and hiss": {sound([2]float32{1, 0.05}, [2]float32{2, 0.5}, [2]float32{1, 0.05}), 2, 2.4},
		"silence before it":      {sound([2]float32{1, 0}, [2]float32{2, 0.5}), 2, 2.4},
		"a voice only":           {sound([2]float32{2, 0.5}), 0, 0},
		"hiss only":              {sound([2]float32{2, 0.05}), 0, 0},
		"silence":                {sound([2]float32{2, 0}), 0, 0},
		"nothing":                {nil, 0, 0},
	} {
		if got := float32(len(loudPart(c.in))) / 16000; got < c.from || got > c.most {
			t.Errorf("%s: %v seconds", name, got)
		}
	}
}

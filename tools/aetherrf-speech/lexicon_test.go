package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOnlyKnownWords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "words.txt")
	list := "# made up\nweather || a\nradio || b\nis || c\nk || d\nocean || e\ntrader || f\nit's || g\nharbor || h\nsan jose || i\n"
	if err := os.WriteFile(path, []byte(list), 0o600); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "words.txt")
	if err := os.WriteFile(other, []byte("weather w ˈ ɛ\nradio ɹ\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if l, err := readLexicon(other); err != nil || l.known("Weather-radio") != "Weather radio" {
		t.Error(err)
	}
	l, err := readLexicon(path)
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"Weather radio is K, it's.": "Weather radio is K, it's.",
		"Oceantrader":               "ocean trader",
		"Harbor's weather-radio":    "harbors weather radio",
		"Xyq is":                    "X Y Q is",
		"weatheris":                 "W E A T H E R I S", // Two letters may be anything.
		"":                          "",
	} {
		if got := l.known(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestSoundThereAndBack(t *testing.T) {
	wav := encode([]float32{0, 0.5, -0.5, 2, -2}, 16000)
	if len(wav) != 54 || string(wav[:4]) != "RIFF" || string(wav[36:40]) != "data" {
		t.Fatalf("%q", wav)
	}
	got := samples(wav[44:])
	if len(got) != 5 || got[1] < 0.49 || got[2] > -0.49 || got[3] < 0.99 || got[4] > -0.99 {
		t.Errorf("%v", got)
	}
	if quiet := level([]float32{0.001}); quiet[0] != 0.001 {
		t.Error("silence became loud")
	}
	if low := level([]float32{0.05, -0.1}); low[1] > -0.49 {
		t.Errorf("%v", low)
	}
}

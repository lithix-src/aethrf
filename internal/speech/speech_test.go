package speech_test

import (
	"testing"

	"github.com/lithix-src/aetherrf/internal/speech"
)

func TestWords(t *testing.T) {
	for in, want := range map[string]string{
		"90.3 MHz, coming up.":                         "ninety point three megahertz, coming up.",
		"It is 32.5 dB above the noise.":               "It is thirty two point five decibels above the noise.",
		"At -12 dB, 1 dB less.":                        "At minus twelve decibels, one decibel less.",
		"162.55 MHz is NOAA weather radio.":            "one hundred sixty two point five five megahertz is NOAA weather radio.",
		"Seen at 14:05 and 9:30 PM, and 8:00.":         "Seen at fourteen oh five and nine thirty P M, and eight o'clock.",
		"Between 88-108 MHz (FM radio).":               "Between eighty eight to one hundred eight megahertz FM radio.",
		"Flight UAL123 at 36,000 ft and 450 kn.":       "Flight U A L one two three at thirty six thousand feet and four hundred fifty knots.",
		"ADS-B and AIS: 3 aircraft, 0 ships.":          "A D S B and A I S: three aircraft, zero ships.",
		"KQED is television channel 30.":               "K Q E D is television channel thirty.",
		"50% of 1,234,567 — 21 °C":                     "fifty percent of one million two hundred thirty four thousand five hundred sixty seven twenty one degrees Celsius",
		"On 2026-12-30 it was quiet, in “FM” & others": "On December thirty it was quiet, in FM and others",
		"The code 0451 and 98.5.":                      "The code zero four five one and ninety eight point five.",
		"Don't stop.":                                  "Don't stop.",
	} {
		if got := speech.Words(in); got != want {
			t.Errorf("%q\n got %q\nwant %q", in, got, want)
		}
	}
}

func TestFigures(t *testing.T) {
	for in, want := range map[string]string{
		"Play ninety point three.":                                  "Play 90.3.",
		"Listen to weather radio on one sixty two point five five.": "Listen to weather radio on 162.55.",
		"What changed on ninety four point nine since yesterday?":   "What changed on 94.9 since yesterday?",
		"Scan four, thirty three point nine, two megahertz.":        "Scan 433.92 MHz.",
		"One hundred and one point one. One oh one point one.":      "101.1. 101.1.",
		"Watch Channel Twenty Five,":                                "Watch Channel 25,",
		"Play 90 point three megahertz, or 98.5 megahertz":          "Play 90.3 MHz, or 98.5 MHz",
		"three fifteen megahertz":                                   "315 MHz",
		"a hundred point three":                                     "a 100.3",
		"Are there two planes, or one ship? What is the point?":     "Are there two planes, or one ship? What is the point?",
	} {
		if got := speech.Figures(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestSoundIsCheckedAndNothingElseGoesOn(t *testing.T) {
	good := speech.Encode(make([]int16, speech.Rate), speech.Rate)
	if got, seconds, err := speech.Check(good); err != nil || seconds != 1 || string(got) != string(good) {
		t.Fatalf("%v %v", seconds, err)
	}
	// A note in the file, as phones write them, may say where it was recorded.
	noted := append([]byte{}, good[:36]...)
	noted = append(noted, "LIST\x04\x00\x00\x00HOME"...)
	noted = append(noted, good[36:]...)
	if got, _, err := speech.Check(noted); err != nil || string(got) != string(good) {
		t.Errorf("%v", err)
	}
	for name, bad := range map[string][]byte{
		"nothing": nil, "text": []byte("hello, this is no sound"), "cut": good[:100], "other rate": speech.Encode(make([]int16, 100), 44100),
		"no sound": speech.Encode(nil, speech.Rate), "too long": speech.Encode(make([]int16, 31*speech.Rate), speech.Rate),
		"header only": good[:36], "huge size": append(append([]byte{}, good[:40]...), 0xff, 0xff, 0xff, 0xff, 1, 2),
	} {
		if _, _, err := speech.Check(bad); err == nil {
			t.Errorf("%s is taken", name)
		}
	}
}

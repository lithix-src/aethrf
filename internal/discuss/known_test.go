package discuss

import (
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/bands"
)

func TestHowAStationIsCalled(t *testing.T) {
	for q, want := range map[string]string{
		"connect us to target station KQED": "KQED", "tune me in to the station called K-Rock please": "K-Rock", "hook us up with Jazz 91": "Jazz 91",
		"play KQED FM": "KQED", "put us through to 9.1": "9.1", "watch 9-1 on the tv": "9-1", "record KALW": "KALW", "let me hear the KALW station": "KALW",
		// These name none.
		"play 98.5": "", "connect us to 98.5": "", "listen to 162.55 MHz": "", "play music": "", "play the strongest FM station": "", "connect us to that station": "",
		"play the last recording": "", "watch channel 25": "", "play 90.3 and tell me which other stations were strong here yesterday": "", "play that again": "",
	} {
		if c, _ := called(q); c.words != want {
			t.Errorf("%s: %q, want %q", q, c.words, want)
		}
	}
}

func TestMatchingStations(t *testing.T) {
	all := []known{
		{hz: 1, kind: bands.FMBroadcast, name: "KQED"}, {hz: 2, kind: bands.FMBroadcast, name: "K-ROCK 98"}, {hz: 3, kind: bands.FMBroadcast, name: "KQEI"},
		{hz: 4, kind: bands.TVBroadcast, name: "KQED+", number: "9.2", program: 2}, {hz: 4, kind: bands.TVBroadcast, name: "Kids", number: "9.3", program: 3}, {hz: 5},
	}
	for words, want := range map[string]string{
		"KQEI": "KQEI", "krock": "K-ROCK 98", "k r o c k 98": "K-ROCK 98", "rock": "K-ROCK 98", "KQED": "KQED, KQED+", "KQ": "", "9.3": "Kids", "9 dash 2": "KQED+", "9.4": "", "kids": "Kids", "nobody": "", "+": "",
	} {
		var got []string
		for _, k := range matching(all, calling{words: words}) {
			got = append(got, k.name)
		}
		if strings.Join(got, ", ") != want {
			t.Errorf("%s: %q, want %q", words, got, want)
		}
	}
}

func TestSteering(t *testing.T) {
	for q, want := range map[string]string{
		"louder": "louder", "a bit louder please": "louder", "could you turn it up": "louder", "turn up the volume": "louder", "turn the radio down a little": "quieter", "mute it": "mute",
		"sound off": "mute", "turn the sound back on": "unmute", "volume 40": "volume", "set volume to 100 percent": "volume", "pause the video": "pause", "keep playing": "", "resume": "play", "go on": "play",
		"make it full screen": "full_screen", "fullscreen": "full_screen", "record this": "start_recording", "start recording": "start_recording", "end the recording now": "stop_recording",
		// These are about something else.
		"stop": "", "play 98.5": "", "record 98.5": "", "why is it louder?": "", "don't mute it": "", "what made it louder at noon?": "", "turn it off": "", "show me what is louder": "", "volume": "", "turn up the gain": "",
	} {
		if got, _ := steered(q); got != want {
			t.Errorf("%s: %q, want %q", q, got, want)
		}
	}
}

func TestVisualsByName(t *testing.T) {
	seen := &OnPage{Screen: "station", FrequencyHz: 94_900_000}
	for q, want := range map[string]string{
		"show me the waterfall of 98.5 for the last 6 hours": `{"frequency_hz":98500000,"hours":6,"visual":"waterfall"}`,
		"Show the level of 98.5 over the last two days":      `{"frequency_hz":98500000,"hours":48,"visual":"level"}`,
		"bring up the spectrum around 433.92 MHz":            `{"frequency_hz":433920000,"visual":"spectrum"}`,
		"show me its waterfall for the past week":            `{"frequency_hz":94900000,"hours":168,"visual":"waterfall"}`,
		// The model has to think about these.
		"show me the waterfall": "", "show the spectrum and the waterfall of 98.5": "", "put the waterfall next to the map": "", "show the spectrum from 88 to 108 MHz": "",
		"what does the spectrum of 98.5 show?": "", "don't show the spectrum of 98.5": "", "show me 98.5 live": "", "show me the planes": "",
	} {
		if got := string(pictured(q, seen)); got != want {
			t.Errorf("%s: %s, want %s", q, got, want)
		}
	}
}

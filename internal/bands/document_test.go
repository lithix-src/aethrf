package bands

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "write docs/BANDS.md instead of checking it")

const document = "../../docs/BANDS.md"

func megahertz(hz int64) string { return strconv.FormatFloat(float64(hz)/1e6, 'f', -1, 64) }

func write() string {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	line("# What is on each frequency\n")
	line("What the station expects on each band, and what it can do with it. Back to the")
	line("[README](../README.md). This page is written by `task docs:bands` from `internal/bands`, the")
	line("same table that the [web page](UI.md) and `GET /v1/bands` use. Do not edit it here.\n")
	line("It follows the rules of the %s, simplified. A type taken from this table is a", Region)
	line("likely one, from the frequency alone. It is not proof of what was received.\n")
	line("## Types\n")
	line("| Type | In the API | What this version shows | Can it be played? |")
	line("| --- | --- | --- | --- |")
	words := map[Output]string{
		Audio:          "Sound, live and recorded",
		Video:          "Its picture with sound, live and recorded. See [Watch television](TELEVISION.md)",
		LevelsOnly:     "When it is there and how strongly, and nothing of its content",
		Messages:       "Its messages: who, where and how fast. See [Read messages](DECODERS.md)",
		DecoderPlanned: "Strength only. Reading its messages is planned",
	}
	for _, k := range Kinds {
		shows := words[k.Output]
		if k.Type == AircraftPosition {
			shows += ". On 978 MHz only how strongly"
		}
		if k.Type == Amateur {
			shows += ". Except the [pictures of the space station](PICTURES.md)"
		}
		line("| %s | `%s` | %s | %s |", k.Title, k.Type, shows, k.Sound)
	}
	line("\n## Bands\n")
	line("| MHz | Band | What is there | On the air |")
	line("| --- | --- | --- | --- |")
	behave := map[Pattern]string{Steady: "All the time", Bursts: "In short bursts", Passes: "For minutes, a few times a day", Varies: "Now and then"}
	for _, p := range Plan {
		line("| %s to %s | %s | %s | %s |", megahertz(p.FromHz), megahertz(p.ToHz), p.Title, p.About, behave[p.Pattern])
	}
	line("\nA frequency outside these bands is `unknown`. Only the types with sound can be listened to,")
	line("because they are broadcasts for the public. The station refuses everything else, whoever asks.")
	line("\n## How to read each type\n")
	line("The first two lines need no knowledge of radio. The third is for those who want it.")
	for _, k := range Kinds {
		line("\n### %s\n", k.Title)
		line("- **Looks like:** %s", k.Look)
		line("- **What to do:** %s", k.Next)
		line("- **Technical:** %s", k.Technical)
	}
	return b.String()
}

func TestTheDocumentShowsTheTable(t *testing.T) {
	want := write()
	if *update {
		if err := os.WriteFile(document, []byte(want), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	if got, err := os.ReadFile(document); err != nil || string(got) != want {
		t.Errorf("docs/BANDS.md is out of date (%v): run `task docs:bands`", err)
	}
}

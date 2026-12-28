package finder

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/bands"
)

var update = flag.Bool("update", false, "write docs/SIGNALS.md instead of checking it")

const document = "../../docs/SIGNALS.md"

func megahertz(hz int64) string { return strconv.FormatFloat(float64(hz)/1e6, 'f', -1, 64) }

func write() string {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	line("# What you can look for\n")
	line("Every kind of signal that the [finder](FINDER.md) knows, from 1 MHz to 6 GHz. Back to the")
	line("[README](../README.md). This page is written by `task docs:bands` from `internal/finder`,")
	line("the same table that the page and `GET /v1/finder` use. Do not edit it here.\n")
	line("It follows the rules of the %s. How easy each is to receive is a judgement for a", bands.Region)
	line("HackRF with a simple antenna. A [reception check](FINDER.md#check-what-you-can-receive)")
	line("shows what is really received where you are. To scan one, use `find-` and its ID as the")
	line("recipe, for example `find-fm-radio`. Sources are in the [plan](plans/WP7.md#sources).")
	eases := map[Ease]string{Easy: "Easy", Possible: "Takes some luck", Hard: "Needs special equipment"}
	views := map[string]string{"player": "Sound", "messages": "Spectrum. No decoder yet", "spectrum": "Spectrum", "pictures": "Pictures"}
	for _, g := range Groups {
		if g.ID == Own {
			continue
		}
		line("\n## %s\n", g.Title)
		line("| Kind | ID | MHz | You get | How easy |")
		line("| --- | --- | --- | --- | --- |")
		for _, e := range Entries {
			if e.Group == g.ID {
				view := views[e.View()]
				if p, ok := e.Decoder(); ok {
					view = "Messages, with `" + p.ID + "`. Or the spectrum"
					if p.SSTV != nil {
						view = "[Pictures](PICTURES.md), with `" + p.ID + "`. Or the spectrum"
					}
				}
				line("| %s | `%s` | %s to %s | %s | %s |", e.Title, e.ID, megahertz(e.FromHz), megahertz(e.ToHz), view, eases[e.Ease])
			}
		}
		for _, e := range Entries {
			if e.Group == g.ID {
				line("\n**%s.** %s Looks like: %s When: %s Needs: %s", e.Title, e.About, e.Look, e.When, e.Needs)
			}
		}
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
		t.Errorf("docs/SIGNALS.md is out of date (%v): run `task docs:bands`", err)
	}
}

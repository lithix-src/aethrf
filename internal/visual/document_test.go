package visual

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/bands"
)

var update = flag.Bool("update", false, "write the table in docs/VISUALS.md instead of checking it")

const (
	document = "../../docs/VISUALS.md"
	begin    = "<!-- table from internal/visual: written by `task docs:bands` -->\n"
	end      = "<!-- end of the table -->\n"
)

func TestEveryTypeHasVisuals(t *testing.T) {
	for _, k := range bands.Kinds {
		if NatureOf(k.Type) == "" || len(Levels(k.Type)) != 4 {
			t.Errorf("%s: %q, %v", k.Type, NatureOf(k.Type), Levels(k.Type))
		}
	}
	for _, a := range All {
		if a.Title == "" || a.Needs == "" || !strings.HasSuffix(a.Shows, ".") || !strings.HasSuffix(a.Read, ".") || !strings.HasSuffix(a.Use, ".") {
			t.Errorf("%+v", a)
		}
	}
}

// Sound and maps are only for what may be played and what says where it is.
func TestFittingFollowsWhatTheStationMayDo(t *testing.T) {
	for hz := int64(1e6); hz < 6e9; hz += 12_500 {
		var sound, chart bool
		for _, n := range Fitting(hz) {
			sound, chart = sound || n == Sound, chart || n == Map
		}
		if _, ok := bands.Channel(hz); sound != ok {
			t.Fatalf("%d Hz: sound is %v", hz, sound)
		}
		if chart != Placed(ReadAt(hz)) {
			t.Fatalf("%d Hz: a map is %v", hz, chart)
		}
	}
}

func table() string {
	var b strings.Builder
	b.WriteString("| Kind of signal | Normally | Visuals, best first |\n| --- | --- | --- |\n")
	row := func(title string, n Nature, names []Name) {
		fmt.Fprintf(&b, "| %s | %s | `%s` |\n", title, n, strings.Join(strings.Split(Join(names), ", "), "`, `"))
	}
	example := map[bands.Type]int64{
		bands.FMBroadcast: 98_500_000, bands.WeatherRadio: 162_550_000, bands.TVBroadcast: 539_000_000, bands.AircraftPosition: bands.AircraftMessagesHz,
		bands.ShipPosition: bands.ShipMessagesLowHz, bands.WirelessSensor: 433_920_000,
	}
	for _, k := range bands.Kinds {
		names := Levels(k.Type)
		if hz := example[k.Type]; hz > 0 {
			names = Fitting(hz)
		}
		row(k.Title, NatureOf(k.Type), names)
	}
	row("[Pictures from the space station](PICTURES.md)", Analog, Fitting(bands.PicturesHz[0]))
	return b.String()
}

func TestTheDocumentShowsTheTable(t *testing.T) {
	raw, err := os.ReadFile(document)
	if err != nil {
		t.Fatal(err)
	}
	before, rest, ok := strings.Cut(string(raw), begin)
	old, after, closed := strings.Cut(rest, end)
	if !ok || !closed {
		t.Fatal("docs/VISUALS.md has no place for the table")
	}
	if *update {
		if err := os.WriteFile(document, []byte(before+begin+table()+end+after), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	if old != table() {
		t.Error("the table in docs/VISUALS.md is out of date: run `task docs:bands`")
	}
}

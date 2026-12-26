package config

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

const minimal = `
station_id: roof
mode: hackrf
data_dir: /var/lib/aetherrf
profiles:
  - id: fm
    class: spectrum_sweep
    spectrum_sweep: { start_hz: 88000000, stop_hz: 108000000, bin_width_hz: 100000 }
duties:
  - { id: fm, profile: fm, cadence: 5m }
`

func none(string) string { return "" }

func TestDefaultsAreSafe(t *testing.T) {
	c, err := Parse([]byte(minimal), none)
	if err != nil {
		t.Fatal(err)
	}
	s := c.Profiles[0].Sweep
	if g := s.Gains; g.LNAGainDB != 16 || g.VGAGainDB != 20 || g.AmpEnabled || g.BiasTeeEnabled {
		t.Errorf("default gains %+v", g)
	}
	if s.Sweeps != 1 || c.Socket != "/var/lib/aetherrf/aetherrf.sock" || c.Heartbeat != 30*time.Second {
		t.Errorf("defaults %+v %+v", c, s)
	}
	day := 24 * time.Hour
	if r := c.Retention; r.Spectra != 90*day || r.Observations != 365*day || r.Events != 90*day || r.Interval != time.Hour {
		t.Errorf("default retention %+v", r)
	}
}

func TestEnvironmentOverrides(t *testing.T) {
	env := map[string]string{
		"AETHERRF_MODE": "simulation", "AETHERRF_DATA_DIR": "/data",
		"AETHERRF_SOCKET": "/run/a.sock", "AETHERRF_LOG_LEVEL": "debug", "AETHERRF_STATION_ID": "shed",
	}
	c, err := Parse([]byte(minimal), func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if c.Mode != evidence.ModeSimulation || c.DataDir != "/data" || c.Socket != "/run/a.sock" ||
		c.LogLevel != "debug" || c.StationID != "shed" {
		t.Errorf("%+v", c)
	}
}

func TestDaysAreADuration(t *testing.T) {
	c, err := Parse([]byte(minimal+"retention: { spectra: 7d, observations: 30d, events: 36h }\n"), none)
	if err != nil {
		t.Fatal(err)
	}
	if c.Retention.Spectra != 7*24*time.Hour || c.Retention.Events != 36*time.Hour {
		t.Errorf("%+v", c.Retention)
	}
}

func TestRejects(t *testing.T) {
	edit := func(old, repl string) string { return strings.Replace(minimal, old, repl, 1) }
	for name, c := range map[string]struct{ yaml, want string }{
		"unknown field":         {minimal + "retentoin: {}\n", "retentoin"},
		"no mode":               {edit("mode: hackrf\n", ""), "mode"},
		"bad mode":              {edit("hackrf", "live"), "mode"},
		"no station":            {edit("station_id: roof\n", ""), "station_id"},
		"bad station":           {edit("roof", "Roof One"), "station_id"},
		"relative data dir":     {edit("/var/lib/aetherrf", "data"), "data_dir"},
		"class is only a seam":  {edit("class: spectrum_sweep", "class: maritime_ais"), "maritime_ais"},
		"unknown class":         {edit("class: spectrum_sweep", "class: transmit"), "transmit"},
		"inverted range":        {edit("88000000", "118000000"), "start_hz"},
		"outside hardware":      {edit("108000000", "6001000000"), "stop_hz"},
		"not whole MHz":         {edit("88000000", "88500000"), "whole MHz"},
		"bin too narrow":        {edit("100000", "9999"), "bin_width_hz"},
		"bin too wide":          {edit("bin_width_hz: 100000", "bin_width_hz: 1000001"), "bin_width_hz"},
		"LNA off step":          {edit("bin_width_hz: 100000", "bin_width_hz: 100000, lna_gain_db: 12"), "lna_gain_db"},
		"LNA too high":          {edit("bin_width_hz: 100000", "bin_width_hz: 100000, lna_gain_db: 48"), "lna_gain_db"},
		"VGA off step":          {edit("bin_width_hz: 100000", "bin_width_hz: 100000, vga_gain_db: 21"), "vga_gain_db"},
		"duplicate duty":        {minimal + "  - { id: fm, profile: fm, cadence: 5m }\n", "duplicate"},
		"duty without profile":  {edit("profile: fm", "profile: am"), "am"},
		"cadence too short":     {edit("5m", "10s"), "cadence"},
		"no cadence":            {edit(", cadence: 5m", ""), "cadence"},
		"spectra outlive notes": {minimal + "retention: { spectra: 30d, observations: 7d }\n", "spectra"},
		"zero retention":        {minimal + "retention: { events: 0s }\n", "events"},
		"heartbeat too slow":    {minimal + "heartbeat: 1h\n", "heartbeat"},
	} {
		if _, err := Parse([]byte(c.yaml), none); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error about %q", name, err, c.want)
		}
	}
}

func TestExplicitZeroGainIsNotTheDefault(t *testing.T) {
	c, err := Parse([]byte(strings.Replace(minimal, "bin_width_hz: 100000", "bin_width_hz: 100000, lna_gain_db: 0", 1)), none)
	if err != nil {
		t.Fatal(err)
	}
	if g := c.Profiles[0].Sweep.Gains.LNAGainDB; g != 0 {
		t.Errorf("LNA gain %d, want 0", g)
	}
}

func TestExampleConfigIsValid(t *testing.T) {
	b, err := os.ReadFile("../../deploy/aetherrf.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(b, none); err != nil {
		t.Error(err)
	}
}

// A built-in recipe must always run what the finder says it does.
func TestTheFindersNamesAreReserved(t *testing.T) {
	for _, id := range []string{"finder", "reception-check", "find-fm-radio"} {
		yaml := strings.Replace(minimal, "id: fm\n", "id: "+id+"\n", 1)
		_, err := Parse([]byte(strings.Replace(yaml, "profile: fm", "profile: "+id, 1)), none)
		if err == nil || !strings.Contains(err.Error(), "reserved") {
			t.Errorf("%s: %v", id, err)
		}
	}
}

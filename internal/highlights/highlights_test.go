package highlights

import (
	"regexp"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/changes"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/signals"
)

func find(r Result, kind string) (out []Highlight) {
	for _, h := range r.Highlights {
		if h.Kind == kind {
			out = append(out, h)
		}
	}
	return out
}

func fm() Record {
	return Record{ID: "obs_1", Examined: true, Scan: true, Recipe: profile.Profile{ID: "fm", Sweep: &profile.Sweep{StartHz: 88e6, StopHz: 108e6, BinWidthHz: 1e5}}}
}

func devicesRead(all ...evidence.Device) Record {
	return Record{ID: "obs_2", Reads: true, ReadingKind: bands.ReadDevices, Read: evidence.Decoded{Messages: 9, Devices: all}}
}

func TestWarningsOfSensors(t *testing.T) {
	leak := evidence.Device{Group: evidence.Sensor, Kind: "leak", Model: "Govee-Water", ID: "7", Checked: true, States: []string{"leak", "test"}}
	unchecked, other, remote := leak, leak, leak
	unchecked.Checked, other.Group, remote.Group = false, evidence.OtherDevice, evidence.Remote
	for name, c := range map[string]struct {
		one    evidence.Device
		weight Weight
	}{"checked": {leak, Look}, "unchecked": {unchecked, Notable}, "not recognized": {other, ""}, "remote": {remote, ""}} {
		got := find(Find(devicesRead(c.one)), "sensor_warning")
		switch {
		case c.weight == "" && len(got) != 0, c.weight != "" && (len(got) != 1 || got[0].Weight != c.weight || !strings.Contains(got[0].Technical, "test")):
			t.Errorf("%s: %+v", name, got)
		}
	}
}

// A sensor without a number cannot be told from another one of its model, so a review of it
// must not hide that one.
func TestAReviewHoldsOnlyForWhatIsRecognized(t *testing.T) {
	low := evidence.Device{Group: evidence.Sensor, Model: "X", Checked: true, States: []string{"battery_low"}}
	again := func(d evidence.Device) bool {
		first, second := devicesRead(d), devicesRead(d)
		second.ID = "obs_3"
		a, b := find(Find(first), "battery_low")[0], find(Find(second), "battery_low")[0]
		return b.Same(a.Kind, a.Subject, a.FrequencyHz)
	}
	if again(low) {
		t.Error("a sensor without a number was recognized")
	}
	if low.ID = "17"; !again(low) {
		t.Error("a sensor with a number was not recognized")
	}
	at := func(hz int64) Highlight {
		r := fm()
		r.Signals = []signals.Signal{{Hz: hz, LevelDB: -40, AboveDB: 30}}
		return find(Find(r), "strongest_signal")[0]
	}
	a := at(98_490_000)
	if near, far := at(98_512_000), at(98_900_000); !near.Same(a.Kind, a.Subject, a.FrequencyHz) || far.Same(a.Kind, a.Subject, a.FrequencyHz) || near.Title != a.Title {
		t.Errorf("%q, %q and %q", a.Title, near.Title, far.Title)
	}
}

func TestManyChangesStayShort(t *testing.T) {
	r := fm()
	r.Compared = &Comparison{Scans: 40}
	for i := range 9 {
		c := changes.Change{Subject: changes.Signal, Kind: changes.Appeared, Reason: changes.NewSignal, Hz: 90e6 + int64(i)*1e6, Explained: i == 8}
		r.Compared.Changes = append(r.Compared.Changes, Change{Change: c, Detail: "New."})
	}
	got := Find(r)
	if len(find(got, "unexplained_change")) != 5 || !strings.HasPrefix(find(got, "more_changes")[0].Title, "3 more") || len(find(got, "explained_changes")) != 1 || len(find(got, "as_usual")) != 0 {
		t.Errorf("%+v", got)
	}
	id := regexp.MustCompile(`^[a-z0-9_-]{1,120}$`)
	for _, h := range got.Highlights {
		if !id.MatchString(h.ID) || h.CannotTell == "" || h.Actions == nil || len(h.Sources) == 0 {
			t.Errorf("%+v", h)
		}
	}
}

func TestAFrequencyIsNamedAsFinelyAsTheBinsAllow(t *testing.T) {
	for _, one := range []struct {
		hz, bin int64
		want    string
	}{
		{1_230_514_413, 1_000_000, "1230.5 MHz"},
		{1_230_514_413, 100_000, "1230.5 MHz"},
		{1_230_514_413, 25_000, "1230.51 MHz"},
		{162_475_300, 5_000, "162.48 MHz"},
		{162_475_300, 3_000, "162.475 MHz"},
	} {
		if got := Near(one.hz, one.bin); got != one.want {
			t.Errorf("Near(%d, %d) = %s, want %s", one.hz, one.bin, got, one.want)
		}
	}
}

package scenario

import (
	"context"
	"math"
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type diff struct {
	ObservationID string     `json:"observation_id"`
	BaselineID    string     `json:"baseline_id"`
	StartHz       int64      `json:"start_hz"`
	BinWidthHz    float64    `json:"bin_width_hz"`
	Delta         []*float64 `json:"delta_db"`
	Warnings      []string
}

// flat makes later observations return the given codes, at 0.5 dB a step.
func flat(w *testkit.World, startHz int64, width float64, codes ...byte) {
	w.Rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
		e, err := w.Rx.Healthy(ctx, req)
		if err == nil {
			e.Spectrum = &evidence.Spectrum{StartHz: startHz, BinWidthHz: width, OffsetDB: -110, ScaleDB: 0.5, Data: codes}
		}
		return e, err
	})
}

func scan(w *testkit.World, key string, s testkit.Scan) string {
	id := w.Owner().Submit(key, s).ID
	w.Sleep(10 * time.Second)
	return w.Owner().Job(id).ObservationID
}

func getDiff(w *testkit.World, id, baseline string) diff {
	return testkit.Get[diff](w, "/v1/observations/"+id+"/diff", url.Values{"baseline_id": {baseline}})
}

func wantDelta(t *testing.T, d diff, want ...float64) {
	t.Helper()
	ok := len(d.Delta) == len(want)
	for i := 0; ok && i < len(want); i++ {
		if d.Delta[i] == nil {
			ok = math.IsNaN(want[i])
		} else {
			ok = math.Abs(*d.Delta[i]-want[i]) < 0.05
		}
	}
	if !ok {
		got := []any{}
		for _, v := range d.Delta {
			if v == nil {
				got = append(got, nil)
			} else {
				got = append(got, *v)
			}
		}
		t.Errorf("delta %v, want %v", got, want)
	}
}

func TestC_DiffNamesWhatItCompares(t *testing.T) {
	none := math.NaN()
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		flat(w, 88_000_000, 1e6, 10, 20, 30, 255)
		base := scan(w, "baseline-1", fm)
		flat(w, 88_000_000, 1e6, 10, 30, 255, 40)
		same := scan(w, "same-gains", fm)
		calls := len(w.Rx.Calls())

		d := getDiff(w, same, base)
		if d.ObservationID != same || d.BaselineID != base || d.StartHz != 88_000_000 || d.BinWidthHz != 1e6 || len(d.Warnings) != 0 {
			t.Errorf("diff %+v", d)
		}
		wantDelta(t, d, 0, 5, none, none)

		loud := fm
		loud.Gains = &profile.Gains{LNAGainDB: 32, VGAGainDB: 20}
		louder := scan(w, "more-gain", loud)
		if d := getDiff(w, louder, base); !slices.Equal(d.Warnings, []string{"gain_mismatch", "config_source_mismatch"}) {
			t.Errorf("warnings %v", d.Warnings)
		}

		// Two bins of equal power add up to 3.01 dB more, and one empty half leaves no value.
		flat(w, 88_000_000, 5e5, 10, 10, 20, 20, 30, 255, 40, 40)
		fine := scan(w, "fine-bins", fm)
		d = getDiff(w, fine, base)
		if d.BinWidthHz != 1e6 || !slices.Equal(d.Warnings, []string{"bin_width_mismatch"}) {
			t.Errorf("diff %+v", d)
		}
		wantDelta(t, d, 3.01, 3.01, none, none)
		wantDelta(t, getDiff(w, base, fine), -3.01, -3.01, none, none)

		flat(w, 90_000_000, 1e6, 34, 44, 54)
		shifted := scan(w, "other-range", fm)
		d = getDiff(w, shifted, base)
		if d.StartHz != 90_000_000 || !slices.Equal(d.Warnings, []string{"range_mismatch"}) {
			t.Errorf("diff %+v", d)
		}
		wantDelta(t, d, 2, none)

		flat(w, 2_400_000_000, 1e6, 1, 2)
		far := scan(w, "far-away", fm)
		w.Owner().Refused(409, "invalid_state", "GET", "/v1/observations/"+far+"/diff?baseline_id="+base, "", nil)
		w.Owner().Refused(404, "not_found", "GET", "/v1/observations/"+base+"/diff?baseline_id=obs_missing", "", nil)
		w.Owner().Refused(404, "not_found", "GET", "/v1/observations/obs_missing/diff?baseline_id="+base, "", nil)
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/observations/"+base+"/diff", "", nil)
		if n := len(w.Rx.Calls()); n != calls+4 {
			t.Errorf("reading diffs used the receiver: %d calls", n-calls-4)
		}
	})
}

func TestC_DiffOfAnExpiredSpectrum(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties, w.Cfg.Retention.Spectra = nil, time.Hour
		w.Start()
		defer w.Stop()
		old := scan(w, "scan-old-1", fm)
		w.Sleep(3 * time.Hour)
		young := scan(w, "scan-new-1", fm)
		w.Owner().Refused(410, "spectrum_expired", "GET", "/v1/observations/"+young+"/diff?baseline_id="+old, "", nil)
	})
}

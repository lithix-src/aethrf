package hackrf

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/sstv/sstvtest"
)

// passing is the beginning of a picture as the radio delivers it, 300 kHz above the middle.
func passing(seconds float64) []byte {
	i, q := sstvtest.Signal{Mode: "Robot 36", SNRDB: 25, OffsetHz: 6000, DriftHz: -50}.Send(sstvtest.Card(320, 240))
	const times = 8_000_000 / sstvtest.RateHz
	n := int(seconds * sstvtest.RateHz)
	iq := make([]byte, 0, 2*times*n)
	for k := range n {
		for part := range times {
			f := float64(part) / times
			a, b := float64(i[k])*(1-f)+float64(i[k+1])*f, float64(q[k])*(1-f)+float64(q[k+1])*f
			sin, cos := math.Sincos(2 * math.Pi * float64((k*times+part)%80*3) / 80)
			iq = append(iq, byte(int8(50*(a*cos-b*sin))), byte(int8(50*(a*sin+b*cos))))
		}
	}
	return iq
}

func TestLookForPictures(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	if err := os.WriteFile(filepath.Join(dir, onAir), passing(5), 0o600); err != nil {
		t.Fatal(err)
	}
	a := host(t, dir, nil)
	if !slices.Contains(a.Classes(), profile.ISSPictures) {
		t.Errorf("classes %v", a.Classes())
	}
	v := &viewer{}
	req := receiver.Request{JobID: "job_1", Stream: v, Profile: profile.Profile{
		ID: "pictures", Class: profile.ISSPictures, MaxDuration: time.Minute,
		SSTV: &profile.Decode{FrequencyHz: 437_550_000, Seconds: 5, Gains: profile.Gains{LNAGainDB: 40, VGAGainDB: 24}},
	}}
	e, err := a.Observe(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	want := "env=[TZ=UTC] args=-d " + serial + " -a 0 -p 0 -l 40 -g 24 -f 437250000 -s 8000000 -b 6000000 -u iss"
	if got := ran(t, dir, listenTool); len(got) != 1 || got[0] != want {
		t.Errorf("ran  %q\nwant %q", got, want)
	}
	if len(v.pictures) < 3 || len(v.pcm) != 0 || !v.reception.Heard {
		t.Fatalf("%d messages about pictures, %d samples of sound, %+v", len(v.pictures), len(v.pcm), v.reception)
	}
	last := v.pictures[len(v.pictures)-1]
	if last.Mode != "Robot 36" || last.Number != 1 || !last.Done || last.Lines < 24 || last.Received < 24 || last.StartMissed {
		t.Errorf("mode %s, number %d, done %v, %d of %d lines", last.Mode, last.Number, last.Done, last.Received, last.Lines)
	}
	if e.Dropouts == nil || e.Spectrum == nil || v.spectra < 40 || e.Decoded != nil {
		t.Errorf("evidence %+v, %d spectra", e, v.spectra)
	}
}

func (v *viewer) Picture(p evidence.Picture, _ int) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.pictures = append(v.pictures, p)
}

package hackrf

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

func planes(seconds int) receiver.Request {
	return receiver.Request{JobID: "job_1", Stream: &viewer{}, Decoded: func(evidence.Decoded) {}, Profile: profile.Profile{
		ID: "planes", Class: profile.AviationADSB, MaxDuration: time.Minute,
		ADSB: &profile.Decode{Seconds: seconds, Gains: profile.Gains{LNAGainDB: 40, VGAGainDB: 40}},
	}}
}

func addresses(d *evidence.Decoded) []string {
	var out []string
	for _, a := range d.Aircraft {
		out = append(out, a.Address)
	}
	slices.Sort(out)
	return out
}

func TestReadAircraftForSomeTime(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	a := host(t, dir, nil)
	if !slices.Contains(a.Classes(), profile.AviationADSB) {
		t.Errorf("classes %v", a.Classes())
	}
	req := planes(2)
	e, err := a.Observe(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	want := "env=[TZ=UTC] args=-d " + serial + " -a 0 -p 0 -l 40 -g 40 -f 1089700000 -s 8000000 -b 6000000 -u adsb"
	if got := ran(t, dir, listenTool); len(got) != 1 || got[0] != want {
		t.Errorf("ran  %q\nwant %q", got, want)
	}
	if e.Decoded == nil || !slices.Equal(addresses(e.Decoded), []string{"4840d6", "485020"}) {
		t.Fatalf("read %+v", e.Decoded)
	}
	if n := e.Decoded.Messages; n < 1900 || n > 2100 {
		t.Errorf("%d messages in 2 s, want 2000", n)
	}
	if e.Dropouts == nil || *e.Dropouts != 0 || e.Spectrum == nil || e.AppliedGains != req.Profile.ADSB.Gains || len(req.Stream.(*viewer).pcm) != 0 {
		t.Errorf("evidence %+v", e)
	}
}

func TestReadAircraftLive(t *testing.T) {
	req, _ := live(planes(5), 15)
	var got []evidence.Decoded
	req.Decoded = func(d evidence.Decoded) { got = append(got, d) }
	e, err := host(t, install(t, fake{Info: "info-ok"}), nil).Observe(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 || len(got[0].Aircraft) != 2 || e.Decoded.Messages < got[0].Messages {
		t.Errorf("shown %+v, kept %+v", got, e.Decoded)
	}
}

func TestReadingFails(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	if err := os.Remove(filepath.Join(dir, listenTool)); err != nil {
		t.Fatal(err)
	}
	a := host(t, dir, nil)
	if slices.Contains(a.Classes(), profile.AviationADSB) {
		t.Error("it says that it can read aircraft messages")
	}
	_, err := a.Observe(context.Background(), planes(5))
	_ = wantFault(t, err, evidence.ReceiverUnavailable, "tool_missing", listenTool)
}

func TestReadShips(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	a := host(t, dir, nil)
	if !slices.Contains(a.Classes(), profile.MaritimeAIS) {
		t.Errorf("classes %v", a.Classes())
	}
	shown := 0
	req := receiver.Request{JobID: "job_1", Stream: &viewer{}, Decoded: func(d evidence.Decoded) { shown += len(d.Ships) }, Profile: profile.Profile{
		ID: "ships", Class: profile.MaritimeAIS, MaxDuration: time.Minute,
		AIS: &profile.Decode{Seconds: 2, Gains: profile.Gains{LNAGainDB: 32, VGAGainDB: 30}},
	}}
	e, err := a.Observe(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	want := "env=[TZ=UTC] args=-d " + serial + " -a 0 -p 0 -l 32 -g 30 -f 161700000 -s 8000000 -b 6000000 -u ais"
	if got := ran(t, dir, listenTool); len(got) != 1 || got[0] != want {
		t.Errorf("ran  %q\nwant %q", got, want)
	}
	if e.Decoded == nil || len(e.Decoded.Ships) != 2 || e.Decoded.Messages < 28 || shown == 0 {
		t.Fatalf("read %+v, shown %d", e.Decoded, shown)
	}
	if e.AppliedGains != req.Profile.AIS.Gains || e.Summary == nil {
		t.Errorf("evidence %+v", e)
	}
}

package hackrf

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/devices"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

func house(seconds int) receiver.Request {
	return receiver.Request{JobID: "job_1", Stream: &viewer{}, Decoded: func(evidence.Decoded) {}, Profile: profile.Profile{
		ID: "house", Class: profile.ISMSensors, MaxDuration: time.Minute,
		ISM: &profile.Decode{FrequencyHz: 433_920_000, Seconds: seconds, Gains: profile.Gains{LNAGainDB: 24, VGAGainDB: 24}},
	}}
}

func TestReadSensorsAndRemotes(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	a := host(t, dir, nil)
	if !slices.Contains(a.Classes(), profile.ISMSensors) {
		t.Errorf("classes %v", a.Classes())
	}
	req := house(3)
	presses := 0
	req.Pressed = func(devices.Press) { presses++ }
	e, err := a.Observe(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	want := "env=[TZ=UTC] args=-d " + serial + " -a 0 -p 0 -l 24 -g 24 -f 433620000 -s 8000000 -b 6000000 -u ism"
	if got := ran(t, dir, listenTool); len(got) != 1 || got[0] != want {
		t.Errorf("ran  %q\nwant %q", got, want)
	}
	want = "env=[TZ=UTC] args=-c 0 -r cs16:- -s 250000 -F json -M level -M time:usec -C si"
	if got := ran(t, dir, sensorTool); len(got) != 1 || got[0] != want {
		t.Errorf("ran  %q\nwant %q", got, want)
	}
	d := e.Decoded
	if d == nil || len(d.Devices) != 2 || d.Devices[0].Kind != "thermometer" || d.Devices[1].Group != evidence.Remote || d.Messages < 5 || d.Messages > 7 {
		t.Fatalf("read %+v", d)
	}
	if presses < 2 {
		t.Errorf("%d presses", presses)
	}
	if text := fmt.Sprintf("%+v", *d); strings.Contains(text, fakeCode) {
		t.Errorf("a code came out: %s", text)
	}
	if e.Dropouts == nil || e.Spectrum == nil || e.AppliedGains != req.Profile.ISM.Gains {
		t.Errorf("evidence %+v", e)
	}
}

func TestReadSensorsLive(t *testing.T) {
	req, _ := live(house(5), 30)
	shown := 0
	req.Decoded = func(d evidence.Decoded) { shown = max(shown, len(d.Devices)) }
	e, err := host(t, install(t, fake{Info: "info-ok"}), nil).Observe(context.Background(), req)
	if err != nil || shown != 2 || len(e.Decoded.Devices) != 2 {
		t.Errorf("%v, shown %d, kept %+v", err, shown, e.Decoded)
	}
}

// If the decoder fails, that is said, and the radio is not blamed for it.
func TestSensorDecoderFails(t *testing.T) {
	for _, how := range []string{"crash", "hang"} {
		_, err := host(t, install(t, fake{Info: "info-ok", Sensors: how}), nil).Observe(context.Background(), house(1))
		f := wantFault(t, err, evidence.ReceiverUnavailable, evidence.ReasonAdapterError, sensorTool)
		if strings.Contains(f.Detail, fakeCode) {
			t.Errorf("a code is in %q", f.Detail)
		}
	}
	dir := install(t, fake{Info: "info-ok"})
	if err := os.Remove(filepath.Join(dir, sensorTool)); err != nil {
		t.Fatal(err)
	}
	a := host(t, dir, nil)
	if slices.Contains(a.Classes(), profile.ISMSensors) || !slices.Contains(a.Classes(), profile.AviationADSB) {
		t.Errorf("classes %v", a.Classes())
	}
	_, err := a.Observe(context.Background(), house(1))
	_ = wantFault(t, err, evidence.ReceiverUnavailable, "tool_missing", sensorTool)
}

func TestReadingSensorsStops(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
	defer cancel()
	began := time.Now()
	_, err := host(t, install(t, fake{Info: "info-ok"}), nil).Observe(ctx, house(60))
	if err == nil || time.Since(began) > 4*time.Second {
		t.Errorf("%v after %s", err, time.Since(began))
	}
}

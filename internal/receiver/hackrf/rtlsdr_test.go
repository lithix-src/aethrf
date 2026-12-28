package hackrf

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/sstv/sstvtest"
)

const stick = "00000001"

var tunerUSB = map[string][3]string{"1-1": {"0bda", "2838", stick}, "1-2": {"1d50", "6089", serial}}

// rtl returns an adapter for a pretend RTL-SDR.
func rtl(t *testing.T, f fake, usb map[string][3]string) (receiver.Receiver, string) {
	t.Helper()
	dir := install(t, f)
	return computer(t, dir, usb).Open(radios.RTLSDR, stick), dir
}

func fmScan(sweeps int) receiver.Request {
	return receiver.Request{JobID: "job_1", Serial: stick, Profile: profile.Profile{
		ID: "fm", Class: profile.SpectrumSweep, MaxDuration: time.Minute,
		Sweep: &profile.Sweep{StartHz: 88e6, StopHz: 107e6, BinWidthHz: 100_000, Sweeps: sweeps, Gains: profile.Gains{LNAGainDB: 16, VGAGainDB: 20}},
	}}
}

func TestRTLSDR_ScansInPasses(t *testing.T) {
	a, dir := rtl(t, fake{}, tunerUSB)
	for _, c := range profile.Classes {
		if want := c != profile.NarrowbandIQ && c != profile.BroadcastTV; slices.Contains(a.Classes(), c) != want {
			t.Errorf("class %s: %v", c, !want)
		}
	}
	req, last := fmScan(50), 0
	req.Progress = func(done int) { last = done }
	e, err := a.Observe(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if g := e.AppliedGains; !g.Tuner || g.TunerTenthsDB != 364 || g.BiasTeeEnabled || len(g.Validate()) > 0 {
		t.Errorf("gains %+v", g)
	}
	if e.Sweeps != 3 || last != 50 || e.HardwareSerial != stick || e.Dropouts != nil {
		t.Errorf("%d passes, progress %d, %+v", e.Sweeps, last, e)
	}
	// 19 MHz: the last step reaches beyond the range, which is cut off.
	if s := e.Spectrum; s.StartHz != 88e6 || s.BinWidthHz != 100_000 || len(s.Data) != 190 || slices.Contains(s.Data, 255) {
		t.Errorf("%d bins of %.0f Hz from %d", len(s.Data), s.BinWidthHz, s.StartHz)
	}
	if got := ran(t, dir, tunerTool); len(got) != 1 || !strings.HasSuffix(got[0], "args=-d 00000001 -g 360 -p 0 -r 88:107 -n 24 -N 3") {
		t.Errorf("%q", got)
	}
	if n := len(ran(t, dir, "hackrf_info")); n != 0 {
		t.Error("it asked the HackRF")
	}
}

func TestRTLSDR_ListensAndReads(t *testing.T) {
	a, dir := rtl(t, fake{}, tunerUSB)
	v := &viewer{}
	e, err := a.Observe(context.Background(), receiver.Request{JobID: "job_1", Serial: stick, Stream: v, Profile: profile.Profile{
		ID: "radio", Class: profile.BroadcastAudio, MaxDuration: time.Minute, Audio: &profile.Audio{FrequencyHz: 98_500_000, Seconds: 5, Gains: profile.Gains{LNAGainDB: 40}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(v.pcm); n < 4.8*receiver.AudioRateHz || !v.reception.Heard {
		t.Errorf("%d samples of sound, %+v", n, v.reception)
	}
	crossings := 0
	for i := 1; i < len(v.pcm); i++ {
		if v.pcm[i-1] < 0 && v.pcm[i] >= 0 {
			crossings++
		}
	}
	if hz := float64(crossings) / (float64(len(v.pcm)) / receiver.AudioRateHz); math.Abs(hz-1000) > 10 {
		t.Errorf("a tone of 1000 Hz sounds like %.0f", hz)
	}
	for _, s := range []*evidence.Spectrum{e.Spectrum, &v.last} {
		high := s.StartHz + int64(float64(len(s.Data))*s.BinWidthHz)
		if s.StartHz < 97_300_000 || high > 99_100_000 || high-s.StartHz < 1_780_000 {
			t.Errorf("the spectrum shows %d to %d", s.StartHz, high)
		}
	}
	if math.Abs(float64(e.Summary.PeakHz-98_500_000)) > 60_000 {
		t.Errorf("%+v", e.Summary)
	}
	req := planes(5)
	req.Serial = stick
	if e, err = a.Observe(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if got := addresses(e.Decoded); !slices.Equal(got, []string{"4840d6", "485020"}) {
		t.Errorf("aircraft %v", got)
	}
	got := ran(t, dir, tunerTool)
	if len(got) != 2 || !strings.HasSuffix(got[0], "-g 400 -p 0 -f 98200000") || !strings.HasSuffix(got[1], "-g 800 -p 0 -f 1090000000 -u adsb") {
		t.Errorf("%q", got)
	}
}

// passingStick is the beginning of a picture as this radio delivers it, 300 kHz above the middle.
func passingStick(seconds float64) []byte {
	i, q := sstvtest.Signal{Mode: "Robot 36", SNRDB: 25, OffsetHz: 6000, DriftHz: -50}.Send(sstvtest.Card(320, 240))
	const rate = 2_400_000
	iq := make([]byte, 0, int(2*seconds*rate))
	for n := range int(seconds * rate) {
		at := float64(n) * sstvtest.RateHz / rate
		k := int(at)
		f := at - float64(k)
		a, b := float64(i[k])*(1-f)+float64(i[k+1])*f, float64(q[k])*(1-f)+float64(q[k+1])*f
		sin, cos := math.Sincos(2 * math.Pi * float64(n%8) / 8)
		iq = append(iq, byte(127.5+50*(a*cos-b*sin)), byte(127.5+50*(a*sin+b*cos)))
	}
	return iq
}

func TestRTLSDR_LooksForPictures(t *testing.T) {
	a, dir := rtl(t, fake{}, tunerUSB)
	if err := os.WriteFile(filepath.Join(dir, onAir), passingStick(5), 0o600); err != nil {
		t.Fatal(err)
	}
	v := &viewer{}
	e, err := a.Observe(context.Background(), receiver.Request{JobID: "job_1", Serial: stick, Stream: v, Profile: profile.Profile{
		ID: "pictures", Class: profile.ISSPictures, MaxDuration: time.Minute,
		SSTV: &profile.Decode{FrequencyHz: 145_800_000, Seconds: 5, Gains: profile.Gains{LNAGainDB: 40, VGAGainDB: 24}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(v.pictures) < 3 || len(v.pcm) != 0 || !e.AppliedGains.Tuner {
		t.Fatalf("%d messages about pictures, %d samples of sound, %+v", len(v.pictures), len(v.pcm), e.AppliedGains)
	}
	if last := v.pictures[len(v.pictures)-1]; last.Mode != "Robot 36" || last.Received < 24 || last.StartMissed {
		t.Errorf("mode %s, %d of %d lines", last.Mode, last.Received, last.Lines)
	}
	if got := ran(t, dir, tunerTool); len(got) != 1 || !strings.HasSuffix(got[0], "-g 640 -p 0 -f 145500000 -u iss") {
		t.Errorf("%q", got)
	}
}

func TestRTLSDR_SaysWhatIsWrong(t *testing.T) {
	twice := map[string][3]string{"1-1": {"0bda", "2838", stick}, "1-2": {"0bda", "2838", stick}}
	other := map[string][3]string{"1-1": {"0bda", "2838", "00000002"}}
	for name, c := range map[string]struct {
		rx     string
		usb    map[string][3]string
		kind   evidence.FaultKind
		reason string
		says   string
		runs   int
	}{
		"nothing is plugged in": {"", nil, evidence.HardwareFault, evidence.ReasonDeviceNotFound, "was not found", 0},
		"another one is":        {"", other, evidence.HardwareFault, evidence.ReasonDeviceNotFound, stick, 0},
		"two are the same":      {"", twice, evidence.ReceiverUnavailable, evidence.ReasonDeviceAmbiguous, "rtl_eeprom", 0},
		"not allowed":           {"denied", tunerUSB, evidence.ReceiverUnavailable, evidence.ReasonAccessDenied, "udev", 1},
		"in use":                {"claimed", tunerUSB, evidence.ReceiverUnavailable, evidence.ReasonDeviceBusy, "dvb_usb_rtl28xxu", 1},
		"it stops":              {"unplug", tunerUSB, evidence.HardwareFault, evidence.ReasonToolFailure, "still connected", 1},
		"it cannot tune there":  {"deaf", tunerUSB, evidence.ReceiverUnavailable, evidence.ReasonAdapterError, "does not reach", 1},
	} {
		t.Run(name, func(t *testing.T) {
			a, dir := rtl(t, fake{Rx: c.rx}, c.usb)
			_, err := a.Observe(context.Background(), fmScan(1))
			if f := fault(t, err); f.Kind != c.kind || f.Reason != c.reason || !strings.Contains(f.Detail, c.says) {
				t.Errorf("%+v", f)
			}
			if n := len(ran(t, dir, tunerTool)); n != c.runs {
				t.Errorf("the program ran %d times", n)
			}
		})
	}
	t.Run("unplugged", func(t *testing.T) {
		dir := install(t, fake{Rx: "unplug"})
		h := computer(t, dir, tunerUSB)
		if err := os.RemoveAll(filepath.Join(h.opts.Root, "gone")); err != nil {
			t.Fatal(err)
		}
		req := fmScan(1)
		time.AfterFunc(100*time.Millisecond, func() { _ = os.RemoveAll(filepath.Join(h.opts.Root, "sys/bus/usb/devices/1-1")) })
		_, err := h.Open(radios.RTLSDR, stick).Observe(context.Background(), req)
		if f := fault(t, err); f.Reason != evidence.ReasonUSBDisconnected {
			t.Errorf("%+v", f)
		}
	})
	t.Run("the program is missing", func(t *testing.T) {
		dir := install(t, fake{})
		if err := os.Remove(filepath.Join(dir, tunerTool)); err != nil {
			t.Fatal(err)
		}
		a := computer(t, dir, tunerUSB).Open(radios.RTLSDR, stick)
		_, err := a.Observe(context.Background(), fmScan(1))
		if f := fault(t, err); len(a.Classes()) != 0 || f.Reason != evidence.ReasonToolMissing {
			t.Errorf("%v, %+v", a.Classes(), f)
		}
	})
}

func fault(t *testing.T, err error) *evidence.Fault {
	t.Helper()
	var f *evidence.Fault
	if !errors.As(err, &f) {
		t.Fatalf("not a fault: %v", err)
	}
	return f
}

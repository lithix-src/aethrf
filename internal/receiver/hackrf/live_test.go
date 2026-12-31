package hackrf

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// viewer counts what it is shown, and calls after with every spectrum.
type viewer struct {
	mu        sync.Mutex
	spectra   int
	last      evidence.Spectrum
	pcm       []int16
	reception evidence.Reception
	tv        []evidence.Television
	video     [][]byte
	firsts    int
	pictures  []evidence.Picture
	after     func(spectra int)
}

func (v *viewer) Spectrum(s evidence.Spectrum) {
	v.mu.Lock()
	v.spectra++
	v.last = s
	n := v.spectra
	v.mu.Unlock()
	if v.after != nil {
		v.after(n)
	}
}

func (v *viewer) Audio(pcm []int16) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.pcm = append(v.pcm, pcm...)
}

func (v *viewer) Reception(r evidence.Reception) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.reception = r
}

func (v *viewer) Said(evidence.Said)           {}
func (v *viewer) Alerts([]evidence.HeardAlert) {}
func (v *viewer) Television(t evidence.Television) {
	v.mu.Lock()
	v.tv = append(v.tv, t)
	v.mu.Unlock()
}
func (v *viewer) Video(piece []byte, first bool) {
	v.mu.Lock()
	v.video = append(v.video, piece)
	if first {
		v.firsts++
	}
	v.mu.Unlock()
}

// live makes a session that finishes after so many spectra. 0 is never.
func live(req receiver.Request, spectra int) (receiver.Request, *viewer) {
	finish := make(chan struct{})
	v := &viewer{after: func(n int) {
		if n == spectra {
			close(finish)
		}
	}}
	req.Live, req.Finish, req.Stream = true, finish, v
	return req, v
}

func station(seconds int) receiver.Request {
	return receiver.Request{JobID: "job_1", Stream: &viewer{}, Profile: profile.Profile{
		ID: "radio", Class: profile.BroadcastAudio, MaxDuration: time.Minute,
		Audio: &profile.Audio{FrequencyHz: 98_500_000, Seconds: seconds, Gains: profile.Gains{LNAGainDB: 24, VGAGainDB: 20}},
	}}
}

func TestLiveSweepRunsUntilItIsFinished(t *testing.T) {
	dir := install(t, fake{Info: "info-ok", SlowMS: 20})
	req, v := live(fm(), 3)
	e, err := host(t, dir, nil).Observe(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	want := "env=[TZ=UTC] args=-d " + serial + " -l 16 -g 20 -f 88:108 -w 100000"
	if got := ran(t, dir, "hackrf_sweep"); len(got) != 1 || got[0] != want {
		t.Errorf("ran  %q\nwant %q", got, want)
	}
	if v.spectra < 3 || len(v.last.Data) != 204 {
		t.Errorf("it showed %d spectra, the last with %d bins", v.spectra, len(v.last.Data))
	}
	// Three frames are 0.4 s apart, in which there are up to 20 sweeps.
	if e.Sweeps < 5 || e.Sweeps > 100 || len(e.Spectrum.Data) != 204 || e.EndedAt.Sub(e.StartedAt) < 400*time.Millisecond {
		t.Errorf("%d sweeps, %d bins, from %v to %v", e.Sweeps, len(e.Spectrum.Data), e.StartedAt, e.EndedAt)
	}
}

// Whoever finishes at once still gets one whole sweep.
func TestLiveFinishedAtOnce(t *testing.T) {
	for name, req := range map[string]receiver.Request{"sweep": fm(), "station": station(5)} {
		t.Run(name, func(t *testing.T) {
			finish := make(chan struct{})
			close(finish)
			req.Live, req.Finish, req.Stream = true, finish, &viewer{}
			e, err := host(t, install(t, fake{Info: "info-ok", SlowMS: 20}), nil).Observe(context.Background(), req)
			if err != nil || e.Spectrum == nil {
				t.Errorf("got %+v, %v", e, err)
			}
		})
	}
}

func TestListenForSomeTime(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	a := host(t, dir, nil)
	if !slices.Contains(a.Classes(), profile.BroadcastAudio) {
		t.Errorf("classes %v", a.Classes())
	}
	req := station(2)
	e, err := a.Observe(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	// Tuned 300 kHz below the station.
	want := "env=[TZ=UTC] args=-d " + serial + " -a 0 -p 0 -l 24 -g 20 -f 98200000 -s 8000000 -b 6000000"
	if got := ran(t, dir, listenTool); len(got) != 1 || got[0] != want {
		t.Errorf("ran  %q\nwant %q", got, want)
	}
	v := req.Stream.(*viewer)
	if s := float64(len(v.pcm)) / evidence.AudioRateHz; s < 2 || s > 2.1 {
		t.Errorf("%.2f s of sound, want 2", s)
	}
	loudest := 0.0
	for _, x := range v.pcm {
		loudest = max(loudest, math.Abs(float64(x)))
	}
	if !v.reception.Heard || loudest < 5000 {
		t.Errorf("reception %+v, loudest %v", v.reception, loudest)
	}
	if e.Dropouts == nil || *e.Dropouts != 2 {
		t.Errorf("dropouts %v, want the 2 that the program reported", e.Dropouts)
	}
	if p := e.Summary.PeakHz; p < 98_300_000 || p > 98_700_000 || e.AppliedGains != req.Profile.Audio.Gains {
		t.Errorf("peak at %d with gains %+v", p, e.AppliedGains)
	}
}

func TestListenLive(t *testing.T) {
	req, v := live(station(5), 4)
	if _, err := host(t, install(t, fake{Info: "info-ok"}), nil).Observe(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if v.spectra < 4 || len(v.pcm) < evidence.AudioRateHz/4 {
		t.Errorf("%d spectra and %d samples of sound", v.spectra, len(v.pcm))
	}
}

// A live session has no deadline to end it, so each of these has to end by itself.
func TestLiveFailures(t *testing.T) {
	sweep, listen := fm(), station(5)
	for name, c := range map[string]struct {
		req    receiver.Request
		f      fake
		kind   evidence.FaultKind
		reason string
	}{
		"sweep unplugged, exit 0": {sweep, fake{Sweep: "sweep-unplug", InfoAfter: "info-none"}, evidence.HardwareFault, "usb_disconnected"},
		"sweep ended by itself":   {sweep, fake{Rows: 3}, evidence.HardwareFault, "tool_failure"},
		"sweep hangs":             {sweep, fake{Sweep: "hang"}, evidence.HardwareFault, "tool_failure"},
		"no samples":              {listen, fake{Rx: "silent"}, evidence.HardwareFault, "tool_failure"},
		"radio unplugged":         {listen, fake{Rx: "unplug", InfoAfter: "info-none"}, evidence.HardwareFault, "usb_disconnected"},
		"radio hangs":             {listen, fake{Rx: "hang"}, evidence.HardwareFault, "tool_failure"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c.f.Info = "info-ok"
			req, _ := live(c.req, 0)
			e, err := host(t, install(t, c.f), nil).Observe(context.Background(), req)
			_ = wantFault(t, err, c.kind, c.reason)
			if e.Spectrum != nil {
				t.Errorf("a failed session returned evidence %+v", e)
			}
		})
	}
}

// A computer that is slow with what it got is not a radio that measures nothing.
func TestASlowReaderIsNotASilentRadio(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	finish, enough := make(chan struct{}), make(chan struct{})
	close(finish)
	_, err := endless(context.Background(), finish, enough, program{path: filepath.Join(dir, listenTool)}, func(from io.Reader) error {
		piece := make([]byte, 1<<10)
		if _, err := io.ReadFull(from, piece); err != nil {
			return err
		}
		time.Sleep(stalledAfter + time.Second/2)
		if _, err := io.ReadFull(from, piece); err != nil {
			return fmt.Errorf("the program was stopped meanwhile: %w", err)
		}
		close(enough)
		_, _ = io.Copy(io.Discard, from)
		return nil
	}, "-u", "adsb")
	if err != nil {
		t.Error(err)
	}
}

func TestCancellingALiveSessionKeepsNothing(t *testing.T) {
	for name, req := range map[string]receiver.Request{"sweep": fm(), "station": station(5)} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			req, v := live(req, 0)
			v.after = func(int) { cancel() }
			e, err := host(t, install(t, fake{Info: "info-ok", SlowMS: 20}), nil).Observe(ctx, req)
			if !errors.Is(err, context.Canceled) || e.Spectrum != nil {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestWithoutItsProgramTheStationCannotListen(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	if err := os.Remove(filepath.Join(dir, listenTool)); err != nil {
		t.Fatal(err)
	}
	a := host(t, dir, nil)
	if slices.Contains(a.Classes(), profile.BroadcastAudio) {
		t.Error("it says that it can listen")
	}
	_, err := a.Observe(context.Background(), station(5))
	f := wantFault(t, err, evidence.ReceiverUnavailable, "tool_missing", listenTool)
	if strings.Contains(f.Detail, "package hackrf") {
		t.Errorf("detail %q names the wrong package", f.Detail)
	}
}

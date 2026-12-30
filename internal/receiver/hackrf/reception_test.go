package hackrf

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

type ended struct {
	e   evidence.Evidence
	err error
}

func observe(ctx context.Context, a receiver.Receiver, req receiver.Request) <-chan ended {
	c := make(chan ended, 1)
	go func() {
		e, err := a.Observe(ctx, req)
		c <- ended{e, err}
	}()
	return c
}

// nth returns a stream that closes the channel at its nth spectrum.
func nth(n int) (*viewer, <-chan struct{}) {
	c := make(chan struct{})
	return &viewer{after: func(got int) {
		if got == n {
			close(c)
		}
	}}, c
}

// liveAt is a live session on a station that ends when finish is closed. The pretend radio is
// tuned to 98.2 MHz and has a station on 98.5.
func liveAt(hz int64, v *viewer) (req receiver.Request, finish chan struct{}) {
	req, finish = station(5), make(chan struct{})
	audio := *req.Profile.Audio
	audio.FrequencyHz = hz
	req.Profile.Audio, req.CenterHz, req.Live, req.Finish, req.Stream = &audio, 98_200_000, true, finish, v
	return req, finish
}

// until waits for the spectra of nth. A session that ended before them has failed.
func until(t *testing.T, seen <-chan struct{}, session <-chan ended) {
	t.Helper()
	select {
	case <-seen:
	case r := <-session:
		t.Fatalf("it ended too early: %v", r.err)
	}
}

func (v *viewer) frames() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.spectra
}

func got(t *testing.T, c <-chan ended) ended {
	t.Helper()
	select {
	case r := <-c:
		return r
	case <-time.After(2 * time.Minute): // The race detector makes television slow.
		t.Fatal("it did not end")
		return ended{}
	}
}

func TestTogether_TwoStationsFromOneRun(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	a := host(t, dir, nil)
	v1, some := nth(3)
	one, finishOne := liveAt(98_500_000, v1)
	first := observe(context.Background(), a, one)
	until(t, some, first)
	v2, more := nth(12) // It takes a second, ten spectra, to say whether there is a station.
	two, finishTwo := liveAt(99_900_000, v2)
	second := observe(context.Background(), a, two)
	until(t, more, second)
	close(finishOne)
	r1 := got(t, first)
	if r1.err != nil || r1.e.HardwareSerial != serial || r1.e.Spectrum == nil || r1.e.Dropouts != nil {
		t.Fatalf("the first: %+v, %v", r1.e, r1.err)
	}
	before := v2.frames()
	for v2.frames() < before+5 { // Counted, because a busy computer needs longer.
		time.Sleep(10 * time.Millisecond)
	}
	close(finishTwo)
	r2 := got(t, second)
	if r2.err != nil || r2.e.Spectrum == nil || v2.spectra <= before || !r2.e.StartedAt.After(r1.e.StartedAt) || !r2.e.EndedAt.After(r1.e.EndedAt) {
		t.Fatalf("the second: %+v, %v", r2.e, r2.err)
	}
	// Lost samples may be from before it joined, so it says nothing about them.
	if r2.e.Dropouts != nil {
		t.Errorf("the second lost samples %d times", *r2.e.Dropouts)
	}
	if !v1.reception.Heard || v2.reception.Heard || len(v2.pcm) == 0 {
		t.Errorf("98.5 heard: %v, 99.9 heard: %v", v1.reception.Heard, v2.reception.Heard)
	}
	if runs := ran(t, dir, listenTool); len(runs) != 1 {
		t.Errorf("the program ran %d times: %q", len(runs), runs)
	}
}

func TestTogether_OneIsCancelledAndTheOtherGoesOn(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	a := host(t, dir, nil)
	v1, some := nth(2)
	one, _ := liveAt(98_500_000, v1)
	ctx, cancel := context.WithCancel(context.Background())
	first := observe(ctx, a, one)
	until(t, some, first)
	v2, more := nth(2)
	two, _ := liveAt(98_500_000, v2)
	both, stop := context.WithCancel(context.Background())
	second := observe(both, a, two)
	until(t, more, second)
	cancel() // The one that started the program.
	if r := got(t, first); !errors.Is(r.err, context.Canceled) {
		t.Fatalf("the first: %v", r.err)
	}
	n := v1.spectra // Nothing comes after its end.
	time.Sleep(300 * time.Millisecond)
	if v1.spectra != n {
		t.Error("a cancelled broadcast went on")
	}
	select {
	case r := <-second:
		t.Fatalf("the second ended too: %v", r.err)
	default:
	}
	// The last one takes the program with it, and the next one starts anew.
	on := a.on
	stop()
	for closing := false; !closing; time.Sleep(time.Millisecond) {
		on.mu.Lock()
		closing = on.closing
		on.mu.Unlock()
	}
	v3, _ := nth(0)
	three, finish := liveAt(98_500_000, v3)
	close(finish)
	third := observe(context.Background(), a, three)
	if r := got(t, second); !errors.Is(r.err, context.Canceled) {
		t.Errorf("the second: %v", r.err)
	}
	if r := got(t, third); r.err != nil || r.e.Spectrum == nil {
		t.Errorf("the third: %v", r.err)
	}
	if runs := ran(t, dir, listenTool); len(runs) != 2 {
		t.Errorf("the program ran %d times", len(runs))
	}
}

func TestTogether_AFaultEndsAll(t *testing.T) {
	dir := install(t, fake{Info: "info-ok", InfoAfter: "info-none", Rx: "unplug"})
	a := host(t, dir, nil)
	one, _ := liveAt(98_500_000, &viewer{})
	two, _ := liveAt(99_900_000, &viewer{})
	first, second := observe(context.Background(), a, one), observe(context.Background(), a, two)
	for _, c := range []<-chan ended{first, second} {
		if f := wantFault(t, got(t, c).err, evidence.HardwareFault, evidence.ReasonUSBDisconnected); f.Alone {
			t.Error("it says that the radio goes on")
		}
	}
	if runs := ran(t, dir, listenTool); len(runs) != 1 {
		t.Errorf("the program ran %d times", len(runs))
	}
}

func TestTogether_ATimedOneBesideALiveOne(t *testing.T) {
	a := host(t, install(t, fake{Info: "info-ok"}), nil)
	v1, some := nth(2)
	one, finish := liveAt(98_500_000, v1)
	first := observe(context.Background(), a, one)
	until(t, some, first)
	timed := station(2)
	timed.CenterHz = 98_200_000
	if e, err := a.Observe(context.Background(), timed); err != nil || e.Spectrum == nil {
		t.Fatal(err)
	}
	if s := float64(len(timed.Stream.(*viewer).pcm)) / evidence.AudioRateHz; s < 2 || s > 2.1 {
		t.Errorf("%.2f s of sound, want 2", s)
	}
	close(finish)
	if r := got(t, first); r.err != nil || r.e.Dropouts == nil || *r.e.Dropouts != 2 {
		t.Errorf("%+v, %v", r.e, r.err) // It was there all the time.
	}
}

func TestTogether_OnAnRTLSDR(t *testing.T) {
	a, dir := rtl(t, fake{}, tunerUSB)
	v1, some := nth(3)
	one, finishOne := liveAt(98_500_000, v1)
	one.Serial = stick
	first := observe(context.Background(), a, one)
	until(t, some, first)
	v2, more := nth(8)
	two, finishTwo := liveAt(98_900_000, v2)
	two.Serial = stick
	second := observe(context.Background(), a, two)
	until(t, more, second)
	close(finishOne)
	r1 := got(t, first)
	close(finishTwo)
	r2 := got(t, second)
	for i, r := range []ended{r1, r2} {
		if r.err != nil || r.e.AppliedGains.TunerTenthsDB != 364 {
			t.Fatalf("%d: gains %+v, %v", i, r.e.AppliedGains, r.err)
		}
		if s := r.e.Spectrum; s.StartHz < 97_300_000 || s.StartHz+int64(float64(len(s.Data))*s.BinWidthHz) > 99_100_000 {
			t.Errorf("%d: the spectrum begins at %d with %d bins", i, s.StartHz, len(s.Data))
		}
	}
	if !v1.reception.Heard || len(ran(t, dir, tunerTool)) != 1 {
		t.Errorf("heard %v, %d runs", v1.reception.Heard, len(ran(t, dir, tunerTool)))
	}
}

func liveTV(program int, v *viewer) (receiver.Request, chan struct{}) {
	req, finish := channel25(5, program), make(chan struct{})
	req.Live, req.Finish, req.Stream, req.CenterHz = true, finish, v, 538_700_000
	return req, finish
}

func TestTogether_TwoProgramsOfAChannel(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	send(t, dir)
	a := host(t, dir, nil)
	v1, some := nth(8)
	one, finishOne := liveTV(3, v1)
	first := observe(context.Background(), a, one)
	until(t, some, first)
	v2, more := nth(8)
	two, finishTwo := liveTV(4, v2) // It is encrypted.
	second := observe(context.Background(), a, two)
	until(t, more, second)
	close(finishTwo)
	r2 := got(t, second)
	close(finishOne)
	r1 := got(t, first)
	if r1.err != nil || r2.err != nil {
		t.Fatal(r1.err, r2.err)
	}
	tv1, tv2 := v1.tv[len(v1.tv)-1], v2.tv[len(v2.tv)-1]
	if len(v1.video) < 2 || len(v2.video) != 0 || !tv1.Programs[0].Shown || tv2.Programs[0].Shown || tv2.Programs[1].Shown {
		t.Errorf("%d and %d pieces, %+v, %+v", len(v1.video), len(v2.video), tv1, tv2)
	}
	// Each counts from when it began.
	if !tv2.Received || tv2.Packets < 1000 || tv2.Packets >= tv1.Packets {
		t.Errorf("%d and %d packets", tv1.Packets, tv2.Packets)
	}
	if runs := ran(t, dir, listenTool); len(runs) != 1 {
		t.Errorf("the program ran %d times", len(runs))
	}
}

// The video of one can fail without the others.
func TestTogether_OneVideoFails(t *testing.T) {
	dir := install(t, fake{Info: "info-ok", Video: "crash"})
	send(t, dir)
	a := host(t, dir, nil)
	v1, some := nth(2)
	one, finish := liveTV(4, v1) // Encrypted, so it needs no video.
	first := observe(context.Background(), a, one)
	until(t, some, first)
	two, _ := liveTV(3, &viewer{})
	if f := wantFault(t, got(t, observe(context.Background(), a, two)).err, evidence.ReceiverUnavailable, evidence.ReasonAdapterError, videoTool); !f.Alone {
		t.Error("it blames the radio")
	}
	close(finish)
	if r := got(t, first); r.err != nil {
		t.Error(r.err)
	}
}

func TestTogether_NothingToWaitForWithoutTheProgram(t *testing.T) {
	dir := install(t, fake{})
	if err := os.Remove(filepath.Join(dir, tunerTool)); err != nil {
		t.Fatal(err)
	}
	req := station(1)
	req.Serial = stick
	_, err := computer(t, dir, tunerUSB).Open(radios.RTLSDR, stick).Observe(context.Background(), req)
	_ = wantFault(t, err, evidence.ReceiverUnavailable, evidence.ReasonToolMissing, tunerTool)
}

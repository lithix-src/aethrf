package hackrf

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/atsc"
	"github.com/lithix-src/aetherrf/internal/atsc/atsctest"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/mpegts/mpegtstest"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// onAirPair is what the pretend aetherrf-rx repeats at 20 million samples a second.
const onAirPair = "tv-pair.iq"

// content is some television, in which every packet of a program is the same.
func content(packets int) (ts []byte) {
	for len(ts) < packets*mpegtstest.Size {
		ts = append(ts, mpegtstest.Lists()...)
		for i := range 200 {
			ts = append(ts, mpegtstest.Content([]int{0x31, 0x31, 0x31, 0x34, 0x1fff}[i%5], byte(i%16))...)
		}
	}
	return ts
}

// watchAt is a live session on channel 25 or 26 with the radio tuned to centerHz.
func watchAt(hz, centerHz int64, v *viewer) (req receiver.Request, finish chan struct{}) {
	req, finish = channel25(5, 0), make(chan struct{})
	tv := *req.Profile.TV
	tv.FrequencyHz = hz
	req.Profile.TV, req.CenterHz, req.Live, req.Finish, req.Stream = &tv, centerHz, true, finish, v
	return req, finish
}

func (v *viewer) channel() evidence.Television {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.tv) == 0 {
		return evidence.Television{}
	}
	return v.tv[len(v.tv)-1]
}

// read waits until a channel is read, after so many packets.
func (v *viewer) read(t *testing.T, packets int, session <-chan ended) evidence.Television {
	t.Helper()
	for late := time.After(2 * time.Minute); ; {
		if tv := v.channel(); tv.Packets-tv.Damaged >= packets {
			return tv
		}
		select {
		case r := <-session:
			t.Fatalf("it ended too early: %v", r.err)
		case <-late:
			t.Fatalf("it was not read: %+v", v.channel())
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func TestTogether_TheRadioMovesForASecondChannel(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	pair := atsctest.Twice(atsctest.Way{SNR: 25}.Samples(atsctest.Symbols(content(312*15)), atsc.PairRateHz), atsc.PairRateHz)
	send(t, dir)
	if err := os.WriteFile(filepath.Join(dir, onAirPair), pair, 0o600); err != nil {
		t.Fatal(err)
	}
	a := host(t, dir, nil)
	v1, v2, v3 := &viewer{}, &viewer{}, &viewer{}
	joined := make(chan struct{})
	one, finishOne := watchAt(539_000_000, 538_700_000, v1)
	first := observe(context.Background(), a, one)
	before := v1.read(t, 1, first)
	if len(before.Gaps) != 0 {
		t.Fatalf("interrupted before anything happened: %+v", before.Gaps)
	}
	two, finishTwo := watchAt(545_000_000, 542_000_000, v2)
	second := observe(context.Background(), a, two)
	if tv := v2.read(t, 1, second); tv.Channel != 26 || len(tv.Gaps) != 0 {
		t.Errorf("the second channel: %+v", tv)
	}
	after := v1.read(t, before.Packets+1, first)
	for len(after.Gaps) == 0 { // What it read before the move can still come.
		after = v1.read(t, after.Packets+1, first)
	}
	if after.Channel != 25 || len(after.Gaps) != 1 || after.TooSlow {
		t.Errorf("the first channel: %+v", after)
	}
	// Someone else on a channel that is there joins without another move.
	three, finishThree := watchAt(539_000_000, 542_000_000, v3)
	v3.after = func(n int) {
		if n == 2 {
			close(joined)
		}
	}
	third := observe(context.Background(), a, three)
	until(t, joined, third)

	close(finishOne)
	if r := got(t, first); r.err != nil || r.e.Spectrum == nil || r.e.Spectrum.StartHz < 536_000_000 || r.e.HardwareSerial != serial {
		t.Errorf("the first ended with %+v, %v", r.e, r.err)
	}
	for n := v2.frames(); v2.frames() < n+3; time.Sleep(10 * time.Millisecond) { // The other channel goes on.
	}
	close(finishThree)
	close(finishTwo)
	for name, c := range map[string]<-chan ended{"second": second, "third": third} {
		if r := got(t, c); r.err != nil {
			t.Errorf("the %s: %v", name, r.err)
		}
	}
	if tv := v1.channel(); len(tv.Gaps) != 1 || !(tv.Gaps[0].To > tv.Gaps[0].From) {
		t.Errorf("the record of the first: %+v", tv)
	}
	runs := ran(t, dir, listenTool)
	if len(runs) != 2 || !strings.Contains(runs[0], "-f 538700000 -s 12000000 -b 7000000 -u tv") || !strings.Contains(runs[1], "-f 542000000 -s 20000000 -b 14000000 -u tv") {
		t.Errorf("the program ran %d times: %q", len(runs), runs)
	}
}

func TestTogether_NoMoveThatLosesAChannel(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	send(t, dir)
	a := host(t, dir, nil)
	v := &viewer{}
	one, finish := watchAt(539_000_000, 538_700_000, v)
	first := observe(context.Background(), a, one)
	v.read(t, 1, first)
	for _, wrong := range []struct{ hz, center int64 }{{551_000_000, 548_000_000}, {545_000_000, 548_000_000}, {545_000_000, 539_000_000}} {
		two, _ := watchAt(wrong.hz, wrong.center, &viewer{})
		if r := got(t, observe(context.Background(), a, two)); r.err == nil {
			t.Errorf("%+v was accepted", wrong)
		}
	}
	close(finish)
	if r := got(t, first); r.err != nil || len(v.channel().Gaps) != 0 || len(ran(t, dir, listenTool)) != 1 {
		t.Errorf("the first was touched: %v, %+v", r.err, v.channel())
	}
}

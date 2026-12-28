package hackrf

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/atsc/atsctest"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/fmp4"
	"github.com/lithix-src/aetherrf/internal/mpegts/mpegtstest"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/receiver/simulated/testcard"
)

// onAir is the file with the samples that the pretend aetherrf-rx repeats for television.
const onAir = "tv.iq"

// video behaves like ffmpeg: it makes a piece for every 2000 packets, and writes down whose
// packets it got.
func (f fake) video() int {
	card, packet, got := testcard.New(), make([]byte, mpegtstest.Size), map[string]bool{}
	for n := 0; ; n++ {
		if _, err := io.ReadFull(os.Stdin, packet); err != nil {
			break
		}
		got[fmt.Sprintf("%#x", int(packet[1]&0x1f)<<8|int(packet[2]))] = true
		if f.Video == "crash" && n == 10 {
			return 1
		}
		if n == 100 {
			_, _ = os.Stdout.Write(card.First)
		}
		if n%2000 == 1999 {
			_, _ = os.Stdout.Write(card.Next())
		}
	}
	var all []string
	for pid := range got {
		all = append(all, pid)
	}
	slices.Sort(all)
	_ = os.WriteFile(filepath.Join(f.Dir, "pids"), []byte(strings.Join(all, " ")), 0o600)
	return 0
}

// send puts a television station on the air.
func send(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, onAir), sent(), 0o600); err != nil {
		t.Fatal(err)
	}
}

// sent is a second of a television station whose second program is encrypted.
var sent = sync.OnceValue(func() []byte {
	var ts []byte
	for len(ts) < 14_000*mpegtstest.Size {
		ts = append(ts, mpegtstest.Lists()...)
		for i := range 200 {
			ts = append(ts, mpegtstest.Content([]int{0x31, 0x31, 0x31, 0x34, 0x1fff}[i%5], byte(i%16))...)
			if i%5 == 0 {
				ts = append(ts, mpegtstest.Content(0x41, 0x80)...)
			}
		}
	}
	return atsctest.Way{SNR: 25}.Samples(atsctest.Symbols(ts), 8e6)
})

func channel25(seconds, program int) receiver.Request {
	return receiver.Request{JobID: "job_1", Stream: &viewer{}, Profile: profile.Profile{
		ID: "watch", Class: profile.BroadcastTV, MaxDuration: time.Minute,
		TV: &profile.TV{FrequencyHz: 539_000_000, Program: program, Seconds: seconds, Gains: profile.Gains{LNAGainDB: 16, VGAGainDB: 20}},
	}}
}

func TestWatchTelevision(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	send(t, dir)
	a := host(t, dir, nil)
	if !slices.Contains(a.Classes(), profile.BroadcastTV) {
		t.Errorf("classes %v", a.Classes())
	}
	req := channel25(2, 0)
	e, err := a.Observe(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	want := "env=[TZ=UTC] args=-d " + serial + " -a 0 -p 0 -l 16 -g 20 -f 538700000 -s 8000000 -b 7000000 -u tv"
	if got := ran(t, dir, listenTool); len(got) != 1 || got[0] != want {
		t.Errorf("ran  %q\nwant %q", got, want)
	}
	want = "env=[TZ=UTC] args=" + strings.Join(videoArgs, " ")
	if got := ran(t, dir, videoTool); len(got) != 1 || got[0] != want {
		t.Errorf("ran  %q\nwant %q", got, want)
	}
	v := req.Stream.(*viewer)
	if len(v.video) < 3 || v.firsts != 1 || !bytes.Equal(v.video[0], testcard.New().First) {
		t.Errorf("%d pieces, %d of them first", len(v.video), v.firsts)
	}
	tv := v.tv[len(v.tv)-1]
	if tv.Channel != 25 || tv.FrequencyHz != 539_000_000 || !tv.Received || tv.SNRDB < 15 || tv.Packets < 8_000 || len(tv.Programs) != 2 {
		t.Fatalf("television %+v", tv)
	}
	if p := tv.Programs; p[0] != (evidence.TVProgram{Number: 3, Channel: "9.1", Name: "KQED-HD", Shown: true}) || p[1] != (evidence.TVProgram{Number: 4, Channel: "9.2", Name: "Kids", Encrypted: true}) {
		t.Errorf("programs %+v", tv.Programs)
	}
	if pids, _ := os.ReadFile(filepath.Join(dir, "pids")); string(pids) != "0x0 0x30 0x31 0x34" {
		t.Errorf("ffmpeg got packets of %s", pids)
	}
	if e.Dropouts == nil || e.Spectrum == nil || v.spectra < 15 {
		t.Errorf("evidence %+v, %d spectra", e, v.spectra)
	}
}

// An encrypted program is not given to anything.
func TestEncryptedTelevisionStaysClosed(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	send(t, dir)
	req := channel25(1, 4)
	if _, err := host(t, dir, nil).Observe(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	v := req.Stream.(*viewer)
	if len(v.video) != 0 || v.tv[len(v.tv)-1].Programs[1].Shown {
		t.Errorf("%d pieces, %+v", len(v.video), v.tv)
	}
	if pids, err := os.ReadFile(filepath.Join(dir, "pids")); err == nil && strings.Contains(string(pids), "0x41") {
		t.Errorf("ffmpeg got packets of %s", pids)
	}
}

// Without a signal there is a record that says so, and no program is started.
func TestWatchNothing(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	if err := os.WriteFile(filepath.Join(dir, onAir), make([]byte, 16_000_000), 0o600); err != nil {
		t.Fatal(err)
	}
	req := channel25(2, 0)
	e, err := host(t, dir, nil).Observe(context.Background(), req)
	v := req.Stream.(*viewer)
	if err != nil || e.Spectrum == nil || len(v.tv) == 0 || v.tv[0].Received || len(ran(t, dir, videoTool)) != 0 {
		t.Errorf("%v, %+v, %v", err, v.tv, ran(t, dir, videoTool))
	}
}

// If the program that makes the video fails, that is said, and the radio is not blamed for it.
func TestVideoToolFails(t *testing.T) {
	dir := install(t, fake{Info: "info-ok", Video: "crash"})
	send(t, dir)
	_, err := host(t, dir, nil).Observe(context.Background(), channel25(3, 0))
	_ = wantFault(t, err, evidence.ReceiverUnavailable, evidence.ReasonAdapterError, videoTool)
	if err := os.Remove(filepath.Join(dir, videoTool)); err != nil {
		t.Fatal(err)
	}
	a := host(t, dir, nil)
	if slices.Contains(a.Classes(), profile.BroadcastTV) || !slices.Contains(a.Classes(), profile.BroadcastAudio) {
		t.Errorf("classes %v", a.Classes())
	}
	_, err = a.Observe(context.Background(), channel25(1, 0))
	_ = wantFault(t, err, evidence.ReceiverUnavailable, "tool_missing", videoTool)
}

// The real program understands its arguments, also when the picture changes its size.
func TestTheRealVideoTool(t *testing.T) {
	path, err := exec.LookPath(videoTool)
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	made := func(size, rate, more string) []byte {
		args := append([]string{"-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=s=" + size + ":r=" + rate + ":d=2", "-f", "lavfi", "-i", "sine=d=2",
			"-c:v", "mpeg2video", "-b:v", "4M", "-c:a", "ac3", "-ac", "2"}, strings.Fields(more)...)
		out, err := exec.Command(path, append(args, "-f", "mpegts", "pipe:1")...).Output() //nolint:gosec // The arguments are above.
		if err != nil {
			t.Skip("this ffmpeg cannot make a test signal: ", err)
		}
		return out
	}
	v := &viewer{}
	c, err := convert(context.Background(), path, v.Video)
	if err != nil {
		t.Fatal(err)
	}
	for _, ts := range [][]byte{made("1920x1080", "30000/1001", "-flags +ildct+ilme"), made("704x480", "30000/1001", "-aspect 4:3 -output_ts_offset 2")} {
		if !c.write(ts) {
			t.Fatal("it stopped listening")
		}
	}
	c.end()
	if v.firsts != 1 || len(v.video) < 4 {
		t.Fatalf("%d pieces, %d of them first", len(v.video), v.firsts)
	}
	about, err := fmp4.Read(v.video[0])
	if _, to := about.Seconds(v.video[len(v.video)-1]); err != nil || about.Width != 1280 || about.Height != 720 || to < 3.5 || to > 4.6 {
		t.Errorf("%+v until %.1f s, %v", about, to, err)
	}
}

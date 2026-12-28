//go:build ffmpeg

package hackrf

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/fmp4"
)

// This file needs a complete ffmpeg on this computer: `task code:video`.

// The real program understands its arguments, also when the picture changes its size.
func TestTheRealVideoTool(t *testing.T) {
	path, err := exec.LookPath(videoTool)
	if err != nil {
		t.Fatal("this test needs ffmpeg: ", err)
	}
	made := func(size, rate, more string) []byte {
		args := append([]string{"-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=s=" + size + ":r=" + rate + ":d=2", "-f", "lavfi", "-i", "sine=d=2",
			"-c:v", "mpeg2video", "-b:v", "4M", "-c:a", "ac3", "-ac", "2"}, strings.Fields(more)...)
		out, err := exec.Command(path, append(args, "-f", "mpegts", "pipe:1")...).Output() //nolint:gosec // The arguments are above.
		if err != nil {
			t.Fatal("this ffmpeg cannot make a test signal: ", err)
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

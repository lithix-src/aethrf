package hackrf

import (
	"context"
	"io"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/fmp4"
)

// videoTool turns what television stations send into what browsers play. It gets packets on its
// standard input and gives a video on its standard output, and has nothing to do with a radio.
const videoTool = "ffmpeg"

// videoArgs has nothing from outside in it. The first line says what the program may read:
// only its standard input, and only the three formats of television. The picture always has the
// same size, because stations change theirs between programs, and a video cannot.
var videoArgs = []string{
	"-hide_banner", "-loglevel", "error", "-protocol_whitelist", "pipe", "-codec_whitelist", "mpeg2video,h264,ac3",
	"-probesize", "1000000", "-analyzeduration", "1000000", "-threads", "2", "-f", "mpegts", "-i", "pipe:0",
	"-map", "0:v:0", "-map", "0:a:0?",
	"-vf", "yadif=deint=interlaced,scale=w=iw*sar:h=ih,setsar=1,scale=1280:720:force_original_aspect_ratio=decrease:force_divisible_by=2,pad=1280:720:-1:-1,setsar=1",
	"-r", "30000/1001", "-c:v", "libx264", "-profile:v", "main", "-preset", "superfast", "-tune", "zerolatency",
	"-crf", "23", "-maxrate", "4M", "-bufsize", "8M", "-g", "30", "-pix_fmt", "yuv420p", "-threads", "2",
	"-af", "aresample=async=1000", "-c:a", "aac", "-ac", "2", "-ar", "48000", "-b:a", "128k",
	"-f", "mp4", "-movflags", "frag_keyframe+empty_moov+default_base_moof", "pipe:1",
}

// converter is one run of videoTool.
type converter struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	read   chan struct{} // Closed when it has nothing more to say.
	end    func()        // Lets it finish what it was given, once.
	pieces atomic.Int64
}

// convert starts the program. It ends with ctx, or with end. Each piece goes to video as it comes.
func convert(ctx context.Context, path string, video func(piece []byte, first bool)) (*converter, error) {
	c := &converter{cmd: exec.CommandContext(ctx, path, videoArgs...), read: make(chan struct{})}
	c.cmd.Env = []string{"TZ=UTC"}
	c.cmd.WaitDelay = lastWords
	stdout, err := c.cmd.StdoutPipe()
	if err == nil {
		c.stdin, err = c.cmd.StdinPipe()
	}
	if err == nil {
		err = c.cmd.Start()
	}
	if err != nil {
		return nil, unavailable(evidence.ReasonAdapterError, videoTool+" did not start: "+err.Error())
	}
	go func() {
		defer close(c.read)
		var split fmp4.Splitter
		buf := make([]byte, 64<<10)
		for {
			n, err := stdout.Read(buf)
			if broken := split.Push(buf[:n], func(p []byte) { video(p, c.pieces.Add(1) == 1) }); err != nil || broken != nil {
				_ = c.stdin.Close() // Whoever writes to it learns that nobody reads any more.
				_, _ = io.Copy(io.Discard, stdout)
				return
			}
		}
	}()
	c.end = sync.OnceFunc(func() {
		_ = c.stdin.Close()
		select {
		case <-c.read:
		case <-time.After(lastWords):
			_ = c.cmd.Process.Kill()
			<-c.read
		}
		_ = c.cmd.Wait() // What it made is what counts.
	})
	return c, nil
}

// write returns false if the program does not listen any more.
func (c *converter) write(ts []byte) bool {
	_, err := c.stdin.Write(ts)
	return err == nil
}

// worked reports that it made more than the start of a video.
func (c *converter) worked() bool { return c.pieces.Load() > 1 }

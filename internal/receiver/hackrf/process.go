package hackrf

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// stopGrace is how long a program may take to end after SIGTERM before it is killed. The
// station waits 5 s for the receiver as a whole.
const stopGrace = 2 * time.Second

// output is what a program said, apart from the data that was read as it came.
type output struct{ stderr string }

// run starts one program, passes its standard output to read, and waits for its end. The
// program is gone when run returns.
func run(ctx context.Context, path string, read func(io.Reader) error, args ...string) (output, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = []string{"TZ=UTC"} // hackrf_sweep prints local time without saying which.
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = stopGrace
	var stderr tail
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return output{}, err
	}
	if err := cmd.Start(); err != nil {
		return output{}, err
	}
	// Reading ends when the program does. A program that ignores SIGTERM is killed by Wait,
	// so Wait must not itself wait for the reader.
	unread := make(chan error, 1)
	go func() {
		err := read(stdout)
		if err != nil {
			cancel() // There is no point in going on.
		}
		unread <- err
	}()
	var readErr error
	select {
	case readErr = <-unread:
		err = cmd.Wait()
	case <-ctx.Done():
		err = cmd.Wait() // Closes stdout, which ends the reader.
		readErr = <-unread
	}
	out := output{stderr.String()}
	if readErr != nil {
		return out, fmt.Errorf("its output makes no sense: %w", readErr)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return out, fmt.Errorf("it ended with %w%s", exit, out.because())
	}
	return out, err
}

// tail keeps the last few kilobytes that are written to it.
type tail struct{ buf []byte }

const tailSize = 8 << 10

func (t *tail) Write(p []byte) (int, error) {
	t.buf = append(t.buf, p...)
	if extra := len(t.buf) - tailSize; extra > 0 {
		t.buf = append(t.buf[:0], t.buf[extra:]...)
	}
	return len(p), nil
}

func (t *tail) String() string { return string(t.buf) }

var (
	totalSweeps = regexp.MustCompile(`(?m)^Total sweeps: (\d+) in `)
	complaint   = regexp.MustCompile(`(?m)^.*(failed: |Couldn't transfer|is_streaming\(\) result: |argument error).*$`)
)

// sweeps returns how many sweeps the tool says it finished, or -1.
func (o output) sweeps() int {
	m := totalSweeps.FindStringSubmatch(o.stderr)
	if m == nil {
		return -1
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return -1
	}
	return n
}

// because returns the tool's own explanation, ready to append.
func (o output) because() string {
	if s := strings.TrimSpace(complaint.FindString(o.stderr)); s != "" {
		return " (" + s + ")"
	}
	return ""
}

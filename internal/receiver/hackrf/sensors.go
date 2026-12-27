package hackrf

import (
	"bufio"
	"context"
	"encoding/binary"
	"io"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/demod"
	"github.com/lithix-src/aetherrf/internal/devices"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// sensorTool turns samples of sensors and remotes into lines of JSON. It gets them on its
// standard input, never opens a radio itself, and cannot transmit.
const sensorTool = "rtl_433"

// lastWords is how long the program may take to finish what it was given.
const lastWords = 2 * time.Second

// sensors is a decoder that has the messages read by sensorTool. What that program prints
// holds codes of remotes, so it goes to internal/devices and nowhere else: it is neither
// logged nor part of an error.
type sensors struct {
	*devices.Decoder
	frame func(evidence.Spectrum)
	view  *demod.View
	band  *demod.Band
	rest  []byte // Bytes that do not fill a block yet.
	total int64
	out   []byte

	cmd   *exec.Cmd
	stdin io.WriteCloser
	read  chan struct{} // Closed when it has nothing more to say.
	end   func() error  // Ends the program once, and says whether it worked to the end.
}

// wideAbove is from where on sensors use more bandwidth than the narrow band has. Below it,
// rtl_433 reads more of its own test recordings at the lower rate.
const wideAbove = 800_000_000

// newSensors starts the program. It ends with ctx, or with close.
func newSensors(ctx context.Context, path string, req receiver.Request) (*sensors, error) {
	wide, rate := req.Profile.ISM.FrequencyHz > wideAbove, demod.NarrowRateHz
	if wide {
		rate = demod.WideRateHz
	}
	d := &sensors{
		Decoder: devices.New(time.Now, req.Registered, req.Pressed),
		frame:   req.Stream.Spectrum, view: demod.NewView(req.Profile.ISM.FrequencyHz), band: demod.NewBand(wide), read: make(chan struct{}),
		// Without -c 0 it would read a configuration file of the host.
		cmd: exec.CommandContext(ctx, path, "-c", "0", "-r", "cs16:-", "-s", strconv.Itoa(rate),
			"-F", "json", "-M", "level", "-M", "time:usec", "-C", "si"),
	}
	d.cmd.Env = []string{"TZ=UTC"}
	d.cmd.WaitDelay = lastWords
	stdout, err := d.cmd.StdoutPipe()
	if err == nil {
		d.stdin, err = d.cmd.StdinPipe()
	}
	if err == nil {
		err = d.cmd.Start()
	}
	if err != nil {
		return nil, unavailable(evidence.ReasonAdapterError, sensorTool+" did not start: "+err.Error())
	}
	go func() {
		defer close(d.read)
		lines := bufio.NewScanner(stdout)
		for lines.Scan() {
			d.Line(lines.Bytes())
		}
		_, _ = io.Copy(io.Discard, stdout) // After a line that is too long, so that it does not block.
	}()
	d.end = sync.OnceValue(d.finish)
	return d, nil
}

// finish lets the program read to the end of its input.
func (d *sensors) finish() error {
	_ = d.stdin.Close()
	select {
	case <-d.read:
	case <-time.After(lastWords):
		_ = d.cmd.Process.Kill()
		<-d.read
	}
	if err := d.cmd.Wait(); err != nil {
		return d.stopped()
	}
	return nil
}

func (*sensors) stopped() error {
	return unavailable(evidence.ReasonAdapterError, sensorTool+", which reads the messages, stopped by itself. The HackRF is not the cause.")
}

// Write takes any number of bytes.
func (d *sensors) Write(p []byte) (int, error) {
	const block = 2 * demod.RateHz / 100
	d.rest = append(d.rest, p...)
	at := 0
	for ; len(d.rest)-at >= block; at += block {
		if err := d.samples(d.rest[at : at+block]); err != nil {
			return 0, err
		}
	}
	d.rest = d.rest[:copy(d.rest, d.rest[at:])]
	return len(p), nil
}

func (d *sensors) samples(iq []byte) error {
	if s, ok := d.view.Add(iq); ok {
		d.frame(s)
	}
	d.total += int64(len(iq) / 2)
	i, q := d.band.Add(iq)
	d.out = d.out[:0]
	for k := range i {
		d.out = binary.LittleEndian.AppendUint16(d.out, signed(i[k]))
		d.out = binary.LittleEndian.AppendUint16(d.out, signed(q[k]))
	}
	if _, err := d.stdin.Write(d.out); err != nil {
		return d.stopped()
	}
	return nil
}

func signed(v float32) uint16 { return uint16(int16(max(-1, min(1, v)) * 32767)) } //nolint:gosec // The bits of a signed number.

// Flush reads what is left when nothing more comes.
func (d *sensors) Flush() { _ = d.end() }

// Seconds is how much was received.
func (d *sensors) Seconds() float64 { return float64(d.total) / demod.RateHz }

// Spectrum returns the mean over the whole session.
func (d *sensors) Spectrum() (*evidence.Summary, *evidence.Spectrum) { return d.view.Mean() }

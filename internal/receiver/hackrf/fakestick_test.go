package hackrf

import (
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/lithix-src/aetherrf/internal/adsb/adsbtest"
)

// stick behaves like aetherrf-rtl: with -r it scans, and with -f it sends samples of an FM station
// that plays one tone, or of two aircraft.
func (f fake) stick() int {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	if arg("-t") == "fd:3" {
		hello := make([]byte, 12)
		if _, err := io.ReadFull(os.NewFile(3, "link"), hello); err != nil || string(hello[:4]) != "RTL0" {
			fmt.Fprintln(os.Stderr, "network failed: no greeting")
			return 1
		}
	}
	switch f.Rx {
	case "denied":
		fmt.Fprintln(os.Stderr, "open failed: not allowed to ask a radio for its serial")
		return 1
	case "claimed":
		fmt.Fprintln(os.Stderr, "usb_claim_interface error -6\nrtlsdr_open() failed: -6")
		return 1
	case "far":
		fmt.Fprintln(os.Stderr, "Tuner gain: 364 tenths of a dB\nnetwork failed: "+f.Says)
		return 1
	case "deaf":
		fmt.Fprintln(os.Stderr, "[R82XX] PLL not locked!")
	}
	fmt.Fprintln(os.Stderr, "Tuner gain: 364 tenths of a dB")
	if slices.Contains(os.Args, "-r") {
		return f.passes(stop)
	}
	iq := fmStation()
	switch arg("-u") {
	case "adsb":
		iq = aircraft()
	case "iss":
		iq, _ = os.ReadFile(filepath.Join(f.Dir, onAir))
	}
	for part := range forever(iq) {
		select {
		case <-stop:
			fmt.Fprintln(os.Stderr, "Lost samples: unknown")
			return 0
		default:
			_, _ = os.Stdout.Write(part)
		}
	}
	return 1
}

func (f fake) passes(stop <-chan os.Signal) int {
	var low, high int64
	_, _ = fmt.Sscanf(arg("-r"), "%d:%d", &low, &high)
	n, _ := strconv.Atoi(arg("-n"))
	want := 1 << 30
	if slices.Contains(os.Args, "-N") {
		want, _ = strconv.Atoi(arg("-N"))
	}
	for pass := range want {
		for mhz := low; mhz < high; mhz += 2 {
			fmt.Printf("%s, %d, %d, %.2f, %d%s\n", time.Now().UTC().Format("2006-01-02, 15:04:05.000000"),
				mhz*1e6, (mhz+2)*1e6, 2.4e6/float64(n), n, strings.Repeat(", -60.00", n/12*10))
			if f.Rx == "unplug" && mhz > low+4 {
				time.Sleep(200 * time.Millisecond)
				fmt.Fprintln(os.Stderr, "rtlsdr_read_sync() failed: -5")
				return 1
			}
		}
		select {
		case <-stop:
			fmt.Fprintf(os.Stderr, "Total sweeps: %d in 1.00 seconds\n", pass+1)
			return 0
		default:
		}
	}
	fmt.Fprintf(os.Stderr, "Total sweeps: %d in 1.00 seconds\n", want)
	return 0
}

// fmStation is 1/100 s, in which everything turns a whole number of times.
func fmStation() []byte {
	const rate = 2_400_000
	iq, phase := make([]byte, 0, 1<<20), 0.0
	for n := range rate / 10 {
		iq = append(iq, byte(127.5+60*math.Cos(phase)), byte(127.5+60*math.Sin(phase)))
		phase += 2 * math.Pi * (300_000 + 50_000*math.Sin(2*math.Pi*1000*float64(n)/rate)) / rate
	}
	return iq
}

// aircraft are the samples of a HackRF, as an RTL-SDR on 1090 MHz would have received them: it is
// tuned 300 kHz higher, hears a part of the bandwidth and is slower.
func aircraft() []byte {
	var sent [][]byte
	for _, m := range []string{"8D4840D6202CC371C32CE0576098", "8D485020994409940838175B284F"} {
		raw, _ := hex.DecodeString(m)
		sent = append(sent, raw)
	}
	wide := adsbtest.IQ(slices.Repeat(sent, 5), 50, 2, rand.New(rand.NewPCG(1, 2)))
	const taps = 41 // A low-pass at 1.15 MHz for 8 MHz.
	var filter [taps]float64
	for k := range filter {
		x := float64(k - taps/2)
		filter[k] = 2 * 1.15 / 8
		if x != 0 {
			filter[k] = math.Sin(2*math.Pi*1.15/8*x) / (math.Pi * x)
		}
		filter[k] *= 0.54 - 0.46*math.Cos(2*math.Pi*float64(k)/(taps-1))
	}
	moved := make([]complex128, len(wide)/2)
	for n := range moved {
		sin, cos := math.Sincos(-2 * math.Pi * 300_000 * float64(n) / 8e6)
		moved[n] = complex(float64(int8(wide[2*n])), float64(int8(wide[2*n+1]))) * complex(cos, sin)
	}
	at := func(x float64) (sum complex128) {
		n := int(math.Round(x))
		for k, t := range filter {
			if i := n + k - taps/2; i >= 0 && i < len(moved) {
				sum += moved[i] * complex(t, 0)
			}
		}
		return sum
	}
	var out []byte
	for n := 0; float64(n)*8/2.4 < float64(len(moved)); n++ {
		v := at(float64(n) * 8 / 2.4)
		out = append(out, byte(math.Round(127.5+real(v))), byte(math.Round(127.5+imag(v))))
	}
	return out
}

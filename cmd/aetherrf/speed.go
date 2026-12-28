package main

import (
	"fmt"
	"io"
	"runtime"
	"time"

	"github.com/lithix-src/aetherrf/internal/atsc"
	"github.com/lithix-src/aetherrf/internal/atsc/atsctest"
)

// speed measures how fast this computer reads television. It makes up a channel, and uses no radio.
func speed(out io.Writer) error {
	_, _ = fmt.Fprintf(out, "Reading a made-up television channel with %d processors. This takes about 20 seconds.\n", runtime.GOMAXPROCS(0))
	symbols := atsctest.Symbols(atsctest.Packets(312 * 80))
	worst := 0.0
	for _, one := range []struct {
		name string
		snr  float64
	}{{"A clear signal", 25}, {"A weak signal", 15}} {
		took := reading(atsctest.Way{SNR: one.snr}.Samples(symbols, atsc.RateHz))
		worst = max(worst, took)
		_, _ = fmt.Fprintf(out, "%-15s %.2f s for each second of television\n", one.name, took)
	}
	said := "This computer reads television with room to spare."
	switch {
	case worst > 0.95:
		said = "This computer is too slow for television. The picture would stop again and again."
	case worst > 0.7:
		said = "This computer can just read television. Other work at the same time may make the picture stop."
	}
	_, err := fmt.Fprintln(out, said+"\nMaking the picture comes on top of that, on other processors: about 0.6 of one.")
	return err
}

// reading returns how long a second takes, once the station is found.
func reading(iq []byte) float64 {
	const piece, search = 2 * atsc.RateHz / 100, 40
	d := atsc.New(atsc.RateHz, 300e3)
	var packets []byte
	var from time.Time
	n := 0
	for ; len(iq) >= piece; iq = iq[piece:] {
		if n++; n == search {
			from = time.Now()
		}
		packets = d.Push(iq[:piece], packets[:0])
	}
	return time.Since(from).Seconds() / (float64(n-search+1) / 100)
}

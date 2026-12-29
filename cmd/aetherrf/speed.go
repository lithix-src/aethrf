package main

import (
	"fmt"
	"io"
	"runtime"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/atsc"
	"github.com/lithix-src/aetherrf/internal/atsc/atsctest"
)

// speed measures how fast this computer reads television, one channel and two side by side. It makes
// up the channels, and uses no radio.
func speed(out io.Writer) error {
	_, _ = fmt.Fprintf(out, "Reading a made-up television channel with %d processors. This takes about a minute.\n", runtime.GOMAXPROCS(0))
	symbols := atsctest.Symbols(atsctest.Packets(312 * 80))
	say := func(name string, took float64) {
		_, _ = fmt.Fprintf(out, "%-32s %.2f s for each second of television\n", name, took)
	}
	weak := atsctest.Way{SNR: 15}
	clear := reading(atsctest.Way{SNR: 25}.Samples(symbols, atsc.RateHz), atsc.RateHz, 1)
	say("A clear signal", clear)
	one := reading(weak.Samples(symbols, atsc.RateHz), atsc.RateHz, 1)
	say("A weak signal", one)
	two := reading(weak.Samples(symbols, atsc.PairRateHz), atsc.PairRateHz, 2)
	say("Two channels at once, both weak", two)
	_, err := fmt.Fprintln(out, verdict(max(clear, one), two)+"\nMaking a picture comes on top of that, on other processors: about 0.6 of one for each.")
	return err
}

// The time for a second above which the picture stops again and again, and above which it may.
const (
	tooSlow = 0.95
	tight   = 0.7
)

func verdict(one, two float64) string {
	switch {
	case one > tooSlow:
		return "This computer is too slow for television. The picture would stop again and again."
	case two > tooSlow:
		return "This computer can read one television channel, but not two at once."
	case one > tight:
		return "This computer can just read television. Other work at the same time may make the picture stop."
	case two > tight:
		return "This computer reads one television channel with room to spare. Two at once just work, and other work may make them stop."
	}
	return "This computer reads television with room to spare, also two channels at once."
}

// reading returns how long a second takes if so many channels are read at the same time, once the stations are found.
func reading(iq []byte, rate, channels int) float64 {
	const search = 40
	took := make([]float64, channels)
	var all sync.WaitGroup
	for c := range took {
		all.Go(func() {
			d, piece := atsc.New(float64(rate), 300e3), 2*rate/100
			var packets []byte
			var from time.Time
			n := 0
			for rest := iq; len(rest) >= piece; rest = rest[piece:] {
				if n++; n == search {
					from = time.Now()
				}
				packets = d.Push(rest[:piece], packets[:0])
			}
			took[c] = time.Since(from).Seconds() / (float64(n-search+1) / 100)
		})
	}
	all.Wait()
	worst := 0.0
	for _, t := range took {
		worst = max(worst, t)
	}
	return worst
}

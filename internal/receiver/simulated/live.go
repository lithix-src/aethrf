package simulated

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

const (
	frame = 200 * time.Millisecond
	// What the live spectrum around a station looks like with a real receiver.
	aroundHz  = 5_000_000
	liveBinHz = 7812.5
	weatherHz = 162_550_000
)

// sweepOn invents spectra until it is told to finish.
func (r *Receiver) sweepOn(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
	s := req.Profile.Sweep
	plan := spectrum.PlanSweep(*s)
	return r.stream(ctx, req, s.StartHz, plan.BinWidthHz, plan.Bins, nil)
}

// listen invents a station: a tune if its channel is on the air, or else static.
func (r *Receiver) listen(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
	hz := req.Profile.Audio.FrequencyHz
	// The invented carriers sit in the middle of channels, on odd tenths of a MHz.
	_, on := carrier(math.Floor(float64(hz) / channelHz))
	noise := rand.New(rand.NewPCG(uint64(hz), 2))
	next := 0
	e, err := r.stream(ctx, req, hz-aroundHz/2, liveBinHz, aroundHz/liveBinHz, func() {
		pcm := make([]int16, evidence.AudioRateHz*frame/time.Second)
		for i := range pcm {
			if on {
				pcm[i] = tune(next)
			} else {
				pcm[i] = int16(3000 * noise.NormFloat64())
			}
			next++
		}
		req.Stream.Audio(pcm)
		if next%evidence.AudioRateHz == 0 {
			heard := evidence.Reception{Heard: on, StereoPilot: on, SNRDB: -3}
			if on {
				heard.SNRDB = 32
			}
			req.Stream.Reception(heard)
			if bands.At(hz).Type == bands.FMBroadcast {
				req.Stream.Said(says(on, next/evidence.AudioRateHz))
			} else {
				req.Stream.Alerts(warns(on, next/evidence.AudioRateHz, r.now()))
			}
		}
	})
	e.Sweeps, e.Dropouts = 0, new(int)
	return e, err
}

// says is what an invented station sends as text, a new song every ten seconds.
func says(on bool, second int) evidence.Said {
	if !on {
		return evidence.Said{}
	}
	title := []string{"Slow Scale", "Slower Scale", "The Same Scale Again"}[second/10%3]
	return evidence.Said{
		Groups: 11 * second, Name: "MADE UP", ProgramType: "Classical",
		Text: title + " - The Simulator", Title: title, Artist: "The Simulator",
	}
}

// warns is the test that an invented weather station sends after five seconds, and never a
// warning, so that nobody is frightened.
func warns(on bool, second int, now time.Time) []evidence.HeardAlert {
	if !on || second != 5 {
		return nil
	}
	now = now.UTC()
	header := fmt.Sprintf("ZCZC-WXR-DMO-000000+0015-%03d%s-MADE UP -", now.YearDay(), now.Format("1504"))
	return []evidence.HeardAlert{{Number: 1, Header: header, Copies: 3, Confirmed: true, Ended: true}}
}

// tune is a slow scale of soft notes, half a second each.
func tune(n int) int16 {
	const note = evidence.AudioRateHz / 2
	steps := []float64{0, 4, 7, 12, 7, 4, 2, 5, 9, 14, 9, 5}
	hz := 262 * math.Pow(2, steps[n/note%len(steps)]/12)
	at := float64(n%note) / note
	return int16(9000 * math.Sin(math.Pi*at) * math.Sin(2*math.Pi*hz*float64(n)/evidence.AudioRateHz))
}

// stream makes a spectrum every frame, and calls also with each. It ends when it is told to,
// or for a timed observation when that is long enough.
func (r *Receiver) stream(ctx context.Context, req receiver.Request, startHz int64, width float64, bins int, also func()) (evidence.Evidence, error) {
	start, gains := r.now(), req.Profile.Gains()
	noise := rand.New(rand.NewPCG(uint64(start.UnixNano()), 0))
	all := spectrum.NewBins(startHz, width, bins)
	every := time.NewTicker(frame)
	defer every.Stop()
	n := 0
	for done := false; !done; {
		select {
		case <-ctx.Done():
			return evidence.Evidence{}, ctx.Err()
		case <-req.Finish:
			done = n > 0
			if done {
				continue
			}
			<-every.C // Finished at once. One frame is the least there can be.
		case <-every.C:
		}
		one, at := spectrum.NewBins(startHz, width, bins), r.now()
		for i := range bins {
			db := level(float64(startHz)+(float64(i)+0.5)*width, width, at, gains, noise)
			one.Add(i, db)
			all.Add(i, db)
		}
		_, packed := one.Pack()
		req.Stream.Spectrum(*packed)
		if also != nil {
			also()
		}
		n++
		if seconds := req.Profile.Seconds(); seconds > 0 && !req.Live {
			done = time.Duration(n)*frame >= time.Duration(seconds)*time.Second
		}
	}
	summary, packed := all.Pack()
	return evidence.Evidence{
		Mode: evidence.ModeSimulation, HardwareSerial: cmp.Or(req.Serial, Serial), AppliedGains: gains, Sweeps: n,
		StartedAt: start, EndedAt: r.now(), Summary: summary, Spectrum: packed,
	}, nil
}

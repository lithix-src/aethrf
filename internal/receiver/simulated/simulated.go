// Package simulated invents plausible spectra, sound, aircraft, ships, sensors and remotes, so that the
// station and its UI can be tried without a radio. Everything it returns says that it is simulated, and the journal of a
// live station refuses it.
package simulated

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

// Serial takes the place of the hardware serial of the first radio.
const Serial = "simulated"

// Receiver implements receiver.Receiver.
type Receiver struct{ now func() time.Time }

// New returns a simulated receiver that reads the time from now.
func New(now func() time.Time) *Receiver { return &Receiver{now} }

// Mode implements receiver.Receiver.
func (r *Receiver) Mode() evidence.Mode { return evidence.ModeSimulation }

// Classes implements receiver.Receiver.
func (r *Receiver) Classes() []profile.Class {
	return []profile.Class{profile.SpectrumSweep, profile.BroadcastAudio, profile.BroadcastTV, profile.ISSPictures, profile.AviationADSB, profile.MaritimeAIS, profile.ISMSensors}
}

// Observe implements receiver.Receiver. It takes about as long as a HackRF would.
func (r *Receiver) Observe(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
	s := req.Profile.Sweep
	switch {
	case req.Profile.Audio != nil:
		return r.listen(ctx, req)
	case req.Profile.TV != nil:
		return r.watch(ctx, req)
	case req.Profile.SSTV != nil:
		return r.lookForPictures(ctx, req)
	case req.Profile.ISM != nil:
		return r.readDevices(ctx, req)
	case req.Profile.Reading() != nil:
		return r.read(ctx, req)
	case s != nil && req.Live:
		return r.sweepOn(ctx, req)
	case s == nil:
		return evidence.Evidence{}, fmt.Errorf("profile %s has no sweep", req.Profile.ID)
	}
	start := r.now()
	plan := spectrum.PlanSweep(*s)
	bins := spectrum.NewBins(s.StartHz, plan.BinWidthHz, plan.Bins)
	noise := rand.New(rand.NewPCG(uint64(start.UnixNano()), 0))
	for n := range s.Sweeps {
		select {
		case <-ctx.Done():
			return evidence.Evidence{}, ctx.Err()
		case <-time.After(plan.Duration / time.Duration(s.Sweeps)):
		}
		for i := range plan.Bins {
			bins.Add(i, level(float64(s.StartHz)+(float64(i)+0.5)*plan.BinWidthHz, plan.BinWidthHz, start, s.Gains, noise))
		}
		if req.Progress != nil {
			req.Progress(n + 1)
		}
	}
	summary, packed := bins.Pack()
	return evidence.Evidence{
		Mode: evidence.ModeSimulation, HardwareSerial: cmp.Or(req.Serial, Serial), AppliedGains: s.Gains,
		StartedAt: start, EndedAt: r.now(), Summary: summary, Spectrum: packed,
	}, nil
}

// channelHz is how far apart the invented carriers can be.
const channelHz = 200_000

// carrier says whether a channel is on the air. The same channel always gets the same
// numbers.
// Weather radio is always on the air.
func carrier(channel float64) (fixed *rand.Rand, on bool) {
	fixed = rand.New(rand.NewPCG(uint64(channel), 1))
	on = fixed.IntN(6) == 0
	return fixed, on || channel == math.Floor(weatherHz/channelHz)
}

// level invents the power of one bin: noise, and carriers that keep their place and drift
// slowly in strength. About one channel in six has one.
func level(hz, width float64, at time.Time, g profile.Gains, noise *rand.Rand) float64 {
	gain := float64(g.LNAGainDB-profile.DefaultLNAGainDB+g.VGAGainDB-profile.DefaultVGAGainDB) * 0.9
	if g.AmpEnabled {
		gain += 11
	}
	power := math.Pow(10, (-72+10*math.Log10(width/100_000)+2.5*noise.NormFloat64())/10)
	// Three of the channels that show a test card can also be seen: a block fills most of the 6 MHz.
	if c, ok := bands.TelevisionAt(int64(hz)); ok && slices.Contains([]int{15, 25, 33}, c.Number) && math.Abs(hz-float64(c.MiddleHz)) < 2_700_000 {
		power += math.Pow(10, (-42-float64(c.Number)/5+10*math.Log10(width/100_000)+noise.NormFloat64())/10)
	}
	channel := math.Floor(hz / channelHz)
	if fixed, on := carrier(channel); on {
		strength := -62 + 34*fixed.Float64()
		period := 1800 + 7200*fixed.Float64()
		strength += 4 * math.Sin(2*math.Pi*float64(at.Unix())/period)
		off := (hz - (channel+0.5)*channelHz) / 45_000
		power += math.Pow(10, (strength-4.3*off*off+noise.NormFloat64())/10)
	}
	return 10*math.Log10(power) + gain
}

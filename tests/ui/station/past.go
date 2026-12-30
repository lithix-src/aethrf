package main

import (
	"context"
	"errors"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const floor, offset, scale = -74.0, -110.0, 0.5

// carrier is a made-up transmitter. It is on from its first hour before now.
type carrier struct{ mhz, width, db, sinceHours float64 }

var signals = []carrier{
	{88.5, 0.10, -52, 99}, {90.3, 0.09, -58, 99}, {92.5, 0.10, -44, 99}, {94.9, 0.12, -34, 99}, {96.5, 0.09, -55, 99},
	{98.5, 0.10, -43, 6}, {100.7, 0.10, -48, 99}, {103.7, 0.12, -40, 99}, {106.1, 0.10, -56, 99}, {107.7, 0.10, -50, 99},
	{433.9, 0.12, -57, 99}, {434.4, 0.06, -63, 99},
}

// channels are the middles of the television channels on the air, 15, 25 and 33, in MHz.
var channels []float64

// jumping lets one carrier fall for two hours, three times, and once for two sweeps.
var jumping bool

func fallen(s carrier, age time.Duration) float64 {
	h := age.Hours()
	if jumping && s.mhz == 94.9 && (h > 1.5 && h < 3 || h > 11 && h < 13 || h > 16 && h < 18 || h > 20 && h < 20.15) {
		return 25
	}
	return 0
}

// measure makes up one sweep for a moment that lies age before now.
func measure(mode evidence.Mode, sw profile.Sweep, at time.Time, age, took time.Duration) evidence.Evidence {
	rng := rand.New(rand.NewPCG(uint64(at.UnixNano()), 7)) //nolint:gosec // Test data.
	data := make([]byte, (sw.StopHz-sw.StartHz)/sw.BinWidthHz)
	levels := make([]float64, len(data))
	gain := float64(sw.Gains.LNAGainDB-16+sw.Gains.VGAGainDB-20) * 0.6
	for i := range data {
		mhz := (float64(sw.StartHz) + (float64(i)+0.5)*float64(sw.BinWidthHz)) / 1e6
		db := floor + rng.NormFloat64()*1.4
		for _, s := range signals {
			if age.Hours() <= s.sinceHours {
				off := (mhz - s.mhz) / s.width
				db = max(db, s.db-fallen(s, age)-6*off*off+rng.NormFloat64())
			}
		}
		for i, middle := range channels {
			if math.Abs(mhz-middle) < 2.7 {
				db = max(db, -50-4*float64(i)+rng.NormFloat64())
			}
		}
		code := min(254, max(0, math.Round((db+gain-offset)/scale)))
		data[i], levels[i] = byte(code), offset+scale*code
	}
	peak := 0
	for i := range levels {
		if levels[i] > levels[peak] {
			peak = i
		}
	}
	sorted := slices.Sorted(slices.Values(levels))
	return evidence.Evidence{
		Mode: mode, HardwareSerial: testkit.Serial, StartedAt: at, EndedAt: at.Add(took), AppliedGains: sw.Gains,
		Summary: &evidence.Summary{
			PeakDB: levels[peak], PeakHz: sw.StartHz + int64((float64(peak)+0.5)*float64(sw.BinWidthHz)), MedianDB: sorted[len(sorted)/2],
		},
		Spectrum: &evidence.Spectrum{StartHz: sw.StartHz, BinWidthHz: float64(sw.BinWidthHz), OffsetDB: offset, ScaleDB: scale, Data: data},
	}
}

// house is what is heard around a house, and owner what an owner does who registers a remote.
func house(second int) []string {
	return map[int][]string{1: {testkit.Thermometer}, 2: {testkit.GateRemote}, 3: {testkit.CarKey}, 4: {testkit.Stranger}, 5: {testkit.Stranger}}[second]
}

func owner(second int) []string {
	if second == 2 || second == 4 || second == 6 {
		return []string{testkit.GateRemote}
	}
	return nil
}

func heal(rx *testkit.Receiver, took time.Duration) {
	rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
		if d := req.Profile.ADSB; d != nil {
			req.Profile.ADSB = &profile.Decode{Seconds: 1, Gains: d.Gains} // Nobody waits longer in a test.
			return rx.Healthy(ctx, req)
		}
		if d := req.Profile.AIS; d != nil {
			req.Profile.AIS = &profile.Decode{Seconds: 1, Gains: d.Gains}
			return rx.Healthy(ctx, req)
		}
		if d := req.Profile.ISM; d != nil {
			req.Profile.ISM = &profile.Decode{FrequencyHz: d.FrequencyHz, Seconds: 5, Gains: d.Gains}
			if req.Pressed == nil {
				rx.Hears(house)
			} else {
				rx.Hears(owner)
			}
			return rx.Healthy(ctx, req)
		}
		if req.Profile.SSTV != nil && !req.Live {
			return minutes(rx.AsMode, req, took), nil
		}
		if req.Profile.TV != nil || req.Profile.SSTV != nil {
			return rx.Healthy(ctx, req)
		}
		if req.Live || req.Profile.Audio != nil {
			return stream(ctx, rx.AsMode, req)
		}
		at := time.Now()
		select {
		case <-ctx.Done():
			return evidence.Evidence{}, ctx.Err()
		case <-time.After(took):
		}
		return measure(rx.AsMode, *req.Profile.Sweep, at, 0, time.Since(at)), nil
	})
}

// seed writes the last 24 hours: an unplugged radio from 9 to 8 hours ago, and a power cut
// from 5 to 4 hours ago.
func seed(cfg config.Config) (err error) {
	ctx, now := context.Background(), time.Now().Round(0)
	var j *journal.Journal
	open := func(at time.Time) error {
		if j, err = journal.Open(ctx, cfg.DataDir, cfg.Mode); err != nil {
			return err
		}
		if _, err = j.Begin(ctx, at, "test"); err != nil {
			return err
		}
		_, err = j.SyncDuties(ctx, at, cfg.Duties)
		return err
	}
	const step = 5 * time.Minute
	begin := now.Add(-24 * time.Hour)
	if err := open(begin); err != nil {
		return err
	}
	for i, at := 0, begin; at.Before(now.Add(-time.Minute)); i, at = i+1, at.Add(step) {
		age := now.Sub(at)
		if age <= 5*time.Hour && age > 4*time.Hour {
			continue
		}
		if age <= 4*time.Hour && age > 4*time.Hour-step {
			if err := errors.Join(j.Close(), open(at)); err != nil {
				return err
			}
		}
		for k, d := range cfg.Duties {
			if i%int(d.Cadence/step) != 0 {
				continue
			}
			start := at.Add(time.Duration(k) * 10 * time.Second)
			p := cfg.Profiles[k]
			job, err := j.StartJob(ctx, start, journal.Slot{Duty: d, ScheduledFor: at, Next: at.Add(d.Cadence)})
			if err != nil {
				return err
			}
			end := start.Add(3 * time.Second)
			if age <= 9*time.Hour && age > 8*time.Hour {
				err = j.Fail(ctx, end, start, job, false, &evidence.Fault{
					Kind: evidence.HardwareFault, Reason: evidence.ReasonUSBDisconnected, Detail: "scripted",
				})
			} else {
				err = j.Record(ctx, end, cfg.StationID, job, d.ID, p, evidence.ProfileDefault, measure(cfg.Mode, *p.Sweep, start, age, 3*time.Second))
			}
			if err != nil {
				return err
			}
		}
	}
	return errors.Join(j.End(ctx, now), j.Close())
}

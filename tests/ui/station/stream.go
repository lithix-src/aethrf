package main

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/receiver/simulated"
)

const (
	frame    = 200 * time.Millisecond
	aroundHz = 5_000_000
)

// stream makes up a live view: a spectrum five times a second, and a tone while listening.
func stream(ctx context.Context, mode evidence.Mode, req receiver.Request) (evidence.Evidence, error) {
	start, sw := time.Now(), profile.Sweep{Gains: req.Profile.Gains()}
	audio := req.Profile.Audio
	if audio != nil {
		sw.StartHz, sw.StopHz, sw.BinWidthHz = audio.FrequencyHz-aroundHz/2, audio.FrequencyHz+aroundHz/2, 20_000
	} else {
		sw = *req.Profile.Sweep
	}
	every := time.NewTicker(frame)
	defer every.Stop()
	for n := 1; ; n++ {
		select {
		case <-ctx.Done():
			return evidence.Evidence{}, ctx.Err()
		case <-every.C:
		}
		out := measure(mode, sw, time.Now(), 0, frame)
		req.Stream.Spectrum(*out.Spectrum)
		if audio != nil {
			pcm := make([]int16, evidence.AudioRateHz/5)
			for i := range pcm {
				pcm[i] = int16(6000 * math.Sin(2*math.Pi*440*float64(i)/evidence.AudioRateHz))
			}
			req.Stream.Audio(pcm)
			if n%3 == 0 {
				req.Stream.Reception(evidence.Reception{Heard: true, SNRDB: 31, StereoPilot: true})
				if audio.FrequencyHz > 162_000_000 {
					req.Stream.Alerts(warn(audio.FrequencyHz, n))
				} else {
					req.Stream.Said(evidence.Said{
						Groups: 7 * n, ProgramID: "1CF5", CallSign: "KEXP", Name: "KEXP-FM", ProgramType: "Public",
						Text: "Blue Train - John Coltrane", Title: "Blue Train", Artist: "John Coltrane",
					})
				}
			}
			out.Dropouts = new(int)
		} else {
			out.Sweeps = n
		}
		done := !req.Live && time.Duration(n)*frame >= time.Duration(audio.Seconds)*time.Second
		select {
		case <-req.Finish:
			done = true
		default:
		}
		if done {
			out.StartedAt, out.EndedAt = start, time.Now()
			return out, nil
		}
	}
}

// warn is a weekly test on every channel of weather radio but 162.55 MHz, which says nothing, and
// then a warning on 162.4.
func warn(hz int64, n int) []evidence.HeardAlert {
	at := time.Now().UTC()
	header := func(event string) string {
		return fmt.Sprintf("ZCZC-WXR-%s-006037-006111+0045-%03d%s-KLOX/NWS-", event, at.YearDay(), at.Format("1504"))
	}
	switch {
	case hz == 162_550_000:
	case n == 3:
		return []evidence.HeardAlert{{Number: 1, Header: header("RWT"), Copies: 3, Confirmed: true, Ended: true}}
	case n == 6 && hz == 162_400_000:
		return []evidence.HeardAlert{{Number: 2, Header: header("SVR"), Copies: 1}}
	case n == 24 && hz == 162_400_000:
		return []evidence.HeardAlert{{Number: 2, Header: header("SVR"), Copies: 3, Confirmed: true}}
	}
	return nil
}

// minutes looks for pictures of the space station for the whole time that was asked for, in
// `took`.
func minutes(mode evidence.Mode, req receiver.Request, took time.Duration) evidence.Evidence {
	start, look := time.Now(), req.Profile.SSTV
	space := simulated.NewSpace(time.Now)
	for range look.Seconds {
		space.Second(req.Stream, look.FrequencyHz)
	}
	space.End(req.Stream)
	time.Sleep(took)
	out := measure(mode, profile.Sweep{StartHz: look.FrequencyHz - aroundHz/2, StopHz: look.FrequencyHz + aroundHz/2, BinWidthHz: 20_000, Gains: look.Gains}, start, 0, time.Since(start))
	out.Sweeps, out.Dropouts = 0, new(int)
	return out
}

package scenario

import (
	"encoding/binary"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver/simulated"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

func tune(hz int64, seconds int) testkit.Scan {
	return testkit.Scan{ProfileID: "listen", StartWithin: 60, Tune: &profile.Tune{FrequencyHz: hz, Seconds: seconds}}
}

func radio(w *testkit.World) {
	w.Cfg.Duties = nil
	w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.Radio("listen"))
}

// L. Someone records a public broadcast and plays it back later.
func TestL_RecordedBroadcastCanBePlayed(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Start()
		defer w.Stop()
		j := w.Owner().Submit("listen-01", tune(94_900_000, 10))
		w.Sleep(15 * time.Second)
		if j = w.Owner().Job(j.ID); j.State != "succeeded" {
			t.Fatalf("job %+v", j)
		}
		calls := len(w.Rx.Calls())
		o := testkit.Get[testkit.Record](w, "/v1/observations/"+j.ObservationID, nil)
		if len(o.Recordings) != 1 || !o.Playback.Available || o.Capture != "scan" || o.ConfigSource != "profile_default" {
			t.Fatalf("observation %+v", o)
		}
		r := o.Recordings[0]
		if r.Hz != 94_900_000 || r.Seconds != 10 || !r.Heard || !r.Pilot || r.State != "available" {
			t.Errorf("recording %+v", r)
		}
		if !strings.Contains(o.Description, "94.9 MHz") || strings.Join(o.Holds, " ") != "spectrum audio" {
			t.Errorf("it holds %v and says %q", o.Holds, o.Description)
		}
		found := false
		for _, s := range o.Signals {
			found = found || s.Type == "fm_broadcast" && s.Basis == "received"
		}
		if !found {
			t.Errorf("signals %+v do not say that the station itself was received", o.Signals)
		}
		code, wav := w.Owner().Call("GET", "/v1/recordings/"+r.ID+"/audio", "", nil)
		if code != 200 || len(wav) != 44+10*evidence.AudioRateHz*2 || string(wav[:4]) != "RIFF" || string(wav[8:16]) != "WAVEfmt " {
			t.Fatalf("got %d and %d bytes", code, len(wav))
		}
		if rate, v := binary.LittleEndian.Uint32(wav[24:]), binary.LittleEndian.Uint16(wav[len(wav)-2:]); rate != evidence.AudioRateHz || v != 1000 {
			t.Errorf("sample rate %d, last sample %d", rate, v)
		}
		// Reviewing never uses the receiver.
		if n := len(w.Rx.Calls()); n != calls {
			t.Errorf("reading a record made %d receiver calls", n-calls)
		}
		w.Owner().Refused(404, "not_found", "GET", "/v1/recordings/rec_unknown/audio", "", nil)
	})
}

// Only what is broadcast to the public can become sound, whoever asks and however.
func TestL_NothingPrivateCanBeHeard(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Cfg.Policy.AllowManualOverrides = true
		w.Start()
		defer w.Stop()
		for _, hz := range []int64{121_500_000, 156_800_000, 162_000_000, 162_575_000, 94_950_000, 108_000_000, 87_400_000, 460_000_000} {
			w.Owner().Refused(400, "invalid_parameter", "POST", "/v1/jobs", "listen-01", tune(hz, 0))
			body := map[string]any{"title": "x", "class": "broadcast_audio", "max_duration_seconds": 60, "broadcast_audio": map[string]any{
				"frequency_hz": hz, "seconds": 10, "gains": profile.Gains{LNAGainDB: 16, VGAGainDB: 20}}}
			w.Owner().Refused(400, "invalid_parameter", "PUT", "/v1/admin/profiles/sneaky", "", body)
		}
		bad := map[string]testkit.Scan{
			"longer than the profile": tune(94_900_000, 31),
			"too short":               tune(94_900_000, 4),
			"live with a length":      {ProfileID: "listen", StartWithin: 1, Live: true, Tune: &profile.Tune{FrequencyHz: 94_900_000, Seconds: 10}},
			"tuning a sweep":          {ProfileID: "fm_baseline", StartWithin: 1, Tune: &profile.Tune{FrequencyHz: 94_900_000}},
			"bins for sound":          {ProfileID: "listen", StartWithin: 1, BinWidthHz: 100_000},
		}
		for name, s := range bad {
			t.Log(name)
			w.Owner().Refused(400, "invalid_parameter", "POST", "/v1/jobs", "listen-01", s)
		}
		if n := len(w.Rx.Calls()); n != 0 {
			t.Errorf("%d receiver calls", n)
		}
	})
}

func TestL_ListeningRecipeCanBeAdded(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		body := map[string]any{"title": "Listen", "class": "broadcast_audio", "max_duration_seconds": 60, "broadcast_audio": map[string]any{
			"frequency_hz": 162_550_000, "seconds": 20, "gains": profile.Gains{LNAGainDB: 16, VGAGainDB: 20}}}
		for range 2 {
			testkit.Want[any](w.Owner(), 200, "PUT", "/v1/admin/profiles/listen", "", body)
		}
		w.Owner().Submit("listen-01", testkit.Scan{ProfileID: "listen", StartWithin: 10})
		w.Sleep(30 * time.Second)
		if o := w.Records(); len(o) != 1 || o[0].Recordings[0].Hz != 162_550_000 {
			t.Errorf("observations %+v", o)
		}
		e := testkit.Get[map[string]any](w, "/v1/profiles/listen/estimate", nil)
		if e["audio_bytes"] != float64(20*2*evidence.AudioRateHz) || e["sweeps"] != nil {
			t.Errorf("estimate %+v", e)
		}
		// A recipe holds the settings of its own class only.
		body["spectrum_sweep"] = map[string]any{"start_hz": 88e6, "stop_hz": 108e6, "bin_width_hz": 100_000, "sweeps": 1, "gains": profile.Gains{LNAGainDB: 16, VGAGainDB: 20}}
		w.Owner().Refused(400, "invalid_parameter", "PUT", "/v1/admin/profiles/both", "", body)
	})
}

func record(w *testkit.World, id string, on bool) {
	w.T.Helper()
	testkit.Want[any](w.Owner(), 200, "PUT", "/v1/jobs/"+id+"/recording", "", map[string]bool{"on": on})
}

func TestL_RecordWhileListeningLive(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Start()
		defer w.Stop()
		s := tune(94_900_000, 0)
		s.Live = true
		j := w.Owner().Submit("listen-01", s)
		w.Sleep(time.Second)
		watch := w.Owner().Watch(j.ID)
		w.Sleep(5 * time.Second)
		status := watch.Messages("status")
		if last := status[len(status)-1]; last.FrequencyHz != 94_900_000 || last.SampleRateHz != evidence.AudioRateHz || last.StationHeard == nil || !*last.StationHeard || last.Recording {
			t.Errorf("status %+v", last)
		}
		if n := len(watch.Messages("audio")); n < 16 {
			t.Errorf("%d pieces of sound in five seconds", n)
		}
		record(w, j.ID, true)
		record(w, j.ID, true)
		w.Sleep(10 * time.Second)
		record(w, j.ID, false)
		w.Sleep(10 * time.Second)
		record(w, j.ID, true)
		w.Sleep(20 * time.Second)
		finish(t, w.Owner(), j.ID)
		w.Sleep(time.Second)
		j = w.Owner().Job(j.ID)
		o := testkit.Get[testkit.Record](w, "/v1/observations/"+j.ObservationID, nil)
		if len(o.Recordings) != 2 || int(o.Recordings[0].Seconds+0.5) != 10 || int(o.Recordings[1].Seconds+0.5) != 20 {
			t.Errorf("recordings %+v", o.Recordings)
		}
		w.Owner().Refused(409, "invalid_state", "PUT", "/v1/jobs/"+j.ID+"/recording", "", map[string]bool{"on": true})
	})
}

func TestL_RecordingInOneSessionIsBounded(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Start()
		defer w.Stop()
		s := tune(94_900_000, 0)
		s.Live = true
		j := w.Owner().Submit("listen-01", s)
		w.Sleep(time.Second)
		watch := w.Owner().Watch(j.ID)
		record(w, j.ID, true)
		w.Sleep(11 * time.Minute)
		status := watch.Messages("status")
		if last := status[len(status)-1]; last.Recording || !last.LimitReached || last.Recorded != 600 {
			t.Errorf("status %+v", last)
		}
		w.Owner().Refused(409, "invalid_state", "PUT", "/v1/jobs/"+j.ID+"/recording", "", map[string]bool{"on": true})
		finish(t, w.Owner(), j.ID)
		w.Sleep(time.Second)
		if o := w.Records()[0]; len(o.Recordings) != 1 || o.Recordings[0].Seconds != 600 {
			t.Errorf("recordings %+v", o.Recordings)
		}
	})
}

// A live look at a band has no sound to record.
func TestL_ASweepHasNoSound(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		j := w.Owner().Submit("live-0001", live)
		w.Sleep(time.Second)
		w.Owner().Refused(409, "invalid_state", "PUT", "/v1/jobs/"+j.ID+"/recording", "", map[string]bool{"on": true})
		finish(t, w.Owner(), j.ID)
		w.Sleep(time.Second)
		if o := w.Records()[0]; o.Playback.Available || o.Playback.Reason != "power_only" {
			t.Errorf("playback %+v", o.Playback)
		}
	})
}

func TestL_SoundHasItsOwnRetention(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Cfg.Retention.Audio = 24 * time.Hour
		w.Cfg.Retention.AudioMaxBytes = 1_500_000 // Two recordings of 10 s and a bit.
		w.Start()
		defer w.Stop()
		for i := range 3 {
			w.Owner().Submit("listen-0"+strconv.Itoa(i), tune(94_900_000, 10))
			w.Sleep(time.Minute)
		}
		states := func() (out []string) {
			for _, o := range w.Records() {
				out = append(out, o.Recordings[0].State)
			}
			return out
		}
		if got := strings.Join(states(), " "); got != "available available expired" {
			t.Errorf("after the third: %s, want the oldest gone", got)
		}
		w.Sleep(26 * time.Hour)
		if got := strings.Join(states(), " "); got != "expired expired expired" {
			t.Errorf("a day later: %s", got)
		}
		o := w.Records()[0]
		if o.Playback.Reason != "audio_expired" || strings.Join(o.Holds, " ") != "spectrum" {
			t.Errorf("it holds %v, playback %+v", o.Holds, o.Playback)
		}
		w.Owner().Refused(410, "audio_expired", "GET", "/v1/recordings/"+o.Recordings[0].ID+"/audio", "", nil)
	})
}

// Someone who set retention before there was sound keeps their setting.
func TestL_OlderRetentionSettingsStay(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		old := map[string]int{"spectra_seconds": 86400, "observations_seconds": 86400, "events_seconds": 86400}
		type policy struct {
			Spectra  int `json:"spectra_seconds"`
			Audio    int `json:"audio_seconds"`
			MaxBytes int `json:"audio_max_bytes"`
		}
		want := policy{86400, 30 * 86400, config.DefaultAudioBytes}
		if p := testkit.Want[policy](w.Owner(), 200, "PUT", "/v1/admin/retention", "", old); p != want {
			t.Errorf("policy %+v", p)
		}
		w.Stop()
		if err := w.SQL(`UPDATE station_meta SET value = json_remove(value, '$.Configured.Audio', '$.Configured.AudioMaxBytes', '$.Policy.Audio', '$.Policy.AudioMaxBytes') WHERE key = 'retention'`); err != nil {
			t.Fatal(err)
		}
		w.Start()
		defer w.Stop()
		if p := testkit.Get[policy](w, "/v1/admin/retention", nil); p != want {
			t.Errorf("after the upgrade %+v", p)
		}
		more := map[string]int{"spectra_seconds": 86400, "observations_seconds": 86400, "events_seconds": 86400, "audio_seconds": 3600, "audio_max_bytes": 5_000_000}
		if p := testkit.Want[policy](w.Owner(), 200, "PUT", "/v1/admin/retention", "", more); p.Audio != 3600 || p.MaxBytes != 5_000_000 {
			t.Errorf("policy %+v", p)
		}
	})
}

func TestL_StationWithoutTheProgramSaysSo(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Rx.Deaf = true
		w.Start()
		defer w.Stop()
		p := w.Owner().Refused(422, "declined", "POST", "/v1/jobs", "listen-01", tune(94_900_000, 10))
		if p.Reason != "adapter_unavailable" {
			t.Errorf("declined because %q", p.Reason)
		}
	})
}

func TestL_SimulatedSoundSaysThatItIs(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Cfg.Mode = evidence.ModeSimulation
		w.Other = simulated.New(w.Now)
		w.Start()
		defer w.Stop()
		w.Owner().Submit("listen-01", tune(98_500_000, 5))
		s := live
		s.StartWithin = 30
		w.Sleep(10 * time.Second)
		j := w.Owner().Submit("live-0001", s)
		w.Sleep(5 * time.Second)
		finish(t, w.Owner(), j.ID)
		w.Sleep(time.Second)
		obs := w.Records()
		if len(obs) != 2 {
			t.Fatalf("%d observations", len(obs))
		}
		for _, o := range obs {
			if o.Mode != "simulation" || !strings.Contains(o.Description, "simulat") {
				t.Errorf("%s: %q", o.Mode, o.Description)
			}
		}
		if len(obs[1].Recordings) != 1 || obs[1].Recordings[0].Seconds != 5 {
			t.Errorf("recordings %+v", obs[1].Recordings)
		}
	})
}

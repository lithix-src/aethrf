package scenario

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const (
	limitsPath      = "/v1/limits"
	adminLimitsPath = "/v1/admin/limits"
)

type limit struct {
	Name, Group, Title, About, Unit  string
	Value, Default, Minimum, Maximum int64
	Sizes                            map[string]int64
	Own                              bool
}

type limitsInForce struct {
	Size       string
	Limits     []limit
	Suggestion *struct {
		Size     string
		Reasons  []string
		Measured struct {
			Processors int
			Model      *struct{ Name string }
		}
	}
}

func (l limitsInForce) values() map[string]int64 {
	out := map[string]int64{}
	for _, one := range l.Limits {
		out[one.Name] = one.Value
	}
	return out
}

func limitsOf(c testkit.Caller) limitsInForce {
	return testkit.Want[limitsInForce](c, 200, "GET", limitsPath, "", nil)
}

func setLimits(c testkit.Caller, size string, own map[string]int64) limitsInForce {
	return testkit.Want[limitsInForce](c, 200, "PUT", adminLimitsPath, "", map[string]any{"size": size, "own": own})
}

// AQ. Whoever changes nothing notices nothing: these are the numbers from before.
func TestAQ_TheDefaultsAreWhatTheStationAlwaysDid(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		got := limitsOf(w.Owner())
		want := map[string]int64{
			"scans_per_question": 3, "looks_per_question": 4, "scan_wait_seconds": 600, "lookups_per_answer": 10, "tokens_per_reply": 3000,
			"context_tokens": 16384, "questions_per_discussion": 20, "reply_seconds": 120, "answer_seconds": 1800,
			"live_session_seconds": 3600, "live_unattended_seconds": 20, "recording_seconds": 600, "video_recording_seconds": 300, "decoders_at_once": 8,
			"jobs_waiting_each": 16, "jobs_waiting": 64,
		}
		if got.Size != "normal" || !maps.Equal(got.values(), want) {
			t.Errorf("%s %+v", got.Size, got.values())
		}
		for _, l := range got.Limits {
			sizes := l.Sizes
			if l.Own || l.Default != l.Value || l.Default != sizes["normal"] || l.Title == "" || !strings.HasSuffix(l.About, ".") {
				t.Errorf("%+v", l)
			}
			for size, v := range sizes {
				if v < l.Minimum || v > l.Maximum {
					t.Errorf("%s: %d of %s is outside of its range", l.Name, v, size)
				}
			}
		}
	})
}

// AQ. Everyone who observes sees them, and only an owner changes them.
func TestAQ_OnlyAnOwnerChangesThem(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		change := map[string]any{"size": "large"}
		for _, kind := range []string{"broker", "standalone"} {
			for _, level := range []string{"read", "manage", "full"} {
				c := w.As(testkit.Want[testkit.Client](w.Owner(), 201, "POST", "/v1/admin/clients", "", map[string]any{"name": kind + "-" + level, "kind": kind, "level": level}).Secret)
				c.Refused(403, "forbidden", "PUT", adminLimitsPath, "", change)
				if got := limitsOf(c); got.Size != "normal" || (got.Suggestion != nil) != (level != "read") {
					t.Errorf("%s %s sees %+v", kind, level, got)
				}
			}
		}
		if n := len(w.Events("limits.changed")); n != 0 {
			t.Errorf("%d events of refused changes", n)
		}
		remote := w.Enroll("laptop", "owner", nil, nil)
		if got := setLimits(w.As(remote.Secret), "large", nil); got.Size != "large" || got.values()["context_tokens"] != 32768 {
			t.Errorf("%+v", got)
		}
		e := w.Events("limits.changed")
		if len(e) != 1 || e[0].ClientID != remote.ID || !contains(e[0].Data, `"size":"large"`) {
			t.Errorf("events %+v", e)
		}
	})
}

// AQ. What makes no sense is refused as a whole.
func TestAQ_WhatIsRefused(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		for name, body := range map[string]any{
			"no size":           map[string]any{"own": map[string]int64{"scans_per_question": 2}},
			"unknown size":      map[string]any{"size": "huge"},
			"unknown limit":     map[string]any{"size": "normal", "own": map[string]int64{"transmit_power": 1}},
			"too low":           map[string]any{"size": "normal", "own": map[string]int64{"scans_per_question": 0}},
			"too high":          map[string]any{"size": "normal", "own": map[string]int64{"scans_per_question": 3, "context_tokens": 1 << 30}},
			"no whole number":   map[string]any{"size": "normal", "own": map[string]any{"scans_per_question": 1.5}},
			"reply too long":    map[string]any{"size": "normal", "own": map[string]int64{"tokens_per_reply": 6000}},
			"reply over answer": map[string]any{"size": "normal", "own": map[string]int64{"answer_seconds": 60}},
			"each over total":   map[string]any{"size": "normal", "own": map[string]int64{"jobs_waiting": 8}},
		} {
			t.Log(name)
			w.Owner().Refused(400, "invalid_parameter", "PUT", adminLimitsPath, "", body)
		}
		if got := limitsOf(w.Owner()); got.Size != "normal" || slices.ContainsFunc(got.Limits, func(l limit) bool { return l.Own }) {
			t.Errorf("%+v", got)
		}
	})
}

// AQ. A choice holds after a restart, until the configuration file says something new.
func TestAQ_TheLatestChangeWins(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Limits = limits.Settings{Size: limits.Small}
		w.Start()
		if got := limitsOf(w.Owner()); got.Size != "small" || got.values()["context_tokens"] != 12288 {
			t.Errorf("from the file: %+v", got)
		}
		setLimits(w.Owner(), "large", map[string]int64{"scans_per_question": 7})
		w.Stop()
		w.Start()
		if got := limitsOf(w.Owner()); got.Size != "large" || got.values()["scans_per_question"] != 7 || got.values()["lookups_per_answer"] != 20 {
			t.Errorf("after a restart: %+v", got)
		}
		w.Stop()
		w.Cfg.Limits = limits.Settings{Size: limits.Normal, Own: map[limits.Name]int64{limits.Lookups: 5}}
		w.Start()
		defer w.Stop()
		if got := limitsOf(w.Owner()); got.Size != "normal" || got.values()["scans_per_question"] != 3 || got.values()["lookups_per_answer"] != 5 {
			t.Errorf("after an edit: %+v", got)
		}
	})
}

// AQ. The older settings for live views are the same limits.
func TestAQ_TheLiveSettingsOfTheFileStillWork(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties, w.Cfg.Live.MaxSession = nil, 5*time.Minute
		w.Start()
		defer w.Stop()
		if got := limitsOf(w.Owner()).values()["live_session_seconds"]; got != 300 {
			t.Errorf("it is %d", got)
		}
		j := w.Owner().Submit("live-0001", live)
		w.Sleep(time.Second)
		w.Owner().Watch(j.ID)
		setLimits(w.Owner(), "normal", map[string]int64{"live_session_seconds": 60})
		w.Sleep(2 * time.Minute)
		if got := w.Owner().Job(j.ID); got.State != "running" {
			t.Errorf("the session that ran already: %+v", got)
		}
		w.Sleep(4 * time.Minute)
		if got := w.Owner().Job(j.ID); got.State != "succeeded" || got.Reason != "live_time_limit" {
			t.Errorf("%+v", got)
		}
		j = w.Owner().Submit("live-0002", live)
		w.Sleep(time.Second)
		w.Owner().Watch(j.ID)
		w.Sleep(65 * time.Second)
		if got := w.Owner().Job(j.ID); got.State != "succeeded" || got.Reason != "live_time_limit" {
			t.Errorf("the next one: %+v", got)
		}
		type shown struct{ Live map[string]int64 }
		if got := testkit.Get[shown](w, "/v1/admin/configuration", nil); got.Live["max_session_seconds"] != 60 {
			t.Errorf("%+v", got)
		}
	})
}

// AQ. A recording ends at the limit that was in force when its session began.
func TestAQ_RecordingAndQueue(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Start()
		defer w.Stop()
		setLimits(w.Owner(), "normal", map[string]int64{"recording_seconds": 30, "jobs_waiting_each": 1})
		s := tune(94_900_000, 0)
		s.Live = true
		j := w.Owner().Submit("listen-01", s)
		w.Sleep(time.Second)
		watch := w.Owner().Watch(j.ID)
		record(w, j.ID, true)
		w.Sleep(time.Minute)
		status := watch.Messages("status")
		if last := status[len(status)-1]; last.Recording || !last.LimitReached || last.Recorded != 30 {
			t.Errorf("status %+v", last)
		}
		w.Owner().Submit("scan-0001", fm)
		if p := w.Owner().Refused(422, "declined", "POST", "/v1/jobs", "scan-0002", fm); p.Reason != "queue_full" {
			t.Errorf("%+v", p)
		}
	})
}

// AQ. Video is much larger than sound, so it has a limit of its own.
func TestAQ_RecordingVideo(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Start()
		defer w.Stop()
		setLimits(w.Owner(), "normal", map[string]int64{"video_recording_seconds": 10})
		j := w.Owner().Submit("watch-0001", watch(539_000_000, 0, 0))
		w.Sleep(3 * time.Second)
		seen := w.Owner().Watch(j.ID)
		record(w, j.ID, true)
		w.Sleep(20 * time.Second)
		status := seen.Messages("status")
		if last := status[len(status)-1]; last.Recording || !last.LimitReached || last.Recorded < 10 || last.Recorded > 11.5 {
			t.Errorf("status %+v", last)
		}
	})
}

// AQ. With one decoder at a time the second radio still scans, and what has to wait goes next.
func TestAQ_DecodersAtOnce(t *testing.T) {
	twoRadios(t, func(w *testkit.World, _ *testkit.Receiver) {
		testkit.Want[any](w.Owner(), 200, "PUT", "/v1/admin/profiles/listen", "", map[string]any{
			"title": "Listen", "class": "broadcast_audio", "max_duration_seconds": 60,
			"broadcast_audio": map[string]any{"frequency_hz": 98_500_000, "seconds": 20, "gains": map[string]any{"lna_gain_db": 16, "vga_gain_db": 20, "amp_enabled": false, "bias_tee_enabled": false}},
		})
		setLimits(w.Owner(), "small", nil)
		sound := testkit.Scan{ProfileID: "listen", StartWithin: 600}
		one, two := w.Owner().Submit("sound-001", sound), w.Owner().Submit("sound-002", sound)
		w.Sleep(time.Second)
		now := sound
		now.StartWithin = 0
		if p := w.Owner().Refused(422, "declined", "POST", "/v1/jobs", "sound-003", now); p.Reason != "receiver_busy" {
			t.Errorf("%+v", p)
		}
		scan := w.Owner().Submit("scan-0001", on("attic"))
		w.Sleep(time.Second)
		if a, b, c := w.Owner().Job(one.ID), w.Owner().Job(two.ID), w.Owner().Job(scan.ID); a.State != "running" || b.State != "queued" || c.State != "running" {
			t.Errorf("%s, %s, %s", a.State, b.State, c.State)
		}
		w.Sleep(2 * time.Minute)
		if a, b := w.Owner().Job(one.ID), w.Owner().Job(two.ID); a.State != "succeeded" || b.State != "succeeded" || b.StartedAt.Before(a.EndedAt) {
			t.Errorf("%+v, %+v", a, b)
		}
		setLimits(w.Owner(), "normal", nil)
		one, two = w.Owner().Submit("sound-011", sound), w.Owner().Submit("sound-012", sound)
		w.Sleep(time.Second)
		if a, b := w.Owner().Job(one.ID), w.Owner().Job(two.ID); a.State != "running" || b.State != "running" {
			t.Errorf("%s, %s", a.State, b.State)
		}
	})
}

// AQ. An agent reads them with a tool.
func TestAQ_AgentsSeeThem(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		setLimits(w.Owner(), "small", nil)
		_, broker := w.Broker("broker")
		agent := w.Agent(broker.Mint("mint-0001", testkit.ForRun("a", "observe")).Token)
		got := testkit.Use[limitsInForce](agent, "aetherrf_read_limits", nil)
		if got.Size != "small" || got.values()["recording_seconds"] != 300 || got.Suggestion != nil {
			t.Errorf("%+v", got)
		}
	})
}

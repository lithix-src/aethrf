package config

import (
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/limits"
)

func TestLimitsFromTheFile(t *testing.T) {
	c, err := Parse([]byte(minimal), none)
	if err != nil || !c.Limits.Equal(limits.Settings{}) || c.Limits.Of(limits.Scans) != 3 {
		t.Errorf("without a setting: %+v, %v", c.Limits, err)
	}
	c, err = Parse([]byte(minimal+"limits: { size: small, recording_seconds: 2m, scans_per_question: 4 }\n"), none)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[limits.Name]int64{limits.Recording: 120, limits.Scans: 4, limits.Context: 12288} {
		if got := c.Limits.Of(name); got != want {
			t.Errorf("%s is %d, want %d", name, got, want)
		}
	}
	for text, about := range map[string]string{
		"limits: { size: huge }":                                           "small, normal or large",
		"limits: { transmit_power: 3 }":                                    "transmit_power",
		"limits: { scans_per_question: 11 }":                               "1 to 10",
		"limits: { scans_per_question: 2m }":                               "whole number",
		"limits: { live_session_seconds: 1.5s }":                           "whole",
		"limits: { live_session_seconds: 5m }\nlive: { max_session: 10m }": "live.max_session",
	} {
		if _, err := Parse([]byte(minimal+text+"\n"), none); err == nil || !strings.Contains(err.Error(), about) {
			t.Errorf("%s: %v", text, err)
		}
	}
}

// A small unit that nobody sets up by hand needs only one variable.
func TestTheSizeFromTheEnvironment(t *testing.T) {
	env := func(k string) string { return map[string]string{"AETHERRF_LIMITS_SIZE": "small"}[k] }
	c, err := Parse([]byte(minimal+"limits: { size: large, scans_per_question: 4 }\n"), env)
	if err != nil || c.Limits.Size != limits.Small || c.Limits.Of(limits.Scans) != 4 {
		t.Errorf("%+v, %v", c.Limits, err)
	}
}

// The older settings of a live view are the same limits.
func TestLiveSettingsAreLimits(t *testing.T) {
	c, err := Parse([]byte(minimal+"live: { max_session: 30m, unattended: 45s }\n"), none)
	if err != nil {
		t.Fatal(err)
	}
	if in := c.LimitSettings(); in.Of(limits.LiveSession) != 1800 || in.Of(limits.LiveUnattended) != 45 {
		t.Errorf("%+v", in)
	}
}

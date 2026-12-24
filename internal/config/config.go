// Package config loads and validates the station's configuration.
package config

import (
	"errors"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// Config is a complete, validated station configuration.
type Config struct {
	StationID string
	Mode      evidence.Mode
	DataDir   string
	Socket    string
	LogLevel  string
	Heartbeat time.Duration
	Retention Retention
	Profiles  []profile.Profile
	Duties    []Duty
}

// Retention says how long each kind of record is kept.
type Retention struct {
	Spectra      time.Duration
	Observations time.Duration
	Events       time.Duration
	Interval     time.Duration
}

// Duty is a standing observation that repeats at a cadence.
type Duty struct {
	ID        string
	ProfileID string
	Cadence   time.Duration
}

// Parse reads YAML, applies AETHERRF_* overrides from getenv, fills in defaults and
// validates the result. Unknown fields are errors.
func Parse(data []byte, getenv func(string) string) (Config, error) {
	return Config{}, errors.New("not implemented")
}

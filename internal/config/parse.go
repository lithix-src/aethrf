package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// duration reads Go durations plus whole days, such as 90d.
type duration time.Duration

func (d *duration) UnmarshalText(text []byte) error {
	s := string(text)
	if days, ok := strings.CutSuffix(s, "d"); ok {
		n, err := strconv.Atoi(days)
		if err != nil || n < 0 || n > 36500 {
			return fmt.Errorf("%q is not a number of days", s)
		}
		*d = duration(time.Duration(n) * 24 * time.Hour)
		return nil
	}
	v, err := time.ParseDuration(s)
	*d = duration(v)
	return err
}

// file mirrors the YAML. Pointers tell "absent" from "zero".
type file struct {
	StationID string    `yaml:"station_id"`
	Mode      string    `yaml:"mode"`
	DataDir   string    `yaml:"data_dir"`
	Socket    string    `yaml:"socket"`
	LogLevel  string    `yaml:"log_level"`
	Heartbeat *duration `yaml:"heartbeat"`
	Retention struct {
		Spectra      *duration `yaml:"spectra"`
		Observations *duration `yaml:"observations"`
		Events       *duration `yaml:"events"`
		Interval     *duration `yaml:"interval"`
	} `yaml:"retention"`
	Network struct {
		Listen         string `yaml:"listen"`
		TLSCert        string `yaml:"tls_cert"`
		TLSKey         string `yaml:"tls_key"`
		AllowPlaintext bool   `yaml:"allow_plaintext"`
	} `yaml:"network"`
	Policy struct {
		AllowManualOverrides bool `yaml:"allow_manual_overrides"`
	} `yaml:"policy"`
	UI struct {
		AdvancedRFControls bool `yaml:"advanced_rf_controls"`
	} `yaml:"ui"`
	Profiles []struct {
		ID          string        `yaml:"id"`
		Title       string        `yaml:"title"`
		Class       profile.Class `yaml:"class"`
		MaxDuration *duration     `yaml:"max_duration"`
		Sweep       *struct {
			StartHz    int64 `yaml:"start_hz"`
			StopHz     int64 `yaml:"stop_hz"`
			BinWidthHz int64 `yaml:"bin_width_hz"`
			Sweeps     *int  `yaml:"sweeps"`
			LNAGainDB  *int  `yaml:"lna_gain_db"`
			VGAGainDB  *int  `yaml:"vga_gain_db"`
			Amp        bool  `yaml:"amp_enabled"`
			BiasTee    bool  `yaml:"bias_tee_enabled"`
		} `yaml:"spectrum_sweep"`
	} `yaml:"profiles"`
	Duties []struct {
		ID      string   `yaml:"id"`
		Profile string   `yaml:"profile"`
		Cadence duration `yaml:"cadence"`
	} `yaml:"duties"`
}

const day = 24 * time.Hour

func or[T any](p *T, fallback T) T {
	if p == nil {
		return fallback
	}
	return *p
}

// Parse reads YAML, applies AETHERRF_* overrides from getenv, fills in defaults and
// validates the result. Unknown fields are errors.
func Parse(data []byte, getenv func(string) string) (Config, error) {
	var f file
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	for name, field := range map[string]*string{
		"AETHERRF_STATION_ID": &f.StationID,
		"AETHERRF_MODE":       &f.Mode,
		"AETHERRF_DATA_DIR":   &f.DataDir,
		"AETHERRF_SOCKET":     &f.Socket,
		"AETHERRF_LOG_LEVEL":  &f.LogLevel,
		"AETHERRF_LISTEN":     &f.Network.Listen,
	} {
		if v := getenv(name); v != "" {
			*field = v
		}
	}

	if v := getenv("AETHERRF_ALLOW_PLAINTEXT"); v != "" {
		allow, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("AETHERRF_ALLOW_PLAINTEXT %q must be true or false", v)
		}
		f.Network.AllowPlaintext = allow
	}

	hour, r := duration(time.Hour), f.Retention
	c := Config{
		StationID: f.StationID, Mode: evidence.Mode(f.Mode), DataDir: f.DataDir,
		Socket: f.Socket, LogLevel: f.LogLevel,
		Heartbeat: time.Duration(or(f.Heartbeat, duration(30*time.Second))),
		Retention: Retention{
			Spectra:      time.Duration(or(r.Spectra, duration(90*day))),
			Observations: time.Duration(or(r.Observations, duration(365*day))),
			Events:       time.Duration(or(r.Events, duration(90*day))),
			Interval:     time.Duration(or(r.Interval, hour)),
		},
		Network: Network(f.Network),
		Policy:  Policy(f.Policy),
		UI:      UI(f.UI),
	}
	if c.Socket == "" {
		c.Socket = filepath.Join(c.DataDir, "aetherrf.sock")
	}
	if c.LogLevel == "" {
		c.LogLevel = "info"
	}
	for _, p := range f.Profiles {
		out := profile.Profile{
			ID: p.ID, Title: p.Title, Class: p.Class,
			MaxDuration: time.Duration(or(p.MaxDuration, duration(30*time.Second))),
		}
		if s := p.Sweep; s != nil {
			out.Sweep = &profile.Sweep{
				StartHz: s.StartHz, StopHz: s.StopHz, BinWidthHz: s.BinWidthHz, Sweeps: or(s.Sweeps, 1),
				Gains: profile.Gains{
					LNAGainDB:  or(s.LNAGainDB, profile.DefaultLNAGainDB),
					VGAGainDB:  or(s.VGAGainDB, profile.DefaultVGAGainDB),
					AmpEnabled: s.Amp, BiasTeeEnabled: s.BiasTee,
				},
			}
		}
		c.Profiles = append(c.Profiles, out)
	}
	for _, d := range f.Duties {
		c.Duties = append(c.Duties, Duty{ID: d.ID, ProfileID: d.Profile, Cadence: time.Duration(d.Cadence)})
	}
	if err := c.validate(); err != nil {
		return Config{}, fmt.Errorf("invalid config:\n%w", err)
	}
	return c, nil
}

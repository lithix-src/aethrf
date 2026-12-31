package config

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/library"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/refresh"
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

func (d *duration) UnmarshalYAML(n *yaml.Node) error {
	if n.Tag == "!!null" {
		return nil
	}
	if err := d.UnmarshalText([]byte(n.Value)); err != nil {
		return wrong(n, "%q must be a time such as 30s, 5m, 36h or 90d", n.Value)
	}
	return nil
}

// Where records and the owner's socket are, unless the file or the environment says otherwise.
const (
	usualDataDir = "/var/lib/aetherrf"
	usualSocket  = "/run/aetherrf/aetherrf.sock"
)

// file mirrors the YAML. Pointers tell "absent" from "zero".
type file struct {
	Version   int       `yaml:"version"`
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
		Audio        *duration `yaml:"audio"`
		AudioBytes   *int64    `yaml:"audio_max_bytes"`
		Video        *duration `yaml:"video"`
		VideoBytes   *int64    `yaml:"video_max_bytes"`
		Discussions  *duration `yaml:"discussions"`
	} `yaml:"retention"`
	Refresh struct {
		Every *duration `yaml:"every"`
	} `yaml:"refresh"`
	Live struct {
		MaxSession *duration `yaml:"max_session"`
		Unattended *duration `yaml:"unattended"`
	} `yaml:"live"`
	Limits struct {
		Size string            `yaml:"size"`
		Own  map[string]amount `yaml:",inline"`
	} `yaml:"limits"`
	Network struct {
		Listen         string `yaml:"listen"`
		TLSCert        string `yaml:"tls_cert"`
		TLSKey         string `yaml:"tls_key"`
		AllowPlaintext bool   `yaml:"allow_plaintext"`

		Addresses    []string `yaml:"addresses"`
		DirectListen string   `yaml:"direct_listen"`
		DirectNames  []string `yaml:"direct_names"`
		GuestListen  string   `yaml:"guest_listen"`
		GuestAddress string   `yaml:"guest_address"`
	} `yaml:"network"`
	MCP struct {
		Enabled bool `yaml:"enabled"`
	} `yaml:"mcp"`
	Connections []connection     `yaml:"agent_connections"`
	Library     []library.Method `yaml:"scan_library"`
	Research    struct {
		Services []string `yaml:"services"`
		Contact  string   `yaml:"contact"`
	} `yaml:"research"`
	Speech struct {
		Enabled   bool   `yaml:"enabled"`
		Socket    string `yaml:"socket"`
		Directory string `yaml:"directory"`
	} `yaml:"speech"`
	Policy struct {
		AllowManualOverrides bool `yaml:"allow_manual_overrides"`
		FollowUps            *int `yaml:"follow_up_depth"`
	} `yaml:"policy"`
	UI struct {
		AdvancedRFControls bool       `yaml:"advanced_rf_controls"`
		AgentName          string     `yaml:"agent_name"`
		AgentVoice         AgentVoice `yaml:"agent_voice"`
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
		Audio *struct {
			FrequencyHz int64 `yaml:"frequency_hz"`
			Seconds     *int  `yaml:"seconds"`
			LNAGainDB   *int  `yaml:"lna_gain_db"`
			VGAGainDB   *int  `yaml:"vga_gain_db"`
			Amp         bool  `yaml:"amp_enabled"`
			BiasTee     bool  `yaml:"bias_tee_enabled"`
		} `yaml:"broadcast_audio"`
		TV *struct {
			FrequencyHz int64 `yaml:"frequency_hz"`
			Program     int   `yaml:"program"`
			reading     `yaml:",inline"`
		} `yaml:"broadcast_tv"`
		SSTV *struct {
			FrequencyHz int64 `yaml:"frequency_hz"`
			reading     `yaml:",inline"`
		} `yaml:"iss_sstv"`
		ADSB *reading `yaml:"aviation_adsb"`
		AIS  *reading `yaml:"maritime_ais"`
		ISM  *struct {
			FrequencyHz int64 `yaml:"frequency_hz"`
			reading     `yaml:",inline"`
		} `yaml:"ism_sensors"`
	} `yaml:"profiles"`
	Duties []struct {
		ID      string   `yaml:"id"`
		Profile string   `yaml:"profile"`
		Cadence duration `yaml:"cadence"`
	} `yaml:"duties"`
}

// reading holds the settings of a profile that reads messages.
type reading struct {
	Seconds   *int `yaml:"seconds"`
	LNAGainDB *int `yaml:"lna_gain_db"`
	VGAGainDB *int `yaml:"vga_gain_db"`
	Amp       bool `yaml:"amp_enabled"`
	BiasTee   bool `yaml:"bias_tee_enabled"`
}

func (r *reading) settings(seconds int) *profile.Decode {
	if r == nil {
		return nil
	}
	return &profile.Decode{Seconds: or(r.Seconds, seconds), Gains: gains(r.LNAGainDB, r.VGAGainDB, r.Amp, r.BiasTee)}
}

const day = 24 * time.Hour

func or[T any](p *T, fallback T) T {
	if p == nil {
		return fallback
	}
	return *p
}

func gains(lna, vga *int, amp, biasTee bool) profile.Gains {
	return profile.Gains{
		LNAGainDB: or(lna, profile.DefaultLNAGainDB), VGAGainDB: or(vga, profile.DefaultVGAGainDB),
		AmpEnabled: amp, BiasTeeEnabled: biasTee,
	}
}

// Parse reads YAML, applies AETHERRF_* overrides from getenv, fills in defaults and
// validates the result. Unknown settings are errors. Each error says where the mistake is.
func Parse(data []byte, getenv func(string) string) (Config, error) {
	var f file
	root, err := read(data, &f)
	if err != nil {
		return Config{}, fmt.Errorf("invalid config:\n%w", err)
	}
	from, err := environment(&f, getenv)
	if err != nil {
		return Config{}, err
	}
	if f.DataDir == "" {
		f.DataDir = usualDataDir
		if f.Socket == "" {
			f.Socket = usualSocket
		}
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
			Audio:        time.Duration(or(r.Audio, duration(DefaultAudioAge))), AudioMaxBytes: or(r.AudioBytes, DefaultAudioBytes),
			Video: time.Duration(or(r.Video, duration(DefaultVideoAge))), VideoMaxBytes: or(r.VideoBytes, DefaultVideoBytes),
			Discussions: time.Duration(or(r.Discussions, duration(DefaultDiscussions))),
		},
		Live: Live{
			MaxSession: time.Duration(or(f.Live.MaxSession, duration(defaultMaxSession))),
			Unattended: time.Duration(or(f.Live.Unattended, duration(defaultUnattended))),
		},
		Refresh:  Refresh{time.Duration(or(f.Refresh.Every, duration(refresh.Usual)))},
		Network:  Network(f.Network),
		MCP:      MCP(f.MCP),
		Policy:   Policy(f.Policy),
		UI:       UI{AdvancedRFControls: f.UI.AdvancedRFControls, AgentName: f.UI.AgentName, AgentVoice: f.UI.AgentVoice},
		Research: Research{f.Research.Services, f.Research.Contact, Secret(getenv("AETHERRF_BRAVE_TOKEN"))},

		SpeechSocket: f.Speech.Socket, SpeechDir: f.Speech.Directory, SpeechOn: f.Speech.Enabled,

		FromEnvironment: slices.Sorted(maps.Values(from)),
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
				Gains: gains(s.LNAGainDB, s.VGAGainDB, s.Amp, s.BiasTee),
			}
		}
		if a := p.Audio; a != nil {
			out.Audio = &profile.Audio{FrequencyHz: a.FrequencyHz, Seconds: or(a.Seconds, 30), Gains: gains(a.LNAGainDB, a.VGAGainDB, a.Amp, a.BiasTee)}
		}
		if t := p.TV; t != nil {
			d := t.settings(30)
			out.TV = profile.TV{FrequencyHz: t.FrequencyHz, Program: t.Program, Seconds: d.Seconds, Gains: d.Gains}.Centered()
		}
		out.ADSB, out.AIS = p.ADSB.settings(30), p.AIS.settings(120)
		if p.SSTV != nil {
			out.SSTV = p.SSTV.settings(600)
			out.SSTV.FrequencyHz = p.SSTV.FrequencyHz
		}
		if p.ISM != nil {
			out.ISM = p.ISM.settings(120)
			out.ISM.FrequencyHz = p.ISM.FrequencyHz
		}
		if d := out.Seconds(); d > 0 && p.MaxDuration == nil {
			out.MaxDuration = time.Duration(d)*time.Second + 30*time.Second
		}
		c.Profiles = append(c.Profiles, out)
	}
	for _, d := range f.Duties {
		c.Duties = append(c.Duties, Duty{ID: d.ID, ProfileID: d.Profile, Cadence: time.Duration(d.Cadence)})
	}
	c.Library = f.Library
	var limitsErr, connectionsErr error
	c.Limits, limitsErr = limitsOf(&f)
	c.Connections, connectionsErr = connections(f.Connections, getenv)
	if err := (source{root, from}).explain(limitsErr, connectionsErr, c.validate()); err != nil {
		return Config{}, fmt.Errorf("invalid config:\n%w", err)
	}
	return c, nil
}

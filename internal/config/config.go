// Package config loads and validates the station's configuration.
package config

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/library"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/refresh"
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
	Network   Network
	MCP       MCP
	Policy    Policy
	UI        UI
	Live      Live
	Refresh   Refresh
	// Limits are what the owner chose for the size of the computer. See LimitSettings.
	Limits   limits.Settings
	Profiles []profile.Profile
	Duties   []Duty
	// Connections lead from the station to other programs. None is normal.
	Connections []Connection
	Research    Research
	// SpeechSocket leads to the program that hears and speaks. Empty means that there is none.
	SpeechSocket string
	// SpeechDir is shared with that program. The station puts the voices there once an owner turns speech
	// on. Without it the program has its own, and is always on.
	SpeechDir string
	// SpeechOn is how it starts, until someone turns it on or off.
	SpeechOn bool
	// FromEnvironment names the variables that replaced a setting of the file.
	FromEnvironment []string
	// Library holds the owner's own methods.
	Library []library.Method
}

// Network describes the optional port. An empty Listen means there is none.
type Network struct {
	Listen          string
	TLSCert, TLSKey string
	// AllowPlaintext accepts credentials in the clear on an address others can reach.
	AllowPlaintext bool
	// Addresses lead to Listen through something in front of it, which encrypts. They are
	// only printed: naming one opens nothing.
	Addresses []string
	// DirectListen is a second port, for the owner's other devices. It is always encrypted,
	// with a certificate that the station makes for DirectNames.
	DirectListen string
	DirectNames  []string
	// GuestListen is a port for the page that a link opens, and for nothing else. It is open only
	// while a link is in use. GuestAddress leads to it from the internet, and encrypts.
	GuestListen  string
	GuestAddress string
}

// MCP is the endpoint for agents on the network port.
type MCP struct {
	Enabled bool
}

// Policy limits what credentials can do, whatever their scopes say.
type Policy struct {
	AllowManualOverrides bool
	// FollowUps is how long a chain of follow-up scans may be. Nil is the usual depth.
	FollowUps *int
}

// UsualFollowUps and MostFollowUps bound a chain of scans of which each led to the next.
const (
	UsualFollowUps = 3
	MostFollowUps  = 10
)

// FollowUpDepth is how long a chain may be, except for owners, who decide each scan.
func (p Policy) FollowUpDepth() int {
	if p.FollowUps == nil {
		return UsualFollowUps
	}
	return *p.FollowUps
}

// Live bounds live sessions, which would otherwise hold the receiver for ever.
type Live struct {
	MaxSession time.Duration
	// Unattended is how long a session goes on after its owner stopped watching.
	Unattended time.Duration
}

// Refresh is how often the station looks by itself at everything that can be received. 0 is never.
type Refresh struct{ Every time.Duration }

// UI says what the web page offers. It authorizes nothing.
type UI struct {
	AdvancedRFControls bool
	// AgentStaysOff is true if the page does not tick “Let it start scans itself” by default. It is
	// this way round so that settings of older versions keep their meaning.
	AgentStaysOff bool
	// AgentName is empty if nobody chose one: see Agent.
	AgentName  string
	AgentVoice AgentVoice
}

// AgentVoice is how the station sounds for everyone who did not choose otherwise. The zero value is
// the first voice as it is.
type AgentVoice struct {
	Voice string `yaml:"voice"`
	// In percent. Zero is as usual.
	Speed int `yaml:"speed"`
	Pitch int `yaml:"pitch"`
}

// Bounds of a voice, in percent. Beyond them, a figure was sometimes misheard.
const (
	MinSpeed = 70
	MaxSpeed = 130
	MinPitch = 85
	MaxPitch = 115
)

func (v AgentVoice) check() error {
	in := func(n, low, high int) bool { return n == 0 || n >= low && n <= high }
	if v.Voice != "" && !profile.ValidSlug(v.Voice) || !in(v.Speed, MinSpeed, MaxSpeed) || !in(v.Pitch, MinPitch, MaxPitch) {
		return fmt.Errorf("voice must be a lowercase name, speed %d to %d and pitch %d to %d, in percent", MinSpeed, MaxSpeed, MinPitch, MaxPitch)
	}
	return nil
}

// Agent is what the station's agent is called. Among 16 names, this one was understood best.
func (u UI) Agent() string { return cmp.Or(u.AgentName, "Maxwell") }

var agentName = regexp.MustCompile(`^[A-Za-z](?:[ '-]?[A-Za-z]){1,29}$`)

// CheckAgentName says why the agent cannot have this name, or nothing.
func CheckAgentName(name string) error {
	if !agentName.MatchString(name) || len(strings.Fields(name)) > 3 {
		return errors.New("the name of the agent must have 2 to 30 English letters, in up to 3 words, because that is what the station understands")
	}
	return nil
}

// Retention says how long each kind of record is kept.
type Retention struct {
	Spectra      time.Duration
	Observations time.Duration
	Events       time.Duration
	Interval     time.Duration
	// Recorded sound goes when it is older than Audio, or when there is more than
	// AudioMaxBytes of it, oldest first.
	Audio         time.Duration
	AudioMaxBytes int64
	// The same for recorded television.
	Video         time.Duration
	VideoMaxBytes int64
	// Discussions with a model go this long after their last question.
	Discussions time.Duration
}

// Defaults for recorded sound and television. An hour takes about 230 MB.
const (
	DefaultAudioAge   = 30 * 24 * time.Hour
	DefaultAudioBytes = 1_000_000_000
	// An hour of television takes about 1.5 GB.
	DefaultVideoAge   = 30 * 24 * time.Hour
	DefaultVideoBytes = 10_000_000_000
	MinVideoBytes     = 10_000_000 // About 20 seconds.
	// DefaultDiscussions is how long discussions are kept.
	DefaultDiscussions = 30 * 24 * time.Hour
	// MinAudioBytes is about 15 seconds.
	MinAudioBytes = 1_000_000
	MaxAudioBytes = 1_000_000_000_000
)

// Duty is a standing observation that repeats at a cadence.
type Duty struct {
	ReceiverID string // The radio that someone chose over the API. Empty means that nobody did.
	ID         string
	ProfileID  string
	Cadence    time.Duration
}

// Limits on the heartbeat. A longer one makes the start of an outage too vague, and a
// shorter one wears out the disk for nothing.
const (
	minHeartbeat = time.Second
	maxHeartbeat = 10 * time.Minute
)

func (c Config) validate() error {
	var errs []error
	fail := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	if !profile.ValidSlug(c.StationID) {
		fail("station_id %q must be a name of small letters, numbers, - and _, such as garden", c.StationID)
	}
	if c.Mode != evidence.ModeHackRF && c.Mode != evidence.ModeSimulation {
		fail("mode %q must be hackrf or simulation", c.Mode)
	}
	if !filepath.IsAbs(c.DataDir) {
		fail("data_dir %q must be an absolute path", c.DataDir)
	}
	if !filepath.IsAbs(c.Socket) {
		fail("socket %q must be an absolute path", c.Socket)
	}
	if c.SpeechSocket != "" && !filepath.IsAbs(c.SpeechSocket) {
		fail("speech: socket %q must be an absolute path", c.SpeechSocket)
	}
	if c.SpeechDir != "" && !filepath.IsAbs(c.SpeechDir) {
		fail("speech: directory %q must be an absolute path", c.SpeechDir)
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		fail("log_level %q must be debug, info, warn or error", c.LogLevel)
	}
	if c.Heartbeat < minHeartbeat || c.Heartbeat > maxHeartbeat {
		fail("heartbeat %v must be between %v and %v", c.Heartbeat, minHeartbeat, maxHeartbeat)
	}
	if e := c.Refresh.Every; e != 0 && (e < refresh.Least || e > refresh.Most) {
		fail("refresh.every %v must be 0s for never, or between %v and %v", e, refresh.Least, refresh.Most)
	}
	c.Network.validate(fail)
	if err := c.UI.AgentVoice.check(); err != nil {
		fail("ui.agent_voice: %v", err)
	}
	if err := CheckAgentName(c.UI.Agent()); err != nil {
		fail("ui.agent_name: %v", err)
	}
	validateConnections(c.Connections, fail)
	c.Research.validate(fail)
	if n := c.Policy.FollowUpDepth(); n < 0 || n > MostFollowUps {
		fail("policy.follow_up_depth %d must be 0 to %d", n, MostFollowUps)
	}
	r := c.Retention
	for _, d := range []struct {
		name  string
		value time.Duration
	}{{"spectra", r.Spectra}, {"observations", r.Observations}, {"events", r.Events}, {"interval", r.Interval}, {"audio", r.Audio}, {"video", r.Video}, {"discussions", r.Discussions}} {
		if d.value < time.Second {
			fail("retention.%s must be at least 1s", d.name)
		}
	}
	if r.AudioMaxBytes < MinAudioBytes || r.AudioMaxBytes > MaxAudioBytes {
		fail("retention.audio_max_bytes %d must be %d to %d", r.AudioMaxBytes, MinAudioBytes, int64(MaxAudioBytes))
	}
	if r.VideoMaxBytes < MinVideoBytes || r.VideoMaxBytes > MaxAudioBytes {
		fail("retention.video_max_bytes %d must be %d to %d", r.VideoMaxBytes, MinVideoBytes, int64(MaxAudioBytes))
	}
	if l := c.Live; l.MaxSession < time.Minute || l.MaxSession > 24*time.Hour {
		fail("live.max_session %v must be 1m to 24h", l.MaxSession)
	}
	if l := c.Live; l.Unattended < 5*time.Second || l.Unattended > time.Hour {
		fail("live.unattended %v must be 5s to 1h", l.Unattended)
	}
	if l := c.Live; l.MaxSession%time.Second != 0 || l.Unattended%time.Second != 0 {
		errs = append(errs, errors.New("live.max_session and live.unattended must be whole seconds"))
	}
	if r.Spectra > r.Observations {
		fail("retention.spectra must not be longer than retention.observations")
	}

	profiles := map[string]profile.Profile{}
	for _, p := range c.Profiles {
		for _, err := range flat(p.Validate()) {
			fail("profile %q: %w", p.ID, err)
		}
		if finder.Reserved(p.ID) {
			fail("profile %q: this name is reserved for the finder; choose another one", p.ID)
		}
		if _, dup := profiles[p.ID]; dup {
			fail("duplicate profile %q", p.ID)
		}
		profiles[p.ID] = p
	}
	duties := map[string]bool{}
	for _, d := range c.Duties {
		if !profile.ValidSlug(d.ID) {
			fail("duty id %q is not a lowercase slug", d.ID)
		}
		if duties[d.ID] {
			fail("duplicate duty %q", d.ID)
		}
		duties[d.ID] = true
		p, ok := profiles[d.ProfileID]
		if !ok {
			fail("duty %q uses unknown profile %q", d.ID, d.ProfileID)
			continue
		}
		if d.Cadence < p.MaxDuration || d.Cadence < time.Second {
			fail("duty %q: cadence %v must be at least 1s and at least the profile's max_duration %v", d.ID, d.Cadence, p.MaxDuration)
		}
	}
	if err := library.Library(c.Library).Check(func(id string) bool {
		_, own := profiles[id]
		_, built := finder.Recipe(id)
		return own || built
	}); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

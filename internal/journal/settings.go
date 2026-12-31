package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/profile"
)

const (
	keyExpectedSerial   = "expected_serial"
	keyHardwareDefaults = "hardware_defaults"
	keyAgentAccess      = "agent_access"
	keyVoice            = "voice"
	keyResearch         = "research"
	keyToolServers      = "tool_servers"
)

const setMetaSQL = `INSERT INTO station_meta (key, value) VALUES (?, ?) ON CONFLICT DO UPDATE SET value = excluded.value`

// text returns a value from station_meta, or "" if it was never set.
func text(ctx context.Context, q rowQuerier, key string) (string, error) {
	var v string
	err := q.QueryRowContext(ctx, `SELECT value FROM station_meta WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return v, err
}

// ExpectedSerial returns the only receiver this station accepts, or "" if none has worked
// yet.
func (r *Reader) ExpectedSerial(ctx context.Context) (string, error) {
	return text(ctx, r.db, keyExpectedSerial)
}

// ExpectSerial makes a receiver the only one that is accepted. by is nobody if the station
// decided so itself, because it was the first that worked.
func (j *Journal) ExpectSerial(ctx context.Context, now time.Time, by authority.Attribution, serial string) error {
	return j.write(ctx, now, func(w writer) error {
		old, err := text(ctx, w.tx, keyExpectedSerial)
		if err != nil || old == serial {
			return err
		}
		if err := w.exec(setMetaSQL, keyExpectedSerial, serial); err != nil {
			return err
		}
		data := map[string]any{"expected_serial": serial}
		if old != "" {
			data["previous_serial"] = old
		}
		return w.event("receiver.expected_changed", ref{who: by}, data)
	})
}

// HardwareDefaults returns the gains that new profiles start with.
func (r *Reader) HardwareDefaults(ctx context.Context) (profile.Gains, error) {
	g := profile.Gains{LNAGainDB: profile.DefaultLNAGainDB, VGAGainDB: profile.DefaultVGAGainDB}
	raw, err := text(ctx, r.db, keyHardwareDefaults)
	if err != nil || raw == "" {
		return g, err
	}
	return g, json.Unmarshal([]byte(raw), &g)
}

// SetHardwareDefaults changes the gains that new profiles start with.
func (j *Journal) SetHardwareDefaults(ctx context.Context, now time.Time, by authority.Attribution, g profile.Gains) error {
	return j.write(ctx, now, func(w writer) error {
		if err := w.exec(setMetaSQL, keyHardwareDefaults, marshal(g)); err != nil {
			return err
		}
		return w.event("hardware_defaults.changed", ref{who: by}, map[string]any{
			"lna_gain_db": g.LNAGainDB, "vga_gain_db": g.VGAGainDB, "amp_enabled": g.AmpEnabled, "bias_tee_enabled": g.BiasTeeEnabled,
		})
	})
}

// storedAccess is like storedUI: an edit of the config is newer than an older change.
type storedAccess struct{ Configured, Setting bool }

// SetAgentAccess turns the endpoint for agents on or off, whatever the config says.
func (j *Journal) SetAgentAccess(ctx context.Context, now time.Time, by authority.Attribution, configured, setting bool) error {
	return j.setSwitch(ctx, now, by, keyAgentAccess, configured, setting, "agent_access.changed", "mcp")
}

// SetVoice turns speech on or off, whatever the config says.
func (j *Journal) SetVoice(ctx context.Context, now time.Time, by authority.Attribution, configured, setting bool) error {
	return j.setSwitch(ctx, now, by, keyVoice, configured, setting, "voice.changed", "on")
}

func (j *Journal) setSwitch(ctx context.Context, now time.Time, by authority.Attribution, key string, configured, setting bool, event, field string) error {
	return j.write(ctx, now, func(w writer) error {
		if err := w.exec(setMetaSQL, key, marshal(storedAccess{configured, setting})); err != nil {
			return err
		}
		return w.event(event, ref{who: by}, map[string]any{field: setting})
	})
}

// AgentAccess returns whether the endpoint for agents is on, given what the config says.
func (r *Reader) AgentAccess(ctx context.Context, configured bool) (bool, error) {
	return r.switched(ctx, keyAgentAccess, configured)
}

// Voice returns whether speech is on, given what the config says.
func (r *Reader) Voice(ctx context.Context, configured bool) (bool, error) {
	return r.switched(ctx, keyVoice, configured)
}

func (r *Reader) switched(ctx context.Context, key string, configured bool) (bool, error) {
	raw, err := text(ctx, r.db, key)
	if err != nil || raw == "" {
		return configured, err
	}
	var s storedAccess
	if err := json.Unmarshal([]byte(raw), &s); err != nil || s.Configured != configured {
		return configured, err
	}
	return s.Setting, nil
}

// storedResearch is like storedAccess.
type storedResearch struct{ Configured, Setting []string }

// SetResearch chooses where on the internet the local agent may search, whatever the config says.
func (j *Journal) SetResearch(ctx context.Context, now time.Time, by authority.Attribution, configured, setting []string) error {
	return j.write(ctx, now, func(w writer) error {
		if err := w.exec(setMetaSQL, keyResearch, marshal(storedResearch{configured, setting})); err != nil {
			return err
		}
		return w.event("research.changed", ref{who: by}, map[string]any{"services": setting})
	})
}

// Research returns where the local agent may search, given what the config says.
func (r *Reader) Research(ctx context.Context, configured []string) ([]string, error) {
	raw, err := text(ctx, r.db, keyResearch)
	if err != nil || raw == "" {
		return configured, err
	}
	var s storedResearch
	if err := json.Unmarshal([]byte(raw), &s); err != nil || !slices.Equal(s.Configured, configured) {
		return configured, err
	}
	return s.Setting, nil
}

// SetToolServers keeps the owner's tool servers, as JSON. what is registered, removed or tools, and
// empty if nobody changed anything: then a look found other tools.
func (j *Journal) SetToolServers(ctx context.Context, now time.Time, by authority.Attribution, all any, name, what string) error {
	return j.write(ctx, now, func(w writer) error {
		if err := w.exec(setMetaSQL, keyToolServers, marshal(all)); err != nil || what == "" {
			return err
		}
		return w.event("tool_server.changed", ref{who: by}, map[string]any{"tool_server": name, "change": what})
	})
}

// ToolServers reads them into all, which stays as it is if there are none.
func (r *Reader) ToolServers(ctx context.Context, all any) error {
	raw, err := text(ctx, r.db, keyToolServers)
	if err != nil || raw == "" {
		return err
	}
	return json.Unmarshal([]byte(raw), all)
}

package api

import (
	"math"
	"net/http"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/devicecert"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/profile"
)

func clientJSON(c journal.Client) object {
	o := object{"id": c.ID, "name": c.Name, "kind": c.Kind, "scopes": c.Scopes, "profiles": c.Profiles, "state": "active"}
	if c.Revoked {
		o["state"] = "revoked"
	}
	if c.CodeUntil > 0 && !c.Revoked {
		o["code_until"] = journal.Stamp(c.CodeUntil)
	}
	set(o, "level", authority.LevelOf(c.Scopes))
	return o
}

// configuration shows the settings that no other operation does. Secrets and file paths
// are left out by listing what is shown, not what is hidden.
func (s *Server) configuration(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	n := s.cfg.Network
	network := object{"open": n.Listen != "", "tls": n.TLSCert != "", "mcp": (n.Listen != "" || n.DirectListen != "") && s.source.Live().AgentAccess}
	set(network, "listen", n.Listen)
	if len(n.Addresses) > 0 {
		network["addresses"] = n.Addresses
	}
	if n.DirectListen != "" {
		direct := object{"listen": n.DirectListen, "addresses": n.DirectAddresses()}
		set(direct, "certificate_sha256", devicecert.Fingerprint(s.cfg.DataDir))
		network["direct"] = direct
	}
	return object{
		"station_id": s.cfg.StationID, "mode": s.cfg.Mode, "log_level": s.cfg.LogLevel,
		"heartbeat_seconds": s.cfg.Heartbeat.Seconds(), "retention_interval_seconds": s.cfg.Retention.Interval.Seconds(),
		"network": network, "policy": object{"allow_manual_overrides": s.cfg.Policy.AllowManualOverrides, "follow_up_depth": s.cfg.Policy.FollowUpDepth()},
		"live": object{
			"max_session_seconds": s.source.Live().Limits.Of(limits.LiveSession), "unattended_seconds": s.source.Live().Limits.Of(limits.LiveUnattended),
		},
		"ui": uiJSON(s.source.Live().UI),
	}, nil
}

func (s *Server) clients(r *http.Request) (any, error) {
	found, err := s.journal.Clients(r.Context())
	if err != nil {
		return nil, err
	}
	items := []object{}
	for _, c := range found {
		item := clientJSON(c)
		if at, ok := s.used.of(c.ID); ok {
			item["last_used_at"] = journal.Stamp(at)
		}
		items = append(items, item)
	}
	return object{"clients": items}, nil
}

func (o operations) enroll(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Name     *string            `json:"name"`
		Kind     *authority.Kind    `json:"kind"`
		Level    *string            `json:"level"`
		Scopes   *[]authority.Scope `json:"scopes"`
		Profiles *[]string          `json:"profiles"`
		OneTime  bool               `json:"one_time"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	c := journal.Client{Name: f.slug("name", b.Name), Kind: given(f, "kind", b.Kind), Scopes: []authority.Scope{}, Profiles: []string{}}
	switch c.Kind {
	case authority.Broker, authority.Standalone:
		f.check((b.Level == nil) != (b.Scopes == nil), "give either level or scopes")
		if b.Level == nil {
			c.Scopes, c.Profiles = f.scopes(b.Scopes, authority.ClientScopes), f.profiles(b.Profiles)
			break
		}
		var known bool
		c.Scopes, known = authority.LevelScopes(*b.Level)
		f.check(known, "there is no level %q", *b.Level)
		if b.Profiles == nil {
			every := o.everyProfile()
			b.Profiles = &every
		}
		c.Profiles = f.profiles(b.Profiles)
	case authority.Owner:
		f.check(b.Level == nil && (b.Scopes == nil || len(*b.Scopes) == 0) && (b.Profiles == nil || len(*b.Profiles) == 0),
			"an owner has no level, scopes or profiles: nothing limits it")
	default:
		f.check(false, "kind must be broker, standalone or owner")
	}
	if f.err != nil {
		return nil, f.err
	}
	c, secret, err := o.control.Enroll(r.Context(), p, c, b.OneTime)
	if err != nil {
		return nil, err
	}
	out := clientJSON(c)
	out["secret"] = secret
	if b.OneTime && c.Kind != authority.Owner {
		if out["links"], err = o.deviceLinks("device", secret); err != nil {
			return nil, err
		}
	}
	return &reply{http.StatusCreated, out}, nil
}

func (o operations) revokeClient(r *http.Request, p authority.Principal) (any, error) {
	c, err := o.control.RevokeClient(r.Context(), p, r.PathValue("client_id"))
	if err != nil {
		return nil, err
	}
	return clientJSON(c), nil
}

func (o operations) putDuty(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		ProfileID *string  `json:"profile_id"`
		Cadence   *float64 `json:"cadence_seconds"`
		Receiver  *string  `json:"receiver_id"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f, id := &fields{}, r.PathValue("duty_id")
	f.check(profile.ValidSlug(id), "duty_id must be a lowercase slug")
	seconds := given(f, "cadence_seconds", b.Cadence)
	f.check(seconds >= 1 && seconds <= 31_536_000, "cadence_seconds must be 1 to 31536000")
	d := config.Duty{
		ID: id, ProfileID: f.slug("profile_id", b.ProfileID),
		Cadence: time.Duration(math.Round(seconds*1000)) * time.Millisecond,
	}
	if b.Receiver != nil {
		d.ReceiverID = f.slug("receiver_id", b.Receiver)
	}
	if f.err != nil {
		return nil, f.err
	}
	if err := o.control.PutDuty(r.Context(), p, d); err != nil {
		return nil, err
	}
	stored, err := o.journal.Duties(r.Context())
	if err != nil {
		return nil, err
	}
	for _, d := range stored {
		if d.ID == id {
			return dutyJSON(d, o.source.Live().NowMS), nil
		}
	}
	return nil, journal.ErrNotFound
}

func (o operations) deleteDuty(r *http.Request, p authority.Principal) (any, error) {
	if err := o.control.RetireDuty(r.Context(), p, r.PathValue("duty_id")); err != nil {
		return nil, err
	}
	return &reply{status: http.StatusNoContent}, nil
}

func (o operations) putRetention(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Spectra      *int64 `json:"spectra_seconds"`
		Observations *int64 `json:"observations_seconds"`
		Events       *int64 `json:"events_seconds"`
		Audio        *int64 `json:"audio_seconds"`
		AudioBytes   *int64 `json:"audio_max_bytes"`
		Video        *int64 `json:"video_seconds"`
		VideoBytes   *int64 `json:"video_max_bytes"`
		Discussions  *int64 `json:"discussions_seconds"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	const century = 3_153_600_000
	keep := config.Retention{
		Spectra:      time.Duration(f.integer("spectra_seconds", b.Spectra, 1, century)) * time.Second,
		Observations: time.Duration(f.integer("observations_seconds", b.Observations, 1, century)) * time.Second,
		Events:       time.Duration(f.integer("events_seconds", b.Events, 1, century)) * time.Second,
	}
	// Clients from before there was sound, video or discussions do not send these, and must not change them.
	if b.Audio != nil {
		keep.Audio = time.Duration(f.integer("audio_seconds", b.Audio, 1, century)) * time.Second
	}
	if b.AudioBytes != nil {
		keep.AudioMaxBytes = f.integer("audio_max_bytes", b.AudioBytes, config.MinAudioBytes, config.MaxAudioBytes)
	}
	if b.Video != nil {
		keep.Video = time.Duration(f.integer("video_seconds", b.Video, 1, century)) * time.Second
	}
	if b.VideoBytes != nil {
		keep.VideoMaxBytes = f.integer("video_max_bytes", b.VideoBytes, config.MinVideoBytes, config.MaxAudioBytes)
	}
	if b.Discussions != nil {
		keep.Discussions = time.Duration(f.integer("discussions_seconds", b.Discussions, 1, century)) * time.Second
	}
	f.check(keep.Spectra <= keep.Observations, "spectra_seconds must not be longer than observations_seconds")
	if f.err != nil {
		return nil, f.err
	}
	if err := o.control.SetRetention(r.Context(), p, keep); err != nil {
		return nil, err
	}
	return o.retention(r)
}

func (o operations) hold(r *http.Request, p authority.Principal) (any, error) {
	if err := o.control.Hold(r.Context(), p); err != nil {
		return nil, err
	}
	return o.station(r)
}

func (o operations) release(r *http.Request, p authority.Principal) (any, error) {
	if err := o.control.Release(r.Context(), p); err != nil {
		return nil, err
	}
	return o.station(r)
}

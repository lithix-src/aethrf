package journal

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// ErrKeyReused means an idempotency key was already used for a different request.
var ErrKeyReused = errors.New("this Idempotency-Key was used for a different request")

// Request identifies one request that must take effect at most once.
type Request struct {
	Principal string
	Key       string
	Hash      []byte
}

// Replay returns the ID of what an earlier, identical request created, or "" if there
// was none.
func (r *Reader) Replay(ctx context.Context, q Request) (string, error) {
	var hash []byte
	var id string
	err := r.db.QueryRowContext(ctx, `SELECT request_hash, resource_id FROM idempotency_keys WHERE principal = ? AND key = ?`, q.Principal, q.Key).Scan(&hash, &id)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return "", nil
	case err != nil:
		return "", err
	case !bytes.Equal(hash, q.Hash):
		return "", ErrKeyReused
	}
	return id, nil
}

func (w writer) remember(q Request, id string) error {
	return w.exec(`INSERT INTO idempotency_keys (principal, key, request_hash, resource_id, created_at) VALUES (?, ?, ?, ?, ?)`,
		q.Principal, q.Key, q.Hash, id, w.now)
}

// Grant is a short-lived permission that a broker or an owner gave to an agent.
type Grant struct {
	ID        string
	Who       authority.Attribution
	Scopes    []authority.Scope
	Profiles  []string
	MaxJobs   int64
	JobsUsed  int64
	ExpiresAt int64
	Revoked   bool
}

// State is the grant's state at a time.
func (g Grant) State(now int64) string {
	switch {
	case g.Revoked:
		return "revoked"
	case now >= g.ExpiresAt:
		return "expired"
	case g.JobsUsed >= g.MaxJobs && slices.Contains(g.Scopes, authority.Submit):
		return "exhausted"
	}
	return "active"
}

func (g Grant) event(w writer, kind string) error {
	return w.event(kind, ref{who: g.Who}, map[string]any{
		"grant_id": g.ID, "scopes": g.Scopes, "profiles": g.Profiles, "max_jobs": g.MaxJobs,
	})
}

const grantColumns = `id, client_id, agent_id, team_id, run_id, scopes, profiles, max_jobs, jobs_used, expires_at, revoked_at IS NOT NULL`

func scanGrant(row interface{ Scan(...any) error }) (Grant, error) {
	var g Grant
	var scopes, profiles string
	err := row.Scan(&g.ID, &g.Who.ClientID, &g.Who.AgentID, &g.Who.TeamID, &g.Who.RunID, &scopes, &profiles,
		&g.MaxJobs, &g.JobsUsed, &g.ExpiresAt, &g.Revoked)
	if err != nil {
		return g, missing(err)
	}
	g.Who.GrantID = g.ID
	return g, errors.Join(json.Unmarshal([]byte(scopes), &g.Scopes), json.Unmarshal([]byte(profiles), &g.Profiles))
}

// Grant returns one grant.
func (r *Reader) Grant(ctx context.Context, id string) (Grant, error) {
	return scanGrant(r.db.QueryRowContext(ctx, `SELECT `+grantColumns+` FROM grants WHERE id = ?`, id))
}

// Grants lists up to limit grants: those that have not ended first, the last to end on top.
func (r *Reader) Grants(ctx context.Context, now int64, limit int) ([]Grant, error) {
	out, _, err := list(ctx, r.db, `SELECT `+grantColumns+` FROM grants ORDER BY (revoked_at IS NULL AND expires_at > ?) DESC, expires_at DESC, id LIMIT ?`,
		[]any{now}, limit, func(rows *sql.Rows) (Grant, error) { return scanGrant(rows) })
	return out, err
}

// Mint stores a grant and the hash of its token, and returns it with its ID.
func (j *Journal) Mint(ctx context.Context, now time.Time, q Request, g Grant, ttl time.Duration, hash []byte) (Grant, error) {
	g.ID, g.ExpiresAt = newID("grt"), now.Add(ttl).UnixMilli()
	g.Who.GrantID = g.ID
	err := j.write(ctx, now, func(w writer) error {
		err := w.exec(`INSERT INTO grants (id, client_id, agent_id, team_id, run_id, scopes, profiles, max_jobs, token_hash, minted_at, expires_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			g.ID, g.Who.ClientID, g.Who.AgentID, g.Who.TeamID, g.Who.RunID, marshal(g.Scopes), marshal(g.Profiles), g.MaxJobs, hash, w.now, g.ExpiresAt)
		if err != nil {
			return err
		}
		if err := w.remember(q, g.ID); err != nil {
			return err
		}
		return g.event(w, "grant.minted")
	})
	return g, err
}

// RevokeGrant ends a grant and all of its work, at once.
func (j *Journal) RevokeGrant(ctx context.Context, now time.Time, id string) (Grant, error) {
	var g Grant
	err := j.write(ctx, now, func(w writer) (err error) {
		if g, err = scanGrant(w.tx.QueryRowContext(ctx, `SELECT `+grantColumns+` FROM grants WHERE id = ?`, id)); err != nil || g.Revoked {
			return err
		}
		g.Revoked = true
		if err := w.exec(`UPDATE grants SET revoked_at = ? WHERE id = ?`, w.now, id); err != nil {
			return err
		}
		if err := w.withdraw("grant_revoked", `grant_id = ?`, id); err != nil {
			return err
		}
		return g.event(w, "grant.revoked")
	})
	return g, err
}

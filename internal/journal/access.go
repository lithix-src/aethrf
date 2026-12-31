package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// ErrUnauthenticated means a credential is unknown, expired or revoked. Callers must not
// learn which.
var ErrUnauthenticated = errors.New("no valid credential")

// ErrNameTaken means an active client already has this name.
var ErrNameTaken = errors.New("an active client already has this name")

// Client is an enrolled broker, standalone client or remote owner.
type Client struct {
	ID       string
	Name     string
	Kind     authority.Kind
	Scopes   []authority.Scope
	Profiles []string
	Revoked  bool
	// CodeUntil is when its one-time code ends, or 0 if it has none or someone used it.
	CodeUntil int64
}

func (c Client) event(w writer, kind string) error {
	return w.event(kind, ref{who: authority.Attribution{ClientID: c.ID}}, map[string]any{"name": c.Name, "kind": c.Kind})
}

func marshal(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("marshal %T: %v", v, err)) // Only plain lists and structs get here.
	}
	return string(raw)
}

const clientColumns = `id, name, kind, scopes, profiles, revoked_at IS NOT NULL,
	CASE WHEN secret_hash = code_hash THEN code_until ELSE 0 END`

func scanClient(row interface{ Scan(...any) error }) (Client, error) {
	var c Client
	var scopes, profiles string
	if err := row.Scan(&c.ID, &c.Name, &c.Kind, &scopes, &profiles, &c.Revoked, &c.CodeUntil); err != nil {
		return c, missing(err)
	}
	return c, errors.Join(json.Unmarshal([]byte(scopes), &c.Scopes), json.Unmarshal([]byte(profiles), &c.Profiles))
}

// Clients lists every client ever enrolled, active ones first.
func (r *Reader) Clients(ctx context.Context) ([]Client, error) {
	out, _, err := list(ctx, r.db, `SELECT `+clientColumns+` FROM clients ORDER BY revoked_at IS NOT NULL, name, enrolled_at LIMIT ?`,
		nil, 1_000_000, func(rows *sql.Rows) (Client, error) { return scanClient(rows) })
	return out, err
}

// Client returns one client.
func (r *Reader) Client(ctx context.Context, id string) (Client, error) {
	return scanClient(r.db.QueryRowContext(ctx, `SELECT `+clientColumns+` FROM clients WHERE id = ?`, id))
}

// Enroll stores a client and the hash of its secret, and returns it with its ID. With CodeUntil the
// secret is a one-time code.
func (j *Journal) Enroll(ctx context.Context, now time.Time, c Client, hash []byte) (Client, error) {
	c.ID = newID("cli")
	err := j.write(ctx, now, func(w writer) error {
		var taken bool
		if err := w.tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM clients WHERE name = ? AND revoked_at IS NULL)`, c.Name).Scan(&taken); err != nil {
			return err
		}
		if taken {
			return ErrNameTaken
		}
		err := w.exec(`INSERT INTO clients (id, name, kind, scopes, profiles, secret_hash, enrolled_at, code_hash, code_until)
			VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, CASE WHEN ?8 > 0 THEN ?6 END, NULLIF(?8, 0))`,
			c.ID, c.Name, c.Kind, marshal(c.Scopes), marshal(c.Profiles), hash, w.now, c.CodeUntil)
		if err != nil {
			return err
		}
		return c.event(w, "client.enrolled")
	})
	return c, err
}

// RevokeClient ends a client, every grant it minted, and all of their work, at once.
func (j *Journal) RevokeClient(ctx context.Context, now time.Time, id string) (Client, error) {
	var c Client
	err := j.write(ctx, now, func(w writer) (err error) {
		if c, err = scanClient(w.tx.QueryRowContext(ctx, `SELECT `+clientColumns+` FROM clients WHERE id = ?`, id)); err != nil || c.Revoked {
			return err
		}
		c.Revoked = true
		if err := w.exec(`UPDATE clients SET revoked_at = ? WHERE id = ?`, w.now, id); err != nil {
			return err
		}
		if err := w.exec(`UPDATE grants SET revoked_at = ? WHERE client_id = ? AND revoked_at IS NULL`, w.now, id); err != nil {
			return err
		}
		if err := errors.Join(w.exec(`DELETE FROM root_keys WHERE client_id = ?`, id), w.exec(`DELETE FROM login_devices WHERE client_id = ?`, id),
			w.exec(`DELETE FROM trusted_devices WHERE client_id = ?`, id)); err != nil {
			return err
		}
		if err := w.withdraw("client_revoked", `client_id = ?`, id); err != nil {
			return err
		}
		return c.event(w, "client.revoked")
	})
	return c, err
}

// Authenticate finds who a credential belongs to, by its hash. A one-time code belongs to nobody who may do
// anything but use it.
func (r *Reader) Authenticate(ctx context.Context, hash []byte, now int64) (authority.Principal, error) {
	var p authority.Principal
	var scopes, profiles string
	err := r.db.QueryRowContext(ctx, `SELECT kind, id, '', '', '', '', scopes, profiles FROM clients WHERE secret_hash = ?1 AND code_hash IS NOT ?1 AND revoked_at IS NULL
		UNION ALL
		SELECT 'code', id, '', '', '', '', '[]', '[]' FROM clients WHERE code_hash = ?1
		UNION ALL
		SELECT 'agent', client_id, id, agent_id, team_id, run_id, scopes, profiles FROM grants
		WHERE token_hash = ?1 AND revoked_at IS NULL AND expires_at > ?2`, hash, now).
		Scan(&p.Kind, &p.ClientID, &p.GrantID, &p.AgentID, &p.TeamID, &p.RunID, &scopes, &profiles)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrUnauthenticated
	}
	if err != nil {
		return p, err
	}
	return p, errors.Join(json.Unmarshal([]byte(scopes), &p.Scopes), json.Unmarshal([]byte(profiles), &p.Profiles))
}

// StillValid checks that a caller's credential has not ended since it was authenticated.
func (r *Reader) StillValid(ctx context.Context, p authority.Principal, now int64) error {
	var ok bool
	var err error
	switch {
	case p.Local, p.Kind == authority.Code: // UseCode says what is wrong with a code.
		return nil
	case p.GrantID != "":
		err = r.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM grants WHERE id = ? AND revoked_at IS NULL AND expires_at > ?)`, p.GrantID, now).Scan(&ok)
	default:
		err = r.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM clients WHERE id = ? AND revoked_at IS NULL)`, p.ClientID).Scan(&ok)
	}
	if err == nil && !ok {
		return ErrUnauthenticated
	}
	return err
}

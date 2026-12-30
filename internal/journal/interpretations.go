package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// MostInterpretations is how many one record can have.
const MostInterpretations = 20

// ErrFull means that a record has as many interpretations as it can.
var ErrFull = errors.New("the record has as many interpretations as it can")

// Interpretation is what someone made of a record. It is no evidence.
type Interpretation struct {
	ID, ObservationID string
	// Origin is the same for the same thing kept twice.
	Origin    string
	Author    string
	CreatedAt int64
	Body      []byte // In the form of the contract, without what is here.
	FollowUps []FollowUp
	Who       authority.Attribution
}

// FollowUp is a scan that an interpretation recommends.
type FollowUp struct {
	ProfileID string         `json:"profile_id"`
	Title     string         `json:"title"`
	Range     *profile.Range `json:"range,omitempty"`
	Why       string         `json:"why"`
}

// Asks is whether a scan with these settings is the one that is recommended, as it is recommended.
func (f FollowUp) Asks(profileID string, o *profile.Overrides) bool {
	if f.ProfileID != profileID {
		return false
	}
	settings := profile.Overrides{}
	if o != nil {
		settings = *o
	}
	if (settings.Range == nil) != (f.Range == nil) || f.Range != nil && *settings.Range != *f.Range {
		return false
	}
	settings.Range = nil
	return settings == profile.Overrides{}
}

const interpretationColumns = `id, observation_id, origin, author, created_at, body_json, follow_ups_json, ` + whoColumns

func scanInterpretation(row interface{ Scan(...any) error }) (v Interpretation, err error) {
	var follow string
	err = row.Scan(&v.ID, &v.ObservationID, &v.Origin, &v.Author, &v.CreatedAt, &v.Body, &follow,
		&v.Who.ClientID, &v.Who.GrantID, &v.Who.AgentID, &v.Who.TeamID, &v.Who.RunID)
	if err == nil {
		err = json.Unmarshal([]byte(follow), &v.FollowUps)
	}
	return v, err
}

// Interpretations returns those of a record, newest first.
func (r *Reader) Interpretations(ctx context.Context, observationID string) ([]Interpretation, error) {
	if _, err := r.Observation(ctx, observationID); err != nil {
		return nil, err
	}
	out, _, err := list(ctx, r.db, `SELECT `+interpretationColumns+` FROM interpretations WHERE observation_id = ? ORDER BY created_at DESC, rowid DESC LIMIT ?`,
		[]any{observationID}, math.MaxInt32, func(rows *sql.Rows) (Interpretation, error) { return scanInterpretation(rows) })
	return out, err
}

// Interpretation returns one.
func (r *Reader) Interpretation(ctx context.Context, id string) (Interpretation, error) {
	v, err := scanInterpretation(r.db.QueryRowContext(ctx, `SELECT `+interpretationColumns+` FROM interpretations WHERE id = ?`, id))
	return v, missing(err)
}

// ApprovedBy returns the jobs that someone requested because an interpretation recommends them,
// newest first.
func (r *Reader) ApprovedBy(ctx context.Context, interpretationID string) ([]Job, error) {
	out, _, err := list(ctx, r.db, `SELECT `+jobColumns+` FROM jobs WHERE interpretation_id = ? AND state <> 'declined' ORDER BY requested_at DESC, seq DESC LIMIT ?`,
		[]any{interpretationID}, math.MaxInt32, func(rows *sql.Rows) (Job, error) { return scanJob(rows) })
	return out, err
}

// PutInterpretation keeps one. If the same was kept before, it returns that and added is false.
// The event about it does not hold what it says.
func (j *Journal) PutInterpretation(ctx context.Context, now time.Time, v Interpretation) (id string, added bool, err error) {
	id = newID("int")
	err = j.write(ctx, now, func(w writer) error {
		var before string
		var kept int
		err := w.tx.QueryRowContext(w.ctx, `SELECT COALESCE(MAX(CASE WHEN origin = ? THEN id END), ''), COUNT(*) FROM interpretations WHERE observation_id = ?`,
			v.Origin, v.ObservationID).Scan(&before, &kept)
		switch {
		case err != nil:
			return err
		case before != "":
			id = before
			return nil
		case kept >= MostInterpretations:
			return ErrFull
		}
		// Retention may have removed the record since it was read.
		n, err := w.changed(`INSERT INTO interpretations (id, observation_id, origin, author, created_at, body_json, follow_ups_json, client_id, grant_id, agent_id, team_id, run_id)
			SELECT ?, id, ?, ?, ?, ?, ?, ?, ?, ?, ?, ? FROM observations WHERE id = ?`,
			id, v.Origin, v.Author, w.now, string(v.Body), marshal(append([]FollowUp{}, v.FollowUps...)),
			v.Who.ClientID, null(v.Who.GrantID), null(v.Who.AgentID), null(v.Who.TeamID), null(v.Who.RunID), v.ObservationID)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		added = true
		return w.event("interpretation.added", ref{observation: v.ObservationID, who: v.Who}, map[string]any{"interpretation_id": id, "author": v.Author})
	})
	return id, added, err
}

// RemoveInterpretation deletes one for good. The jobs that followed stay.
func (j *Journal) RemoveInterpretation(ctx context.Context, now time.Time, by authority.Attribution, v Interpretation) error {
	return j.write(ctx, now, func(w writer) error {
		n, err := w.changed(`DELETE FROM interpretations WHERE id = ?`, v.ID)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		return w.event("interpretation.removed", ref{observation: v.ObservationID, who: by}, map[string]any{"interpretation_id": v.ID})
	})
}

package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/dashboard"
	"github.com/lithix-src/aetherrf/internal/evidence"
)

// ErrUsualPage means that there is no view to go back from.
var ErrUsualPage = errors.New("the usual page is shown")

// Arranged is one change of the first page.
type Arranged struct {
	Position Position
	ID       string
	At       int64
	Action   string // set, back or reset.
	By       string // owner, login, agent or local_agent.
	ViewID   string // What is shown from then on. Empty for the usual page.
	View     *dashboard.View
	below    string
	Who      authority.Attribution
}

const arrangedColumns = `seq, id, at, action, by_whom, COALESCE(view_id, ''), request, COALESCE(below, ''), ` + whoColumns

func scanArranged(row interface{ Scan(...any) error }) (a Arranged, err error) {
	var asked sql.NullString
	err = row.Scan(&a.Position.Seq, &a.ID, &a.At, &a.Action, &a.By, &a.ViewID, &asked, &a.below,
		&a.Who.ClientID, &a.Who.GrantID, &a.Who.AgentID, &a.Who.TeamID, &a.Who.RunID)
	a.Position.Time = a.At
	if err == nil && asked.Valid {
		err = json.Unmarshal([]byte(asked.String), &a.View)
	}
	return a, err
}

// Shown returns how the view that is shown was set, or nil for the usual page.
func (r *Reader) Shown(ctx context.Context) (*Arranged, error) { return shown(ctx, r.db) }

func shown(ctx context.Context, q rowQuerier) (*Arranged, error) {
	a, err := scanArranged(q.QueryRowContext(ctx, `SELECT `+arrangedColumns+` FROM dashboard_changes WHERE action = 'set'
		AND view_id = (SELECT view_id FROM dashboard_changes WHERE seq = (SELECT MAX(seq) FROM dashboard_changes))`))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &a, err
}

// DashboardChanges lists them, newest first, and whether there are more.
func (r *Reader) DashboardChanges(ctx context.Context, p Page) ([]Arranged, bool, error) {
	var w where
	if p.Before != nil {
		w.add("seq < ?", p.Before.Seq) // The clock may have gone back, and the order of steps counts.
	}
	return list(ctx, r.db, `SELECT `+arrangedColumns+` FROM dashboard_changes`+w.String()+` ORDER BY seq DESC LIMIT ?`,
		w.args, p.Limit, func(rows *sql.Rows) (Arranged, error) { return scanArranged(rows) })
}

func (w writer) arrange(a Arranged) error {
	var asked any
	data := map[string]any{"action": a.Action}
	if a.View != nil {
		asked = marshal(a.View)
		panels := []dashboard.Name{}
		for _, p := range a.View.Panels {
			panels = append(panels, p.Panel)
		}
		data["panels"] = panels
	}
	if a.ViewID != "" {
		data["view_id"] = a.ViewID
	}
	if a.Action != "set" {
		asked = nil
	}
	err := w.exec(`INSERT INTO dashboard_changes (id, at, action, by_whom, view_id, request, below, client_id, grant_id, agent_id, team_id, run_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, newID("chg"), w.now, a.Action, a.By, null(a.ViewID), asked, null(a.below),
		null(a.Who.ClientID), null(a.Who.GrantID), null(a.Who.AgentID), null(a.Who.TeamID), null(a.Who.RunID))
	if err != nil {
		return err
	}
	return w.event("dashboard.changed", ref{who: a.Who}, data)
}

// Arrange shows a view and returns its ID. The one that is shown already stays.
func (j *Journal) Arrange(ctx context.Context, now time.Time, by string, who authority.Attribution, v dashboard.View) (id string, err error) {
	err = j.write(ctx, now, func(w writer) error {
		was, err := shown(ctx, w.tx)
		if err != nil {
			return err
		}
		below := ""
		if was != nil {
			if below = was.ViewID; was.View.Same(v) {
				id = below
				return nil
			}
		}
		id = newID("view")
		return w.arrange(Arranged{Action: "set", By: by, ViewID: id, View: &v, below: below, Who: who})
	})
	return id, err
}

// StepBack shows the view before the one that is shown, and returns its ID. That is empty for the
// usual page, which also comes if retention removed the view before.
func (j *Journal) StepBack(ctx context.Context, now time.Time, by string, who authority.Attribution) (id string, err error) {
	err = j.write(ctx, now, func(w writer) error {
		was, err := shown(ctx, w.tx)
		if err != nil {
			return err
		}
		if was == nil {
			return ErrUsualPage
		}
		step := Arranged{Action: "back", By: by, Who: who}
		before, err := scanArranged(w.tx.QueryRowContext(ctx, `SELECT `+arrangedColumns+` FROM dashboard_changes WHERE action = 'set' AND view_id = ?`, was.below))
		switch {
		case err == nil:
			step.ViewID, step.View = before.ViewID, before.View
		case !errors.Is(err, sql.ErrNoRows):
			return err
		}
		id = step.ViewID
		return w.arrange(step)
	})
	return id, err
}

// ShowUsualPage forgets the way back. Doing it twice changes nothing.
func (j *Journal) ShowUsualPage(ctx context.Context, now time.Time, by string, who authority.Attribution) error {
	return j.write(ctx, now, func(w writer) error {
		was, err := shown(ctx, w.tx)
		if err != nil || was == nil {
			return err
		}
		return w.arrange(Arranged{Action: "reset", By: by, Who: who})
	})
}

// pruneArranged removes old changes, but never what says what is shown now.
func (w writer) pruneArranged(cut int64) (int64, error) {
	return w.changed(`DELETE FROM dashboard_changes WHERE seq IN (SELECT seq FROM dashboard_changes WHERE at < ?
		AND seq < (SELECT MAX(seq) FROM dashboard_changes)
		AND NOT (action = 'set' AND view_id IS (SELECT view_id FROM dashboard_changes WHERE seq = (SELECT MAX(seq) FROM dashboard_changes))) LIMIT ?)`, cut, pruneBatch)
}

// Warned returns the newest records since a time in which someone listened to weather radio, whether
// or not anything was sent.
func (r *Reader) Warned(ctx context.Context, since int64, limit int) ([]Observation, error) {
	found, _, err := list(ctx, r.db, `SELECT `+observationColumns+` FROM observations WHERE alerts IS NOT NULL AND ended_at > ? AND started_at > ?
		ORDER BY started_at DESC, seq DESC LIMIT ?`, []any{since, since - longestSession.Milliseconds()}, limit, func(rows *sql.Rows) (Observation, error) { return scanObservation(rows) })
	return found, err
}

// LastScans returns the newest scan of each recipe that a duty repeats, of those since a time, newest
// first. Only what is repeated has something that is usual.
func (r *Reader) LastScans(ctx context.Context, since int64) ([]Observation, error) {
	found, _, err := list(ctx, r.db, `SELECT `+observationColumns+` FROM observations WHERE seq IN (
			SELECT (SELECT seq FROM observations AS o WHERE o.duty_id = d.id AND capture = ? AND spectrum_state = 'available' AND started_at > ?
				ORDER BY started_at DESC, seq DESC LIMIT 1) FROM duties AS d WHERE d.state = 'active')
		ORDER BY started_at DESC, seq DESC LIMIT ?`, []any{evidence.Scan, since}, 20, func(rows *sql.Rows) (Observation, error) { return scanObservation(rows) })
	return found, err
}

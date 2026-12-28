// Package journal is the station's durable memory: a SQLite database in WAL mode.
//
// Journal writes and belongs to the station alone. Reader only reads, on connections
// that SQLite itself holds to read-only, and is all the API ever gets.
package journal

import (
	"context"
	"crypto/rand"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	_ "modernc.org/sqlite" // Pure Go driver, so the station cross-compiles without cgo.

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/evidence"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Journal is the single writer.
type Journal struct {
	db      *sql.DB
	reader  *Reader
	mode    evidence.Mode
	session int64
}

// Path returns where the journal for a mode lives. Live and simulated evidence never
// share a directory.
func Path(dataDir string, mode evidence.Mode) string {
	dir := "live"
	if mode == evidence.ModeSimulation {
		dir = "simulation"
	}
	return filepath.Join(dataDir, dir, "journal.db")
}

// Open opens or creates the journal for a mode and brings its schema up to date.
func Open(ctx context.Context, dataDir string, mode evidence.Mode) (*Journal, error) {
	path := Path(dataDir, mode)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, err
	}
	// synchronous=FULL: an event that a client has seen must survive a power cut.
	db, err := connect(path, "auto_vacuum(INCREMENTAL)", "journal_mode(WAL)", "synchronous(FULL)", "foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	j := &Journal{db: db, mode: mode}
	if err := j.migrate(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("journal %s: %w", path, err), db.Close())
	}
	id, err := j.identify(ctx)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("journal %s: %w", path, err), db.Close())
	}
	rdb, err := connect(path, "query_only(1)")
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	rdb.SetMaxOpenConns(4)
	j.reader = &Reader{db: rdb, path: path, id: id}
	return j, nil
}

func connect(path string, pragmas ...string) (*sql.DB, error) {
	q := url.Values{"_pragma": append([]string{"busy_timeout(5000)"}, pragmas...)}
	return sql.Open("sqlite", (&url.URL{Scheme: "file", Path: path, RawQuery: q.Encode()}).String())
}

// Reader returns the read-only view.
func (j *Journal) Reader() *Reader { return j.reader }

// Close closes the database. It does not end the session.
func (j *Journal) Close() error { return errors.Join(j.reader.db.Close(), j.db.Close()) }

func (j *Journal) migrate(ctx context.Context) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	var version int
	if err := j.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version > len(files) {
		return fmt.Errorf("schema version %d is newer than this build, which knows %d", version, len(files))
	}
	for i := version; i < len(files); i++ {
		script, err := migrations.ReadFile(files[i])
		if err != nil {
			return err
		}
		err = inTx(ctx, j.db, func(tx *sql.Tx) error {
			missing, err := onlyMissing(ctx, tx, string(script))
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, missing); err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", i+1))
			return err
		})
		if err != nil {
			return fmt.Errorf("%s: %w", files[i], err)
		}
	}
	return nil
}

var newColumn = regexp.MustCompile(`(?m)^ALTER TABLE (\w+) ADD COLUMN (\w+) [^;]*;`)

// onlyMissing leaves out columns that the journal already has, because SQLite has no
// ADD COLUMN IF NOT EXISTS. So a migration that ran before can run again.
func onlyMissing(ctx context.Context, tx *sql.Tx, script string) (string, error) {
	var first error
	out := newColumn.ReplaceAllStringFunc(script, func(statement string) string {
		name, there := newColumn.FindStringSubmatch(statement), false
		err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pragma_table_info(?) WHERE name = ?)`, name[1], name[2]).Scan(&there)
		first = errors.Join(first, err)
		if there {
			return ""
		}
		return statement
	})
	return out, first
}

// identify stamps a new journal with its mode and ID, and checks an existing one.
func (j *Journal) identify(ctx context.Context) (string, error) {
	var id string
	err := inTx(ctx, j.db, func(tx *sql.Tx) error {
		for key, value := range map[string]string{"mode": string(j.mode), "journal_id": strings.ToLower(rand.Text()[:12])} {
			if _, err := tx.ExecContext(ctx, `INSERT INTO station_meta (key, value) VALUES (?, ?) ON CONFLICT DO NOTHING`, key, value); err != nil {
				return err
			}
		}
		var mode string
		if err := tx.QueryRowContext(ctx, `SELECT value FROM station_meta WHERE key = 'mode'`).Scan(&mode); err != nil {
			return err
		}
		if mode != string(j.mode) {
			return fmt.Errorf("holds %s data and cannot be opened in %s mode", mode, j.mode)
		}
		return tx.QueryRowContext(ctx, `SELECT value FROM station_meta WHERE key = 'journal_id'`).Scan(&id)
	})
	return id, err
}

func inTx(ctx context.Context, db *sql.DB, f func(tx *sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := f(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// write runs one atomic change. Every write is also a proof of life at now.
func (j *Journal) write(ctx context.Context, now time.Time, f func(w writer) error) error {
	return inTx(ctx, j.db, func(tx *sql.Tx) error {
		w := writer{ctx: ctx, tx: tx, now: now.UnixMilli()}
		if err := f(w); err != nil {
			return err
		}
		return w.exec(`UPDATE station_sessions SET last_seen_at = ? WHERE id = ?`, w.now, j.session)
	})
}

type writer struct {
	ctx context.Context
	tx  *sql.Tx
	now int64
}

func (w writer) exec(stmt string, args ...any) error {
	_, err := w.tx.ExecContext(w.ctx, stmt, args...)
	return err
}

// changed runs a statement and returns how many rows it touched.
func (w writer) changed(stmt string, args ...any) (int64, error) {
	res, err := w.tx.ExecContext(w.ctx, stmt, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ref names what an event is about, and on whose behalf it happened.
type ref struct {
	job, observation, duty string
	who                    authority.Attribution
	radio                  string // Its ID goes in the data of the event. Empty if it is not about one.
}

func (w writer) event(kind string, about ref, data map[string]any) error {
	if about.radio != "" {
		data["receiver_id"] = about.radio
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return w.exec(`INSERT INTO events (type, occurred_at, job_id, observation_id, duty_id, client_id, grant_id, agent_id, team_id, run_id, data)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		kind, w.now, null(about.job), null(about.observation), null(about.duty), null(about.who.ClientID), null(about.who.GrantID),
		null(about.who.AgentID), null(about.who.TeamID), null(about.who.RunID), string(raw))
}

func null(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func newID(prefix string) string { return prefix + "_" + strings.ToLower(rand.Text()) }

// Stamp formats a time the way the contract does.
func Stamp(ms int64) string { return time.UnixMilli(ms).UTC().Format("2006-01-02T15:04:05.000Z") }

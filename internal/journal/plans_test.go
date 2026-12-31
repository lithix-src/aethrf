package journal

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/radios"
)

// A station keeps hundreds of thousands of records. What the page asks for all the time must find
// its rows through an index, or it becomes slower with every day. How SQLite goes about a query does
// not depend on what is stored, because the station never runs ANALYZE. So an empty journal shows it.
func TestNoFrequentQuestionReadsTheWholeJournal(t *testing.T) {
	ctx, now := t.Context(), time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	j, err := Open(ctx, filepath.Join(t.TempDir(), "journal.db"), evidence.ModeSimulation)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = j.Close() })
	seen := &queries{Connector: connector{j.db.Driver(), j.reader.path}}
	r, w := *j.reader, *j
	r.db, w.db = sql.OpenDB(seen), sql.OpenDB(seen)
	t.Cleanup(func() { _, _ = r.db.Close(), w.db.Close() })

	from, to := now.Add(-24*time.Hour), now
	since := []Since{{ReceiverID: radios.Main, MS: from.UnixMilli()}, {ReceiverID: "second", MS: to.UnixMilli()}}
	owner := authority.Principal{Kind: authority.Owner}
	page := Page{Limit: 50}
	about := func(f ObservationFilter) func() error {
		return func() error { _, _, err := r.Observations(ctx, f, page); return err }
	}
	jobs := func(state string) func() error {
		return func() error { _, _, err := r.Jobs(ctx, owner, state, "", page); return err }
	}
	for name, ask := range map[string]func() error{
		"waiting jobs":     jobs("queued"),
		"running jobs":     jobs("running"),
		"stopping jobs":    jobs("stopping"),
		"the queue":        func() error { _, err := r.Queue(ctx); return err },
		"looks":            func() error { _, err := r.Looks(ctx, since); return err },
		"what was heard":   func() error { _, err := r.Heard(ctx, since, [][2]int64{{88e6, 108e6}}); return err },
		"messages":         func() error { _, _, err := r.Readings(ctx, bands.ReadShips, 0, since); return err },
		"pictures":         func() error { _, _, err := r.PictureLooks(ctx, 437_550_000, since); return err },
		"levels":           func() error { _, err := r.LevelsOf(ctx, 98e6, from.UnixMilli(), to.UnixMilli(), ""); return err },
		"the newest looks": func() error { _, err := r.LastLooks(ctx, from.UnixMilli(), to.UnixMilli()); return err },
		"the newest reading": func() error {
			_, err := r.LastReading(ctx, bands.ReadShips, from.UnixMilli(), to.UnixMilli())
			return err
		},
		"records of a period":              about(ObservationFilter{From: &from, SignalType: "tv_broadcast"}),
		"scans that an answer recommended": func() error { _, err := r.ApprovedBy(ctx, "i"); return err },
		"what the first page shows":        func() error { _, err := r.Shown(ctx); return err },
		"scans of broadcasts":              func() error { _, err := r.Scans(ctx, since, [][2]int64{{470e6, 608e6}}); return err },
		"the scans of one kind": func() error {
			_, err := r.Scans(ctx, since, [][2]int64{{470e6, 608e6}}, "find-television-uhf")
			return err
		},
		"the newest look at each kind":   func() error { _, err := r.NewestBy(ctx, since, []string{"reception-check"}); return err },
		"what each look found":           func() error { _, err := r.Counts(ctx, since, "reception-check", 40, true); return err },
		"what was played":                func() error { _, err := r.Played(ctx, since); return err },
		"warnings":                       func() error { _, err := r.Warned(ctx, from.UnixMilli(), 20); return err },
		"the newest scans of duties":     func() error { _, err := r.LastScans(ctx, from.UnixMilli()); return err },
		"what the local agent remembers": func() error { _, err := r.Notes(ctx, Holder(owner)); return err },
		"earlier discussions":            func() error { _, err := r.Earlier(ctx, Holder(owner), "", 20); return err },
		"events of a few types": func() error {
			_, err := r.EventsOf(ctx, from.UnixMilli(), 20, "coverage.gap", "receiver.fault")
			return err
		},
		"who was heard in a week": func() error { _, err := r.HeardSince(ctx, bands.ReadShips, from.UnixMilli()); return err },
		"records with sound":      about(ObservationFilter{Audio: true}),
		"records with video":      about(ObservationFilter{Video: true}),
		"records with a photo":    about(ObservationFilter{Pictures: true}),
		"coverage": func() error {
			_, err := r.Coverage(ctx, from.UnixMilli(), to.UnixMilli(), to.UnixMilli(), "", "")
			return err
		},
		"the end of what a radio did": func() error {
			return w.write(ctx, now, func(w writer) error { return w.closeLeftovers(radios.Main) })
		},
		"an emergency stop": func() error {
			return w.write(ctx, now, func(w writer) error { return w.withdraw("emergency_stop", `state = 'running'`) })
		},
	} {
		seen.take()
		if err := ask(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		asked := seen.take()
		if len(asked) == 0 {
			t.Errorf("%s: no query was seen", name)
		}
		for _, q := range asked {
			for _, step := range steps(t, j.db, q) {
				if whole.MatchString(step) {
					t.Errorf("%s: %s\n%s", name, step, q.text)
				}
			}
		}
	}
}

// whole is how SQLite says that it reads all of a table that grows, in any order.
var whole = regexp.MustCompile(`^SCAN (observations|jobs|j|signals|observation_spectra|dashboard_changes|coverage_intervals|events|decoded_items|notes)\b`)

func steps(t *testing.T, db *sql.DB, q query) []string {
	t.Helper()
	args := make([]any, len(q.args))
	for i, a := range q.args {
		args[i] = a.Value
	}
	rows, err := db.QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+q.text, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var id, parent, unused int
		var step string
		if err := rows.Scan(&id, &parent, &unused, &step); err != nil {
			t.Fatal(err)
		}
		out = append(out, step)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

type query struct {
	text string
	args []driver.NamedValue
}

// queries is a connection to the journal that notes what is asked.
type queries struct {
	driver.Connector
	mu  sync.Mutex
	all []query
}

func (q *queries) take() []query {
	q.mu.Lock()
	defer q.mu.Unlock()
	all := q.all
	q.all = nil
	return all
}

func (q *queries) note(text string, args []driver.NamedValue) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if !strings.HasPrefix(text, "PRAGMA") {
		q.all = append(q.all, query{text, args})
	}
}

func (q *queries) Connect(ctx context.Context) (driver.Conn, error) {
	c, err := q.Connector.Connect(ctx)
	return noted{c, q}, err
}

type noted struct {
	driver.Conn
	to *queries
}

func (n noted) QueryContext(ctx context.Context, text string, args []driver.NamedValue) (driver.Rows, error) {
	n.to.note(text, args)
	return n.Conn.(driver.QueryerContext).QueryContext(ctx, text, args)
}

func (n noted) ExecContext(ctx context.Context, text string, args []driver.NamedValue) (driver.Result, error) {
	n.to.note(text, args)
	return n.Conn.(driver.ExecerContext).ExecContext(ctx, text, args)
}

func (n noted) BeginTx(ctx context.Context, o driver.TxOptions) (driver.Tx, error) {
	return n.Conn.(driver.ConnBeginTx).BeginTx(ctx, o)
}

type connector struct {
	driver driver.Driver
	path   string
}

func (c connector) Connect(context.Context) (driver.Conn, error) { return c.driver.Open(c.path) }
func (c connector) Driver() driver.Driver                        { return c.driver }

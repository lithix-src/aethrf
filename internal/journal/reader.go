package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/signals"
)

// ErrNotFound means there is no such record.
var ErrNotFound = errors.New("not found")

// ErrSpectrumExpired means retention removed the spectrum but kept the observation.
var ErrSpectrumExpired = errors.New("spectrum removed by retention")

// Reader answers questions about the past. It cannot write.
type Reader struct {
	db   *sql.DB
	path string
	id   string
}

// Ping checks that the journal can be read.
func (r *Reader) Ping(ctx context.Context) error {
	var one int
	return r.db.QueryRowContext(ctx, `SELECT 1 FROM station_meta LIMIT 1`).Scan(&one)
}

// SizeBytes returns the space the journal takes on disk.
func (r *Reader) SizeBytes() int64 {
	var total int64
	for _, suffix := range []string{"", "-wal"} {
		if info, err := os.Stat(r.path + suffix); err == nil {
			total += info.Size()
		}
	}
	return total
}

// Page selects part of a newest-first list. Before is where the last page ended.
type Page struct {
	Limit  int
	Before *Position
}

// Position identifies a row by time and insertion order.
type Position struct{ Time, Seq int64 }

// Observation is one stored observation with its provenance.
type Observation struct {
	Position       Position
	ID             string
	JobID          string
	DutyID         string
	StationID      string
	HardwareSerial string
	ReceiverID     string
	ReceptionID    string // Empty unless it was received together with others.
	ReceiverKind   radios.Kind
	Mode           evidence.Mode
	Profile        json.RawMessage
	Gains          profile.Gains
	ConfigSource   evidence.ConfigSource
	StartedAt      int64
	EndedAt        int64
	RecordedAt     int64
	Summary        *evidence.Summary
	SpectrumState  string
	Capture        evidence.Capture
	Sweeps         int  // That a live session averaged.
	Dropouts       *int // Nil if nobody knows.
	// Examined says that Signals is complete. Otherwise the spectrum expired too early.
	Examined   bool
	Signals    []signals.Signal
	Recordings []Recording
	Videos     []Video
	Pictures   []Picture
	Decoded    *Decoded // Nil unless it was made to read messages.
	// StationText is what an FM station said about itself. Nil if nobody looked for any.
	StationText *evidence.StationText
	Alerts      []evidence.Alert // Of weather radio. Nil if nobody listened to it.
	// Television is what a television channel sent. Nil if nobody looked for any.
	Television *evidence.Television
}

// ObservationFilter narrows a list. Zero values do not filter. An observation is in
// the window if any part of it is.
type ObservationFilter struct {
	From, To          *time.Time
	DutyID, ProfileID string
	ReceiverID        string
	ReceptionID       string
	SignalType        bands.Type
	// SignalHz keeps those with a signal in [0] up to and without [1].
	SignalHz *[2]int64
	// Spectrum and Audio keep what still holds one.
	Spectrum, Audio, Video, Pictures, StationText, Alerts bool
	// Decoded keeps what holds something that was read, of this kind.
	Decoded string
}

const observationColumns = `seq, id, job_id, COALESCE(duty_id, ''), station_id, hardware_serial, receiver_id, receiver_kind, mode, profile_json,
	lna_gain_db, vga_gain_db, amp_enabled, bias_tee_enabled, tuner_gain_tenths, config_source, started_at, ended_at, recorded_at,
	peak_db, peak_hz, median_db, spectrum_state, capture, COALESCE(averaged_sweeps, 0), dropouts, examined,
	decoded_kind, COALESCE(decoded_messages, 0), COALESCE(decoded_count, 0), COALESCE(decoded_once, 0), station_text, television, alerts, COALESCE(reception_id, ''),
	CASE decoded_kind WHEN 'devices' THEN (SELECT json_group_object(part, n) FROM
		(SELECT json_extract(data, '$.group') AS part, COUNT(*) AS n FROM decoded_items WHERE observation_seq = seq GROUP BY part)) END`

func scanObservation(row interface{ Scan(...any) error }) (Observation, error) {
	var o Observation
	var profileJSON string
	var peakDB, medianDB sql.NullFloat64
	var peakHz sql.NullInt64
	var kind, groups, said, tv, alerts sql.NullString
	var read Decoded
	err := row.Scan(&o.Position.Seq, &o.ID, &o.JobID, &o.DutyID, &o.StationID, &o.HardwareSerial, &o.ReceiverID, &o.ReceiverKind, &o.Mode, &profileJSON,
		&o.Gains.LNAGainDB, &o.Gains.VGAGainDB, &o.Gains.AmpEnabled, &o.Gains.BiasTeeEnabled, scanTuner{&o.Gains}, &o.ConfigSource,
		&o.StartedAt, &o.EndedAt, &o.RecordedAt, &peakDB, &peakHz, &medianDB, &o.SpectrumState,
		&o.Capture, &o.Sweeps, &o.Dropouts, &o.Examined,
		&kind, &read.Messages, &read.Count, &read.HeardOnce, &said, &tv, &alerts, &o.ReceptionID, &groups)
	o.Position.Time = o.StartedAt
	o.Profile = json.RawMessage(profileJSON)
	if peakDB.Valid {
		o.Summary = &evidence.Summary{PeakDB: peakDB.Float64, PeakHz: peakHz.Int64, MedianDB: medianDB.Float64}
	}
	if kind.Valid {
		read.Kind, o.Decoded = kind.String, &read
	}
	if said.Valid && err == nil {
		err = json.Unmarshal([]byte(said.String), &o.StationText)
	}
	if tv.Valid && err == nil {
		err = json.Unmarshal([]byte(tv.String), &o.Television)
	}
	if alerts.Valid && err == nil {
		err = json.Unmarshal([]byte(alerts.String), &o.Alerts)
	}
	if groups.Valid && err == nil {
		err = json.Unmarshal([]byte(groups.String), &read.Groups)
	}
	return o, err
}

// where collects conditions that are joined with AND.
type where struct {
	conds []string
	args  []any
}

func (w *where) add(cond string, args ...any) {
	w.conds = append(w.conds, cond)
	w.args = append(w.args, args...)
}

func (w *where) String() string {
	if len(w.conds) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(w.conds, " AND ")
}

func (f ObservationFilter) where(p Page) where {
	var w where
	if f.From != nil {
		// The second condition follows from the first. It lets SQLite start there, not at the oldest record.
		w.add("ended_at > ? AND started_at > ?", f.From.UnixMilli(), f.From.Add(-longestSession).UnixMilli())
	}
	if f.To != nil {
		w.add("started_at < ?", f.To.UnixMilli())
	}
	if f.DutyID != "" {
		w.add("duty_id = ?", f.DutyID)
	}
	if f.ProfileID != "" {
		w.add("profile_id = ?", f.ProfileID)
	}
	if f.ReceiverID != "" {
		w.add("receiver_id = ?", f.ReceiverID)
	}
	if f.ReceptionID != "" {
		w.add("reception_id = ?", f.ReceptionID)
	}
	if f.SignalType != "" {
		w.ofType(f.SignalType)
	}
	if f.SignalHz != nil {
		w.inRange(f.SignalHz[0], f.SignalHz[1])
	}
	if f.Spectrum {
		w.add("spectrum_state = 'available'")
	}
	if f.Audio {
		w.add("id IN (SELECT observation_id FROM recordings WHERE state = 'available')")
	}
	if f.Video {
		w.add("id IN (SELECT observation_id FROM videos WHERE state = 'available')")
	}
	if f.Pictures {
		w.add("id IN (SELECT observation_id FROM pictures)")
	}
	if f.StationText {
		w.add("(json_extract(station_text, '$.name') IS NOT NULL OR json_extract(station_text, '$.program_type') IS NOT NULL OR json_array_length(station_text, '$.texts') > 0)")
	}
	if f.Alerts {
		w.add("json_array_length(alerts) > 0")
	}
	if f.Decoded != "" {
		w.add("decoded_kind = ? AND decoded_count > 0", f.Decoded)
	}
	if p.Before != nil {
		w.add("(started_at, seq) < (?, ?)", p.Before.Time, p.Before.Seq)
	}
	return w
}

// Observations lists observations, newest first, and whether there are more.
func (r *Reader) Observations(ctx context.Context, f ObservationFilter, p Page) ([]Observation, bool, error) {
	w := f.where(p)
	found, more, err := list(ctx, r.db, `SELECT `+observationColumns+` FROM observations`+w.String()+` ORDER BY started_at DESC, seq DESC LIMIT ?`,
		w.args, p.Limit, func(rows *sql.Rows) (Observation, error) { return scanObservation(rows) })
	if err != nil {
		return nil, false, err
	}
	return found, more, r.attach(ctx, found)
}

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// list runs a query whose last parameter is a limit, and reports whether it was hit.
func list[T any](ctx context.Context, q querier, query string, args []any, limit int, scan func(*sql.Rows) (T, error)) ([]T, bool, error) {
	rows, err := q.QueryContext(ctx, query, append(args, limit+1)...)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = rows.Close() }()
	out := []T{}
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, false, err
		}
		out = append(out, v)
	}
	if len(out) > limit {
		return out[:limit], true, rows.Err()
	}
	return out, false, rows.Err()
}

// Observation returns one observation.
func (r *Reader) Observation(ctx context.Context, id string) (Observation, error) {
	o, err := scanObservation(r.db.QueryRowContext(ctx, `SELECT `+observationColumns+` FROM observations WHERE id = ?`, id))
	if err != nil {
		return o, missing(err)
	}
	page := []Observation{o}
	err = r.attach(ctx, page)
	return page[0], err
}

func missing(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// Spectrum returns an observation's power array.
func (r *Reader) Spectrum(ctx context.Context, id string) (evidence.Spectrum, error) {
	var s evidence.Spectrum
	err := r.db.QueryRowContext(ctx, `SELECT start_hz, bin_width_hz, offset_db, scale_db, data FROM observation_spectra WHERE observation_id = ?`, id).
		Scan(&s.StartHz, &s.BinWidthHz, &s.OffsetDB, &s.ScaleDB, &s.Data)
	if !errors.Is(err, sql.ErrNoRows) {
		return s, err
	}
	o, err := r.Observation(ctx, id)
	if err != nil {
		return s, err
	}
	if o.SpectrumState == "none" {
		return s, ErrNotFound
	}
	return s, ErrSpectrumExpired
}

// Job is one stored job.
type Job struct {
	Position      Position
	ID            string
	Kind          string
	State         string
	DutyID        string
	ProfileID     string
	RequestedAt   int64
	ScheduledFor  *int64
	StartedAt     *int64
	EndedAt       *int64
	Reason        string
	Detail        string
	ObservationID string
	ParentJobID   string
	Interpreted   string // The interpretation that recommended it.
	Depth         int    // How many jobs in a row led to it.
	ReceiverID    string // The radio that was asked for or did it.
	ReceptionID   string // Empty unless it was received together with others.
	Who           authority.Attribution
	Overrides     profile.Overrides
}

const jobColumns = `seq, id, kind, state, COALESCE(duty_id, ''), profile_id, requested_at, scheduled_for, started_at, ended_at,
	COALESCE(reason, ''), COALESCE(detail, ''), COALESCE(observation_id, ''), COALESCE(parent_job_id, ''), COALESCE(interpretation_id, ''), follow_up_depth, COALESCE(receiver_id, ''), COALESCE(reception_id, ''), COALESCE(overrides, ''), ` + whoColumns

// whoColumns are the attribution columns that jobs and events share.
const whoColumns = `COALESCE(client_id, ''), COALESCE(grant_id, ''), COALESCE(agent_id, ''), COALESCE(team_id, ''), COALESCE(run_id, '')`

func scanJob(row interface{ Scan(...any) error }) (Job, error) {
	var j Job
	var overrides string
	err := row.Scan(&j.Position.Seq, &j.ID, &j.Kind, &j.State, &j.DutyID, &j.ProfileID, &j.RequestedAt,
		&j.ScheduledFor, &j.StartedAt, &j.EndedAt, &j.Reason, &j.Detail, &j.ObservationID, &j.ParentJobID, &j.Interpreted, &j.Depth, &j.ReceiverID, &j.ReceptionID, &overrides,
		&j.Who.ClientID, &j.Who.GrantID, &j.Who.AgentID, &j.Who.TeamID, &j.Who.RunID)
	j.Position.Time = j.RequestedAt
	if err == nil && overrides != "" {
		err = json.Unmarshal([]byte(overrides), &j.Overrides)
	}
	return j, err
}

// seenBy keeps the rows whose attribution a caller may see. It is Principal.Sees in SQL.
func seenBy(p authority.Principal) (cond string, args []any) {
	switch {
	case p.SeesAll():
		return "TRUE", nil
	case p.Kind == authority.Agent:
		return "(client_id = ? AND run_id = ?)", []any{p.ClientID, p.RunID}
	default:
		return "client_id = ?", []any{p.ClientID}
	}
}

// Jobs lists the jobs a caller may see, newest first, and whether there are more.
func (r *Reader) Jobs(ctx context.Context, caller authority.Principal, state, dutyID string, p Page) ([]Job, bool, error) {
	var w where
	seen, args := seenBy(caller)
	w.add(seen, args...)
	if state != "" {
		w.add("state = ?", state)
		if slices.Contains([]string{"queued", "running", "stopping"}, state) {
			w.add(unfinished)
		}
	}
	if dutyID != "" {
		w.add("duty_id = ?", dutyID)
	}
	if p.Before != nil {
		w.add("(requested_at, seq) < (?, ?)", p.Before.Time, p.Before.Seq)
	}
	return list(ctx, r.db, `SELECT `+jobColumns+` FROM jobs`+w.String()+` ORDER BY requested_at DESC, seq DESC LIMIT ?`,
		w.args, p.Limit, func(rows *sql.Rows) (Job, error) { return scanJob(rows) })
}

// Job returns one job.
func (r *Reader) Job(ctx context.Context, id string) (Job, error) {
	j, err := scanJob(r.db.QueryRowContext(ctx, `SELECT `+jobColumns+` FROM jobs WHERE id = ?`, id))
	return j, missing(err)
}

// Duty is one stored standing duty.
type Duty struct {
	ID             string
	ProfileID      string
	CadenceMS      int64
	Source         string
	State          string
	NextDueAt      int64
	LastObservedAt *int64
	ReceiverID     string // The radio that someone chose. Empty means that nobody did.
}

// Duties lists every duty, active ones first.
func (r *Reader) Duties(ctx context.Context) ([]Duty, error) {
	out, _, err := list(ctx, r.db, `SELECT id, profile_id, cadence_ms, source, state, next_due_at, last_observed_at, COALESCE(receiver_id, '') FROM duties ORDER BY state, id LIMIT ?`,
		nil, 1_000_000, func(rows *sql.Rows) (Duty, error) {
			var d Duty
			err := rows.Scan(&d.ID, &d.ProfileID, &d.CadenceMS, &d.Source, &d.State, &d.NextDueAt, &d.LastObservedAt, &d.ReceiverID)
			return d, err
		})
	return out, err
}

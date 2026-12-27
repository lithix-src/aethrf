package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

// longestSession bounds how long before its end a record can have started: the configuration
// allows no longer live session. It keeps a query from reading the whole journal.
const longestSession = 25 * time.Hour

// Looked says what a period holds of one kind of message.
type Looked struct {
	Records   int
	LastEnded int64 // Zero without records.
	Senders   int   // Different ones in them.
	Placed    int   // Those that said where they were in the period.
}

// Place is one sender with its last position in a period, and the record that has it.
type Place struct {
	Kind          string
	ObservationID string
	Data          json.RawMessage // In the form in which the API shows the sender.
}

// Positions returns where the senders of these kinds were last in [from, to), newest first.
func (r *Reader) Positions(ctx context.Context, kinds []string, from, to int64) ([]Place, map[string]Looked, error) {
	looked := map[string]Looked{}
	out := []Place{}
	for _, kind := range kinds {
		l, err := r.looked(ctx, kind, from, to)
		if err != nil {
			return nil, nil, err
		}
		looked[kind] = l
	}
	// Times in this form sort like text. With max(), SQLite takes the other columns from the
	// row that has the maximum, so all values of a sender come from one record.
	rows, err := r.db.QueryContext(ctx, `
		SELECT o.decoded_kind, o.id, i.data,
			max(CASE WHEN json_extract(i.data, '$.position_at') >= ? AND json_extract(i.data, '$.position_at') < ? THEN json_extract(i.data, '$.position_at') END) AS seen
		FROM observations o JOIN decoded_items i ON i.observation_seq = o.seq
		WHERE o.decoded_kind IN (SELECT value FROM json_each(?)) 
			AND o.started_at >= ? AND o.started_at < ? AND o.ended_at >= ?
		GROUP BY o.decoded_kind, json_extract(i.data, '$.address_kind'), coalesce(json_extract(i.data, '$.address'), json_extract(i.data, '$.mmsi'))
		ORDER BY seen DESC, o.id`,
		Stamp(from), Stamp(to), marshal(kinds), from-longestSession.Milliseconds(), to, from)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var p Place
		var data string
		var seen sql.NullString
		if err := rows.Scan(&p.Kind, &p.ObservationID, &data, &seen); err != nil {
			return nil, nil, err
		}
		l := looked[p.Kind]
		l.Senders++
		if seen.Valid {
			l.Placed++
			p.Data = json.RawMessage(data)
			out = append(out, p)
		}
		looked[p.Kind] = l
	}
	return out, looked, rows.Err()
}

func (r *Reader) looked(ctx context.Context, kind string, from, to int64) (Looked, error) {
	var l Looked
	err := r.db.QueryRowContext(ctx, `SELECT count(*), coalesce(max(ended_at), 0) FROM observations
		WHERE decoded_kind = ? AND started_at >= ? AND started_at < ? AND ended_at >= ?`,
		kind, from-longestSession.Milliseconds(), to, from).Scan(&l.Records, &l.LastEnded)
	return l, err
}

package logs

import (
	"slices"
	"time"
)

// Query says which entries are wanted. What is zero does not matter.
type Query struct {
	From, To time.Time // From is included, and To is not.
	Level    Level     // This one and worse.
	Part     Part
	Code     string
	JobID    string
	Before   int64 // Only entries with a lower ID.
}

func (q Query) wants(e *Entry) bool {
	return (q.From.IsZero() || !e.latest().Before(q.From)) && (q.To.IsZero() || e.At.Before(q.To)) &&
		(q.Level == "" || e.Level.AtLeast(q.Level)) && (q.Part == "" || e.Part == q.Part) &&
		(q.Code == "" || e.Code == q.Code) && (q.JobID == "" || e.Fields.JobID == q.JobID) &&
		(q.Before == 0 || e.ID < q.Before)
}

func (e *Entry) latest() time.Time {
	if e.LastAt.After(e.At) {
		return e.LastAt
	}
	return e.At
}

// Read returns the entries that q wants, newest first.
func (l *Log) Read(q Query) []Entry {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []Entry
	for _, e := range slices.Backward(l.entries) {
		if q.wants(e) {
			out = append(out, *e)
		}
	}
	return out
}

// Kept says since when there are entries, which is zero without any, and whether they are on
// the disk.
func (l *Log) Kept() (since time.Time, onDisk bool) {
	if l == nil {
		return since, false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.entries) > 0 {
		since = l.entries[0].At
	}
	return since, l.disk.dir != "" && !l.disk.fails
}

// subject is what an entry of a kind is about, if there can be several. One radio that works
// again says nothing about another, and the same goes for ports and connections.
func (e *Entry) subject() string {
	return e.Fields.ReceiverID + "/" + e.Fields.Port + "/" + e.Fields.Connection + "/" + e.Fields.OtherID
}

// Problem is every entry of one kind about the same radio, port or connection, joined.
type Problem struct {
	Entry            // The newest.
	Times            int
	FirstAt, FinalAt time.Time
	OverAt           time.Time // Zero if the log does not say that it was over.
}

// Problems joins the warnings and errors among entries, which are newest first.
func Problems(entries []Entry) []Problem {
	var out []Problem
	place, seen := map[string]int{}, map[string]time.Time{}
	for _, e := range entries {
		about := e.subject()
		seen[e.Code+about] = e.At
		if !e.Level.AtLeast(Warn) {
			continue
		}
		i, known := place[e.Code+about]
		if !known {
			p := Problem{Entry: e, FinalAt: e.latest()}
			if k := Find(e.Code); k != nil && k.OverBy != "" {
				p.OverAt = seen[k.OverBy+about]
			}
			i = len(out)
			place[e.Code+about], out = i, append(out, p)
		}
		out[i].Times += 1 + e.Repeated
		out[i].FirstAt = e.At
	}
	slices.SortStableFunc(out, func(a, b Problem) int { return b.FinalAt.Compare(a.FinalAt) })
	return out
}

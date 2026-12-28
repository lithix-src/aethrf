// Package coverage turns overlapping facts about time into one honest timeline.
package coverage

import "sort"

// State is what the station can say about a moment.
type State string

// Coverage states. See docs/specs/CONTRACT.md for what each one claims.
const (
	Observed            State = "observed"
	Simulation          State = "simulation"
	HardwareFault       State = "hardware_fault"
	ReceiverUnavailable State = "receiver_unavailable"
	StationOffline      State = "station_offline"
	Idle                State = "idle"
	NoRecord            State = "no_record"
)

// precedence decides which state wins when spans overlap. Lower wins.
var precedence = map[State]int{
	Observed: 0, Simulation: 0, HardwareFault: 1, ReceiverUnavailable: 2,
	StationOffline: 3, Idle: 4, NoRecord: 5,
}

// Span is a state that holds over [From, To), in Unix milliseconds.
type Span struct {
	State         State
	Reason        string
	Detail        string
	ObservationID string
	ReceiverID    string // Empty if it is about the whole station.
	From, To      int64
}

func (s Span) sameFact(o Span) bool {
	return s.State == o.State && s.Reason == o.Reason && s.Detail == o.Detail && s.ObservationID == o.ObservationID && s.ReceiverID == o.ReceiverID
}

// Tile covers [from, to) exactly with adjacent, non-overlapping spans. Where spans
// overlap, the state with the highest precedence wins, then the span listed first.
// Time that no span covers is no_record.
func Tile(from, to int64, spans []Span) []Span {
	type edge struct {
		at    int64
		index int
		open  bool
	}
	edges := make([]edge, 0, 2*len(spans))
	for i, s := range spans {
		start, end := max(s.From, from), min(s.To, to)
		if start < end {
			edges = append(edges, edge{start, i, true}, edge{end, i, false})
		}
	}
	sort.Slice(edges, func(a, b int) bool { return edges[a].at < edges[b].at })

	var out []Span
	emit := func(end int64, active []int) {
		start := from
		if len(out) > 0 {
			start = out[len(out)-1].To
		}
		if start >= end {
			return
		}
		win := Span{State: NoRecord}
		best := -1
		for _, i := range active {
			p, q := precedence[spans[i].State], 0
			if best >= 0 {
				q = precedence[spans[best].State]
			}
			if best < 0 || p < q || p == q && i < best {
				best = i
			}
		}
		if best >= 0 {
			win = spans[best]
		}
		win.From, win.To = start, end
		if len(out) > 0 && out[len(out)-1].sameFact(win) {
			out[len(out)-1].To = end
			return
		}
		out = append(out, win)
	}

	var active []int // Few spans overlap at any moment, so a list is enough.
	for _, e := range edges {
		emit(e.at, active)
		if e.open {
			active = append(active, e.index)
			continue
		}
		for k, i := range active {
			if i == e.index {
				active = append(active[:k], active[k+1:]...)
				break
			}
		}
	}
	emit(to, active)
	return out
}

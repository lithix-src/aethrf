// Package coverage turns overlapping facts about time into one honest timeline.
package coverage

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

// Span is a state that holds over [From, To), in Unix milliseconds.
type Span struct {
	State         State
	Reason        string
	Detail        string
	ObservationID string
	From, To      int64
}

// Tile covers [from, to) exactly with adjacent, non-overlapping spans.
func Tile(from, to int64, spans []Span) []Span { return nil }

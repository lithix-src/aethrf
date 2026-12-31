package testkit

import (
	"encoding/json"
	"net/url"
	"time"
)

// These mirror the contract from a client's point of view. They are deliberately
// separate from the server's types.

// Segment is one piece of a coverage timeline.
type Segment struct {
	State         string
	From, To      time.Time
	Reason        string
	ObservationID string `json:"observation_id"`
	ReceiverID    string `json:"receiver_id"`
}

// Coverage is a coverage response.
type Coverage struct {
	Mode     string
	From, To time.Time
	Segments []Segment
	TotalsMS map[string]int64 `json:"totals_ms"`
}

// Observation is a recorded observation.
type Observation struct {
	ID             string
	JobID          string `json:"job_id"`
	DutyID         string `json:"duty_id"`
	StationID      string `json:"station_id"`
	HardwareSerial string `json:"hardware_serial"`
	ReceiverID     string `json:"receiver_id"`
	ReceiverKind   string `json:"receiver_kind"`
	ReceptionID    string `json:"reception_id"`
	Mode           string
	Profile        struct{ ID string }
	AppliedGains   struct {
		LNA     int  `json:"lna_gain_db"`
		VGA     int  `json:"vga_gain_db"`
		Amp     bool `json:"amp_enabled"`
		BiasTee bool `json:"bias_tee_enabled"`
	} `json:"applied_gains"`
	ConfigSource  string    `json:"config_source"`
	StartedAt     time.Time `json:"started_at"`
	EndedAt       time.Time `json:"ended_at"`
	SpectrumState string    `json:"spectrum_state"`
}

// Record is an observation with what the station makes of it.
type Record struct {
	Observation
	Capture     string
	Averaged    int `json:"averaged_sweeps"`
	Dropouts    *int
	Description string
	Holds       []string
	Signals     []Signal
	Recordings  []Recording
	Videos      []Video
	Television  *Television
	Pictures    *[]Picture // Nil if nobody looked for any.
	Decoded     *Decoded
	StationText *StationText `json:"station_text"`
	Alerts      *[]Alert     // Nil if nobody listened for any.
	Playback    struct {
		Available      bool
		Reason, Detail string
		ListenTo       []int64 `json:"listen_to"`
	}
}

// Picture is one that came by radio.
type Picture struct {
	ID            string
	Number        int
	Hz            int64 `json:"frequency_hz"`
	Mode          string
	Width, Height int
	Seconds       float64
	Received      int  `json:"lines_received"`
	StartMissed   bool `json:"start_missed"`
	Bytes         int
}

// Television is what a television channel sent.
type Television struct {
	Channel  int
	Hz       int64 `json:"frequency_hz"`
	Received bool
	Missing  string `json:"no_picture"`
	TooSlow  bool   `json:"too_slow"`
	Empty    bool   `json:"recording_empty"`
	Gaps     []Gap  `json:"interrupted"`
	Programs []struct {
		Number           int
		Channel, Name    string
		Shown, Encrypted bool
	}
}

// Gap is a time in which a channel was not received.
type Gap struct{ From, To time.Time }

// Video is recorded television.
type Video struct {
	ID            string
	Hz            int64 `json:"frequency_hz"`
	Program       int
	Seconds       float64
	Width, Height int
	MediaType     string `json:"media_type"`
	State         string
}

// StationText is what an FM station said about itself.
type StationText struct {
	Groups    int
	ProgramID string `json:"program_id"`
	CallSign  string `json:"call_sign"`
	Name      string
	Program   string `json:"program_type"`
	Texts     []struct {
		Text, Title, Artist string
		First               time.Time `json:"first_received_at"`
		Last                time.Time `json:"last_received_at"`
	}
	LeftOut int `json:"texts_left_out"`
}

// Signal is a peak with what it probably is.
type Signal struct {
	Hz                 int64   `json:"frequency_hz"`
	LevelDB            float64 `json:"level_db"`
	AboveDB            float64 `json:"above_noise_db"`
	Type, Title, Basis string
	Playable           bool
}

// Decoded sums up what a decoder read.
type Decoded struct {
	Kind      string
	Messages  int
	Count     int
	HeardOnce int `json:"heard_once"`
	Groups    map[string]int
}

// Aircraft is what an aircraft said about itself.
type Aircraft struct {
	Address     string
	AddressKind string `json:"address_kind"`
	Callsign    string
	Category    string
	OnGround    *bool `json:"on_ground"`
	AltitudeFt  *int  `json:"altitude_ft"`
	Latitude    *float64
	Longitude   *float64
	PositionAt  time.Time `json:"position_at"`
	SpeedKt     *float64  `json:"ground_speed_kt"`
	Messages    int
	FirstHeard  time.Time `json:"first_heard_at"`
	LastHeard   time.Time `json:"last_heard_at"`
}

// Ship is what a ship said about itself.
type Ship struct {
	MMSI, Kind, Name, Callsign, Category, Status, Destination string

	IMO        int
	Latitude   *float64
	Longitude  *float64
	PositionAt time.Time `json:"position_at"`
	SpeedKt    *float64  `json:"speed_kt"`
	HeadingDeg *int      `json:"heading_deg"`
	LengthM    *int      `json:"length_m"`
	DraughtM   *float64  `json:"draught_m"`
	Virtual    *bool
	Messages   int
	LastHeard  time.Time `json:"last_heard_at"`
}

// Recording is stored sound.
type Recording struct {
	ID, State string
	Hz        int64 `json:"frequency_hz"`
	Seconds   float64
	Bytes     int
	Heard     bool `json:"station_heard"`
	Pilot     bool `json:"stereo_pilot"`
}

// Job is a unit of receiver work.
type Job struct {
	ID            string
	Kind          string
	State         string
	Reason        string
	ProfileID     string    `json:"profile_id"`
	DutyID        string    `json:"duty_id"`
	ParentJobID   string    `json:"parent_job_id"`
	Interpreted   string    `json:"interpretation_id"`
	FollowUpDepth int       `json:"follow_up_depth"`
	RequestedAt   time.Time `json:"requested_at"`
	ScheduledFor  time.Time `json:"scheduled_for"`
	StartedAt     time.Time `json:"started_at"`
	EndedAt       time.Time `json:"ended_at"`
	ObservationID string    `json:"observation_id"`
	ReceiverID    string    `json:"receiver_id"`
	ReceptionID   string    `json:"reception_id"`
	Live          bool
	MakeRoom      bool   `json:"make_room"`
	RefreshID     string `json:"refresh_id"`
	Range         *struct {
		FromHz int64 `json:"from_hz"`
		ToHz   int64 `json:"to_hz"`
	}
	Attribution
}

// Attribution says on whose behalf something happened.
type Attribution struct {
	ClientID string `json:"client_id"`
	GrantID  string `json:"grant_id"`
	AgentID  string `json:"agent_id"`
	TeamID   string `json:"team_id"`
	RunID    string `json:"run_id"`
}

// Event is one durable event.
type Event struct {
	Cursor        string
	Type          string
	OccurredAt    time.Time `json:"occurred_at"`
	JobID         string    `json:"job_id"`
	ObservationID string    `json:"observation_id"`
	DutyID        string    `json:"duty_id"`
	Data          json.RawMessage
	Attribution
}

// EventPage is a page of events.
type EventPage struct {
	Events     []Event
	NextCursor string `json:"next_cursor"`
	HasMore    bool   `json:"has_more"`
}

// StationStatus is the station resource.
type StationStatus struct {
	StationID string `json:"station_id"`
	Mode      string
	Receiver  struct {
		State, Reason string
		Serial        string `json:"hardware_serial"`
		Expected      string `json:"expected_serial"`
		Found         string `json:"found_serial"`
		ActiveJobID   string `json:"active_job_id"`
		Progress      *struct {
			Done  int `json:"sweeps_done"`
			Total int `json:"sweeps_total"`
		}
		StopRequested bool `json:"stop_requested"`
	}
	Journal struct{ State, Detail string }
	Hold    *struct{ Since time.Time }
}

// Duty is a standing duty.
type Duty struct {
	ID, State, Freshness string
	Source               string
	ReceiverID           string    `json:"receiver_id"`
	NextDueAt            time.Time `json:"next_due_at"`
	LastObservedAt       time.Time `json:"last_observed_at"`
}

// Problem is an error response.
type Problem struct {
	Detail       string
	Code         string
	Reason       string
	OldestCursor string `json:"oldest_cursor"`
	MissedEvents int64  `json:"missed_events"`
}

// Stamp formats a time for a query.
func Stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

// Window reads coverage for [from, to).
func (w *World) Window(from, to time.Time) Coverage {
	w.T.Helper()
	return Get[Coverage](w, "/v1/coverage", url.Values{"from": {Stamp(from)}, "to": {Stamp(to)}})
}

// Observations returns all observations, newest first.
func (w *World) Observations() []Observation {
	w.T.Helper()
	return Get[struct{ Observations []Observation }](w, "/v1/observations", url.Values{"limit": {"1000"}}).Observations
}

// Records returns all observations with everything about them, newest first.
func (w *World) Records() []Record {
	w.T.Helper()
	return Get[struct{ Observations []Record }](w, "/v1/observations", url.Values{"limit": {"1000"}}).Observations
}

// Jobs returns all jobs, newest first.
func (w *World) Jobs() []Job {
	w.T.Helper()
	return Get[struct{ Jobs []Job }](w, "/v1/jobs", url.Values{"limit": {"1000"}}).Jobs
}

// Duties returns every duty.
func (w *World) Duties() []Duty {
	w.T.Helper()
	return Get[struct{ Duties []Duty }](w, "/v1/duties", nil).Duties
}

// Status returns the station resource.
func (w *World) Status() StationStatus {
	w.T.Helper()
	return Get[StationStatus](w, "/v1/station", nil)
}

// Events replays everything that is retained, optionally only some types.
func (w *World) Events(types ...string) []Event {
	w.T.Helper()
	var out []Event
	q := url.Values{"limit": {"1000"}}
	for {
		page := Get[EventPage](w, "/v1/events", q)
		for _, e := range page.Events {
			keep := len(types) == 0
			for _, t := range types {
				keep = keep || t == e.Type
			}
			if keep {
				out = append(out, e)
			}
		}
		if !page.HasMore {
			return out
		}
		q.Set("after", page.NextCursor)
	}
}

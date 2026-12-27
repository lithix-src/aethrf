package evidence

import (
	"encoding/json"
	"time"
)

// Moment is a time in Unix milliseconds that is written the way the contract writes times.
type Moment int64

const momentLayout = "2006-01-02T15:04:05.000Z"

// At returns t as a Moment.
func At(t time.Time) Moment { return Moment(t.UnixMilli()) }

// MarshalJSON writes RFC 3339 in UTC.
func (m Moment) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.UnixMilli(int64(m)).UTC().Format(momentLayout))
}

// UnmarshalJSON reads what MarshalJSON wrote.
func (m *Moment) UnmarshalJSON(raw []byte) error {
	var t time.Time
	if err := json.Unmarshal(raw, &t); err != nil {
		return err
	}
	*m = At(t)
	return nil
}

// Decoded is what a decoder read.
type Decoded struct {
	Messages int // Whole ones. A damaged one is thrown away.
	// HeardOnce counts the senders of a single message. By chance, noise can look like one,
	// so they are counted and not listed.
	HeardOnce int
	// The senders that are sure enough to be listed, last heard first. A decoder fills in one of these.
	Aircraft []Aircraft
	Ships    []Ship
	Devices  []Device
}

// Count is how many senders are listed.
func (d Decoded) Count() int { return len(d.Aircraft) + len(d.Ships) + len(d.Devices) }

// Kinds of address.
const (
	AddressICAO  = "icao"  // Assigned to one aircraft.
	AddressOther = "other" // Chosen by the sender.
)

// Aircraft is what an aircraft said about itself, in the form of the contract's Aircraft
// schema. What was not received is nil or empty.
type Aircraft struct {
	Address     string   `json:"address"` // Six hexadecimal digits.
	AddressKind string   `json:"address_kind"`
	Callsign    string   `json:"callsign,omitempty"`
	Category    string   `json:"category,omitempty"`
	OnGround    *bool    `json:"on_ground,omitempty"`
	AltitudeFt  *int     `json:"altitude_ft,omitempty"`
	Latitude    *float64 `json:"latitude,omitempty"`
	Longitude   *float64 `json:"longitude,omitempty"`
	PositionAt  *Moment  `json:"position_at,omitempty"`
	SpeedKt     *float64 `json:"ground_speed_kt,omitempty"`
	TrackDeg    *float64 `json:"track_deg,omitempty"`
	ClimbFpm    *int     `json:"vertical_rate_fpm,omitempty"`
	Messages    int      `json:"messages"`
	FirstHeard  Moment   `json:"first_heard_at"`
	LastHeard   Moment   `json:"last_heard_at"`
	LevelDB     float64  `json:"level_db"` // Of the strongest message, below full scale.
}

// Kinds of sender in the system that ships use.
const (
	ShipClassA      = "class_a" // The equipment that large ships must have.
	ShipClassB      = "class_b" // The simpler one of smaller boats.
	BaseStation     = "base_station"
	AidToNavigation = "aid_to_navigation"
	RescueAircraft  = "rescue_aircraft"
	EmergencyDevice = "emergency_device"
)

// Ship is what a ship, or another station of the same system, said about itself, in the form
// of the contract's Ship schema. What was not received, or is not known on board, is nil, zero
// or empty, and none of those can be sent as a value.
type Ship struct {
	MMSI        string   `json:"mmsi"` // Nine digits.
	Kind        string   `json:"kind"`
	Name        string   `json:"name,omitempty"`
	Callsign    string   `json:"callsign,omitempty"`
	IMO         int      `json:"imo,omitempty"`
	Category    string   `json:"category,omitempty"`
	Status      string   `json:"status,omitempty"`
	Latitude    *float64 `json:"latitude,omitempty"`
	Longitude   *float64 `json:"longitude,omitempty"`
	PositionAt  *Moment  `json:"position_at,omitempty"`
	SpeedKt     *float64 `json:"speed_kt,omitempty"`
	CourseDeg   *float64 `json:"course_deg,omitempty"`
	HeadingDeg  *int     `json:"heading_deg,omitempty"`
	LengthM     int      `json:"length_m,omitempty"`
	BeamM       int      `json:"beam_m,omitempty"`
	DraughtM    *float64 `json:"draught_m,omitempty"`
	Destination string   `json:"destination,omitempty"`
	Virtual     bool     `json:"virtual,omitempty"` // An aid to navigation that exists only on charts.
	Messages    int      `json:"messages"`
	FirstHeard  Moment   `json:"first_heard_at"`
	LastHeard   Moment   `json:"last_heard_at"`
	LevelDB     float64  `json:"level_db"` // Of the strongest message, below full scale.
}

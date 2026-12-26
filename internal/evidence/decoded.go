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
	// Aircraft are the ones with at least two messages, last heard first.
	Aircraft []Aircraft
}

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

package evidence

// Groups of device.
const (
	Sensor      = "sensor"
	Remote      = "remote" // Something that a person presses.
	OtherDevice = "other"  // It could not be placed. Many cheap remotes end up here.
)

// Kinds of code that a remote sends.
const (
	FixedCode   = "fixed"   // The same with every press.
	RollingCode = "rolling" // Another one with every press.
	UnknownCode = "unknown"
)

// Reasons for leaving out the number or code that a device sent.
const (
	IsRemote    = "remote"
	MayBeRemote = "may_be_remote"
	Unchecked   = "unchecked" // Without a checksum it can be a remote that was mistaken for a sensor.
)

// Device is what a sensor or a remote said, in the form of the contract's Device schema. A
// code is never in it.
type Device struct {
	Number       int      `json:"number"` // Within one record, to tell them apart.
	Group        string   `json:"group"`
	Kind         string   `json:"kind"`
	Model        string   `json:"model"` // As the decoder names it.
	ID           string   `json:"id,omitempty"`
	Channel      string   `json:"channel,omitempty"`
	Checked      bool     `json:"checked"` // A checksum was right.
	Values       []Value  `json:"values,omitempty"`
	States       []string `json:"states,omitempty"`
	Button       string   `json:"button,omitempty"`
	CodeType     string   `json:"code_type,omitempty"`
	Withheld     string   `json:"withheld,omitempty"`
	RegisteredID string   `json:"registered_id,omitempty"`
	Name         string   `json:"name,omitempty"` // That its owner gave it.
	Messages     int      `json:"messages"`       // Transmissions. The repeats within one are not counted.
	FirstHeard   Moment   `json:"first_heard_at"`
	LastHeard    Moment   `json:"last_heard_at"`
	LevelDB      float64  `json:"level_db"`
}

// Value is one measurement.
type Value struct {
	Quantity string  `json:"quantity"`
	Number   int     `json:"number,omitempty"` // If a sensor measures the same in several places.
	Value    float64 `json:"value"`
	Unit     string  `json:"unit,omitempty"`
}

// Groups counts the devices in each group.
func (d Decoded) Groups() map[string]int {
	if len(d.Devices) == 0 {
		return nil
	}
	out := map[string]int{}
	for _, one := range d.Devices {
		out[one.Group]++
	}
	return out
}

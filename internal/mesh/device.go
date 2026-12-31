package mesh

import (
	"fmt"
	"regexp"
	"slices"
)

// Senses are what a device can find, and its place.
var Senses = []string{"connection", "cellular", "wifi", "bluetooth", Signal, "place"}

// The kinds of a device, and what it says about a sense.
var (
	deviceKinds = []string{"page", "app", "program"}
	senseStates = []string{"on", "off", "cannot"}
	versions    = regexp.MustCompile(`^[0-9]{1,5}(\.[0-9]{1,5}){0,3}$`)
)

const (
	longestPace = 86_400
	// quickestAsked is not less than how often anything reports, so that nothing is asked for more.
	quickestAsked = 60
)

// Sense is one of them on a device.
type Sense struct {
	Sense string `json:"sense"`
	State string `json:"state"`
}

// Said is what a device says about itself. It has no name, number or model, on purpose.
type Said struct {
	Kind        string  `json:"kind"`
	Version     string  `json:"version,omitempty"`
	PaceSeconds *int    `json:"pace_seconds,omitempty"`
	Paused      bool    `json:"paused"`
	Senses      []Sense `json:"senses"`
}

// Check says what is wrong with it.
func (d Said) Check() error {
	switch {
	case !slices.Contains(deviceKinds, d.Kind):
		return fmt.Errorf("kind must be one of %v", deviceKinds)
	case d.Version != "" && !versions.MatchString(d.Version):
		return fmt.Errorf("version must be numbers with dots, such as 1.2.0")
	case d.PaceSeconds != nil && (*d.PaceSeconds < 1 || *d.PaceSeconds > longestPace):
		return fmt.Errorf("pace_seconds must be 1 to %d", longestPace)
	case d.Senses == nil:
		return fmt.Errorf("senses is required")
	}
	var names []string
	for _, one := range d.Senses {
		if !slices.Contains(senseStates, one.State) {
			return fmt.Errorf("the state of a sense must be one of %v", senseStates)
		}
		names = append(names, one.Sense)
	}
	return checkSenses(names)
}

// Asked is what the station asks of a device: only ever less than it does by itself.
type Asked struct {
	Paused      bool     `json:"paused"`
	PaceSeconds *int     `json:"pace_seconds,omitempty"`
	Off         []string `json:"off"`
}

// Check says what is wrong with it.
func (a Asked) Check() error {
	switch {
	case a.PaceSeconds != nil && (*a.PaceSeconds < quickestAsked || *a.PaceSeconds > longestPace):
		return fmt.Errorf("pace_seconds must be %d to %d", quickestAsked, longestPace)
	case a.Off == nil:
		return fmt.Errorf("off is required")
	}
	return checkSenses(a.Off)
}

func checkSenses(names []string) error {
	for i, one := range names {
		if !slices.Contains(Senses, one) {
			return fmt.Errorf("a sense must be one of %v", Senses)
		}
		if slices.Contains(names[:i], one) {
			return fmt.Errorf("%s is there twice", one)
		}
	}
	return nil
}

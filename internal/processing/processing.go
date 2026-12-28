// Package processing describes how the station gets from the antenna to a record. The API,
// the tools of agents and docs/PROCESSING.md all come from it. Its numbers are the constants
// of the code that does the work, so the description cannot differ from what runs. It is pure.
package processing

import (
	"slices"

	"github.com/lithix-src/aetherrf/internal/profile"
)

// Number is a limit or a setting that a step uses.
type Number struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

// Step is one thing that happens on the way.
type Step struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Plain      string   `json:"plain"`
	Technical  string   `json:"technical"`
	Loses      string   `json:"loses"`        // What is not there any more afterwards.
	CanGoWrong string   `json:"can_go_wrong"` // How it can mislead.
	Numbers    []Number `json:"numbers"`
}

// Process is a kind of observation, or the comparison of scans.
type Process struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	About string `json:"about"`
	Steps []Step `json:"steps"`
}

// Changes is the ID of the comparison. The others are named like their profile class.
const Changes = "changes"

// All lists every process.
var All = []Process{
	{string(profile.SpectrumSweep), "Scan a range", "How a scan becomes a spectrum with named signals.", sweep},
	{string(profile.BroadcastAudio), "Listen to a broadcast", "How FM radio and weather radio become sound.", sound},
	{string(profile.BroadcastTV), "Watch television", "How a television channel becomes a picture with sound.", television},
	{string(profile.ISSPictures), "Receive pictures", "How a tone from the space station becomes a picture.", pictures},
	{string(profile.AviationADSB), "Read aircraft", "How pulses on 1090 MHz become a list of aircraft.", aircraft},
	{string(profile.MaritimeAIS), "Read ships", "How dashes on two channels become a list of ships.", ships},
	{string(profile.ISMSensors), "Read sensors and remotes", "How short bursts become readings of sensors and presses of remotes.", sensors},
	{Changes, "Compare scans", "How the station decides what changed, and what it can explain.", compared},
}

// A list without entries is still a list in JSON.
func init() {
	for _, p := range All {
		for i := range p.Steps {
			if p.Steps[i].Numbers == nil {
				p.Steps[i].Numbers = []Number{}
			}
		}
	}
}

// Of returns one process.
func Of(id string) (Process, bool) {
	i := slices.IndexFunc(All, func(p Process) bool { return p.ID == id })
	if i < 0 {
		return Process{}, false
	}
	return All[i], true
}

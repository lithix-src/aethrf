// Package page knows what the station's web page can show and do. The API and its tools describe the
// page with it, and the local agent uses the same words. It is pure, and draws nothing: internal/ui has
// the page, and a test makes sure that both know the same screens.
package page

import "slices"

// Screen is one screen of the page.
type Screen struct {
	Name, Title, Shows string
	// Of is what an ID in its address is about, or empty.
	Of string
	// Words are others for it, in lower case.
	Words []string
}

// Screens lists them in the order of the menu, and after them those that only a link leads to.
var Screens = []Screen{
	{Name: "station", Title: "Station", Shows: "The chat with the local agent, what arrives here now with one button to refresh all of it, the strongest signals, and the panels of the dashboard", Words: []string{"dashboard", "home", "start"}},
	{Name: "find", Title: "Find", Shows: "Known kinds of signals, what arrives here now, and a button to look, listen or watch for each", Words: []string{"finder"}},
	{Name: "live", Title: "Live", Shows: "What the receiver takes in now: levels, sound, television, or who is heard"},
	{Name: "map", Title: "Map", Shows: "Aircraft and ships at the last position that they sent, where this device is and where the station is with the distance and direction between them, where people are who share it, and what other sources such as phones found"},
	{Name: "history", Title: "History", Shows: "One frequency over time, when nobody looked, and what stands out"},
	{Name: "queue", Title: "Queue", Shows: "Who has the receiver, who is next, and the schedule", Words: []string{"schedule", "schedules"}},
	{Name: "records", Title: "Records", Shows: "Everything that was recorded, with filters, sound, video and pictures", Words: []string{"recordings"}},
	{Name: "recipes", Title: "Recipes", Shows: "The recipes for scans, and how to make one"},
	{Name: "agents", Title: "Agents", Shows: "How to connect an agent, a program or a model"},
	{Name: "settings", Title: "Settings", Shows: "Radios, models, tools, limits, how long records are kept, logins, and root, which owners unlock with a fingerprint or a code"},
	{Name: "plan", Title: "New observation", Shows: "What one scan would cost, before it is started"},
	{Name: "health", Title: "Health", Shows: "Whether the station is all right, and what to do if not"},
	{Name: "record", Title: "Record", Shows: "One record: what was measured, how, and what stands out", Of: "observation_id"},
	{Name: "setup", Title: "Set up", Shows: "The first steps of a new station"},
	{Name: "signals", Title: "Detected signals", Shows: "Every signal of the newest look at each frequency: what it probably is, how strong, and a button to listen or watch", Words: []string{"detected signals", "all signals", "detections"}},
	{Name: "look", Title: "One visual", Shows: "A single visual, for a link that an agent gives a person"},
}

// Path goes after the address of the page.
func (s Screen) Path() string {
	if s.Of != "" {
		return "#/" + s.Name + "/{" + s.Of + "}"
	}
	return "#/" + s.Name
}

// Of returns a screen by its name.
func Of(name string) (Screen, bool) {
	i := slices.IndexFunc(Screens, func(s Screen) bool { return s.Name == name })
	if i < 0 {
		return Screen{}, false
	}
	return Screens[i], true
}

// Controls are what can be done with something that plays on the page already.
var Controls = []string{"play", "pause", "mute", "unmute", "louder", "quieter", "volume", "full_screen", "start_recording", "stop_recording"}

// Action is something that a person can ask for in words.
type Action struct {
	Name, Does string
	Say        []string // Words that work without a model. Those of arranging need one.
	Uses       bool     // Whether it uses the receiver.
	Instead    string   // What a program does for the same. It has no page.
}

// Actions lists them.
var Actions = []Action{
	{
		"listen", "Plays a station live, by its name, its frequency or its channel: FM radio, NOAA weather radio and television. It stays listening, and nothing is sent",
		[]string{"play 98.5", "connect us to 98.5", "next station"}, true,
		"aetherrf_list_channels has the names. Your program sends live true with tune to POST /v1/jobs and reads /v1/jobs/{job_id}/live. No tool goes live",
	},
	{
		"go_live", "Shows live who is heard, or how strong a band is", []string{"show me the planes live"}, true,
		"aetherrf_submit_scan looks for some seconds. A live session is a job with live true, like for a station",
	},
	{
		"control", "Changes what plays on the page already: louder, quieter, mute, pause, the volume, full screen, and recording",
		[]string{"louder", "mute", "pause", "set the volume to 30%", "record this"}, false,
		"The sound of a page belongs to who sits there. Recording a live session of yours is PUT /v1/jobs/{job_id}/recording",
	},
	{"stop", "Ends what plays or runs live, or else the refresh that was started here", []string{"stop"}, false, "POST /v1/jobs/{job_id}/finish keeps what was measured, and aetherrf_cancel_scan does not"},
	{
		"show", "Puts a visual into the chat, from the records", []string{"show me the waterfall of 98.5 for the last 6 hours", "show the spectrum of this"}, false,
		"aetherrf_show_visual gives a link for the person, and the values are in the tools that read records",
	},
	{
		"arrange", "Puts one to three panels on the dashboard, or up to eight of any size, for everyone who has it open", []string{"put the planes next to the FM band"}, false,
		"aetherrf_set_dashboard_view, with the scope arrange",
	},
	{
		"refresh", "Looks again at everything that can be received here, for about 3 minutes, and gives way to whoever wants the radio", []string{"refresh", "look again at everything"}, true,
		"aetherrf_refresh starts it, and aetherrf_read_refresh says how far it is and what is new",
	},
	{"open", "Leads to another screen", []string{"open the history"}, false, "Give the person a link: the address of the page, and what is in page of a screen"},
}

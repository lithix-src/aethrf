package discuss

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/mcp"
	"github.com/lithix-src/aetherrf/internal/outputs"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/refresh"
	"github.com/lithix-src/aetherrf/internal/visual"
)

// able is what the station can do now for the one who asks. It is made anew for each question,
// from the tables that the station itself works with. A list written by hand would become wrong,
// and a small model believes it.
type able struct {
	mcp.Now
	// What the asker may have done counts, and not only what they may do themselves: a broker never
	// uses the receiver, and may give an agent a grant for whatever it holds.
	asker authority.Principal
	// lost says why the model cannot know where we are, or nothing.
	lost string
}

// playing are the classes that receive what each player plays.
var playing = map[string]profile.Class{"audio": profile.BroadcastAudio, "video": profile.BroadcastTV}

// recipe is the one for a player, or nothing.
func (a able) recipe(player string) string {
	for _, r := range a.Recipes {
		if r.Class == playing[player] && a.asker.MayUse(r.ID) {
			return r.ID
		}
	}
	return ""
}

// recorder is the recipe with which a scan can keep sound or video now, or nothing.
func (a able) recorder(player string) string {
	if !a.Classes[playing[player]] || !a.asker.May(authority.Entrust) {
		return ""
	}
	return a.recipe(player)
}

// closed says why the asker cannot use the receiver live now, or nothing.
func (a able) closed() string {
	switch {
	case !a.asker.May(authority.Entrust) || !a.asker.May(authority.SteerLive):
		return "This person's login may not go live or listen live. The owner can give it the permission “live”."
	case a.Held:
		return "The emergency stop holds the receiver. The owner can release it at the top of the page."
	}
	return ""
}

// unfresh says why the asker cannot have everything looked at again now, or nothing. It takes no
// permission to go live, because each step ends by itself.
func (a able) unfresh() string {
	usable := func(k refresh.About) bool { return slices.ContainsFunc(k.Recipes, a.asker.MayUse) }
	switch {
	case !a.asker.May(authority.Entrust) || !slices.ContainsFunc(refresh.Kinds, usable):
		return "This person's login may not refresh. It takes the permission “submit” and the recipes of the finder, which the owner can give it."
	case a.Held:
		return "The emergency stop holds the receiver. The owner can release it at the top of the page."
	case !a.Classes[profile.SpectrumSweep]:
		return "No radio of this station can look now."
	}
	return ""
}

// silent says why the asker cannot use a player live now, or nothing. Without a recipe for it, the
// page adds one if the login may do that.
func (a able) silent(player string) string {
	without, recipe := "This station has no program for listening. The newest version of the container has it.", "listening"
	if player == "video" {
		without, recipe = "No radio of this station can receive television now. It takes a HackRF, because a channel is wider than other radios can take in, and the newest version of the container.", "television"
	}
	switch {
	case !a.Classes[playing[player]]:
		return without
	case a.closed() != "":
		return a.closed()
	case a.recipe(player) == "" && !a.asker.May(authority.ManageStation):
		return "This login has no recipe for " + recipe + ". The owner can allow one."
	}
	return ""
}

// unread says why messages or pictures of this class cannot be received live now, or nothing.
func (a able) unread(class profile.Class) string {
	if !a.Classes[class] && class == profile.ISSPictures {
		return "No radio of this station can receive these pictures now. It takes a HackRF, and the newest version of the container."
	}
	if !a.Classes[class] {
		return "This station has no program for reading these messages. The newest version of the container has it."
	}
	return a.closed()
}

// readers are the classes that read each kind of message.
var readers = map[string]profile.Class{
	bands.ReadAircraft: profile.AviationADSB, bands.ReadShips: profile.MaritimeAIS, bands.ReadDevices: profile.ISMSensors,
	picturesKind: profile.ISSPictures,
}

// picturesKind is not a kind of message, and is looked for in the same way.
const picturesKind = "pictures"

const neverSends = "It never transmits. That is about sending radio waves. Playing what it receives on the person's computer or phone is not transmitting, so it is no reason to refuse that."

const works = "It works now."

// list describes it to the model. act is whether the caller has a page that does things.
func (a able) list(act bool) string {
	var out strings.Builder
	line := func(format string, values ...any) { fmt.Fprintf(&out, "- "+format+"\n", values...) }
	or := func(why string) string {
		if why != "" {
			return "Not now: " + why
		}
		return works
	}
	line("Play sound: %s. Live and from recordings. %s", strings.Join(playable(), " and "), or(a.silent("audio")))
	line("Show television channels %s, with their sound, in a video player. Live and from recordings. %s", airChannels, or(a.silent("video")))
	line("Nothing else becomes sound or video. Calls between people are private, and data has no sound.")
	for _, r := range bands.Readings {
		line("Read messages of %s on %s. %s", r.Many, frequencies(r.Hz), or(a.unread(readers[r.Kind])))
	}
	line("Receive pictures of the International Space Station on %s. It sends them only on a few announced days, and arrives only while it passes, which you cannot know. %s", frequencies(bands.PicturesHz), or(a.unread(profile.ISSPictures)))
	scan := works
	switch {
	case !a.asker.May(authority.Entrust):
		scan = "Not now: this person's login may not scan."
	case a.Held:
		scan = "Not now: " + a.closed()
	}
	line("Measure how strong signals are, once or live, anywhere from %s to %s. %s", mhz(profile.MinHz), mhz(profile.MaxHz), scan)
	shown, told := results()
	line("Show on the page, from what was recorded: %s.", strings.Join(shown, ", "))
	line("Tell from what was recorded: %s. Also how a result came about.", strings.Join(told, ", "))
	if act {
		line("You do these for the person with %s: play a station or a television channel, play a recording, go live, stop, look again at everything that arrives here (refresh), change the sound of what plays, open another page. Station names and numbers are those of aetherrf_list_channels, and it finds them.", doName)
		if a.asker.May(authority.ArrangePage) {
			line("Arrange the dashboard, which is the first page: one to three panels with a spectrum, a waterfall, a player, a map, what lives at a frequency, or the situation board. Do it if they ask to see things side by side, to have something on the page, or to focus on it.")
		} else {
			line("You cannot arrange the dashboard for this login. The owner can give it the permission “arrange”.")
		}
	} else {
		line("Playing and going live happen on the station's page. You cannot open it from here, so say where: Live, or Listen next to a station.")
	}
	line("Say where we are, what towns, airports, ports, aircraft and ships are around, how far and in which direction. It knows no roads. %s", or(a.lost))
	line("Only the person can change schedules, recipes, settings, logins, how long records are kept, and the emergency stop.")
	line(neverSends)
	if a.Simulated {
		line("The signals it receives now are made up, because it runs as a simulation. Say that of signals, and not of what the person told you.")
	}
	if a.Fault != "" {
		line("The last attempt to use the receiver failed: %s. Trying again is allowed.", strings.ReplaceAll(a.Fault, "_", " "))
	}
	return "\n\nWhat this station can do now, for this person. This list is right, also where you remember something else. Answer from it, without a number, if they ask what you can do:\n" + strings.TrimSuffix(out.String(), "\n")
}

// results are the outputs of the station that come from records: what it shows, and what it says or
// lists. A new output is in the model's list as soon as it is in internal/outputs.
func results() (shown, told []string) {
	for _, o := range outputs.All {
		_, picture := visual.Of(visual.Name(o.Name))
		switch {
		case o.WithModel || !slices.Contains(o.When(), outputs.Stored): // The model's own answer is none.
		case picture:
			shown = append(shown, strings.ToLower(o.Title))
		default:
			told = append(told, strings.ToLower(o.Title))
		}
	}
	return shown, told
}

// playable names the bands that can become sound, with the channels at their ends.
func playable() []string {
	var out []string
	for _, k := range bands.Kinds {
		if k.Output != bands.Audio {
			continue
		}
		for _, b := range bands.Ranges(k.Type) {
			from, to := b.PlayableEnds()
			out = append(out, fmt.Sprintf("%s, %s to %s", strings.TrimSuffix(k.Title, " station"), figure(from), mhz(to)))
		}
	}
	return out
}

const step = 25_000 // Both bands have their channels on multiples of it.

func figure(hz int64) string { return strconv.FormatFloat(float64(hz)/1e6, 'f', -1, 64) }

func mhz(hz int64) string { return figure(hz) + " MHz" }

func frequencies(all []int64) string {
	var out []string
	for _, hz := range all {
		out = append(out, figure(hz))
	}
	if len(out) == 1 {
		return out[0] + " MHz"
	}
	return strings.Join(out[:len(out)-1], ", ") + " and " + out[len(out)-1] + " MHz"
}

// sweeps finds a recipe that shows a frequency live, or any if hz is 0: first those of the
// station, in its order.
func (a able) sweeps(hz int64) (id, title string) {
	i := slices.IndexFunc(a.Recipes, func(r mcp.Recipe) bool {
		return r.Sweep != nil && a.asker.MayUse(r.ID) && (hz == 0 || hz >= r.Sweep.StartHz && hz <= r.Sweep.StopHz)
	})
	if i < 0 {
		return "", ""
	}
	return a.Recipes[i].ID, a.Recipes[i].Title
}

package discuss

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/page"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/speech"
)

// Action is something that the page does for the person, with their login, as if they had pressed
// the button for it. So the model gets no right to hold the receiver.
type Action struct {
	Action        string `json:"action"`
	Title         string `json:"title"`
	Starts        bool   `json:"starts"` // At once, without a click.
	UsesReceiver  bool   `json:"uses_receiver"`
	Player        string `json:"player,omitempty"`
	FrequencyHz   int64  `json:"frequency_hz,omitempty"`
	ObservationID string `json:"observation_id,omitempty"`
	ProfileID     string `json:"profile_id,omitempty"`
	Kind          string `json:"kind,omitempty"`
	Name          string `json:"name,omitempty"`    // What the station or its owner calls it.
	Program       int    `json:"program,omitempty"` // Of a television channel.
	Control       string `json:"control,omitempty"`
	Volume        *int   `json:"volume,omitempty"` // In percent.
	Page          string `json:"page,omitempty"`
}

var verb = map[string]string{"audio": "Listen to ", "video": "Watch "}

const (
	doName = "do_on_page"

	actListen    = "listen"
	actRecording = "play_recording"
	actLive      = "go_live"
	actStop      = "stop"
	actOpen      = "open"
	actControl   = "control"
	actRefresh   = "refresh"

	keepSound = "record" // Not for the page: it is a scan that ends by itself.
)

var doTool = models.Tool{
	Name: doName,
	Description: "Does something on the person's page for them, once for each question. Use it when they want to hear, watch, stop or open something. " +
		"listen: plays a station live, with frequency_mhz, or with station for its name or the number that a television shows. FM radio, NOAA weather radio, and television channels 2 to 36. " +
		"play_recording: plays recorded sound or television, with observation_id of a record that holds audio or video, or the newest one. " +
		"go_live: shows the receiver live, with kind for aircraft, ships, devices or pictures (those of the space station), or with frequency_mhz for a band. " +
		"stop: ends what plays or runs live. control: changes what plays already, with control. refresh: looks again at everything that arrives here, for about 3 minutes. open: leads to another page. " +
		"The station answers with what happened, or why it is not possible.",
	Parameters: json.RawMessage(`{"type":"object","properties":{"action":{"type":"string","enum":["listen","play_recording","go_live","stop","control","refresh","open"]},` +
		`"frequency_mhz":{"type":"number","description":"Such as 98.5"},` +
		`"station":{"type":"string","maxLength":40,"description":"Such as KQED or 9.1"},` +
		`"control":{"type":"string","enum":["` + strings.Join(page.Controls, `","`) + `"]},` +
		`"volume":{"type":"integer","minimum":0,"maximum":100},` +
		`"kind":{"type":"string","enum":["aircraft","ships","devices","pictures"]},` +
		`"observation_id":{"type":"string","maxLength":100},` +
		`"page":{"type":"string","enum":["live","find","map","history","queue","records","recipes","agents","settings","models","health"]}},` +
		`"required":["action"],"additionalProperties":false}`),
}

func (d document) last() Turn { return d.Turns[len(d.Turns)-1] }

// wanted is the question without the name of the agent at its beginning.
func (w *writer) wanted() string {
	return speech.Request(w.station.AgentName(), w.one.doc.last().Question)
}

// do is the tool for the model.
func (w *writer) do(ctx context.Context, raw json.RawMessage) (string, error) {
	var a struct {
		Action  string  `json:"action"`
		MHz     float64 `json:"frequency_mhz"`
		Kind    string  `json:"kind"`
		Record  string  `json:"observation_id"`
		Page    string  `json:"page"`
		Station string  `json:"station"`
		Control string  `json:"control"`
		Volume  *int    `json:"volume"`
	}
	if json.Unmarshal(raw, &a) != nil {
		return "The arguments do not fit. Correct them.", nil
	}
	if w.one.doc.last().Action != nil {
		return "Something was done for this question already. Answer now.", nil
	}
	if a.MHz >= 100_000 { // Models mix up the units, and the receiver ends at 6000 MHz.
		a.MHz /= 1e6
	}
	want := wish{do: a.Action, hz: int64(a.MHz*1e6 + 0.5), kind: a.Kind, page: screens[a.Page], control: a.Control, volume: a.Volume}
	if a.Action == actListen && a.MHz == 0 && a.Station != "" {
		c, _ := called("play " + a.Station)
		c.words = cmp.Or(c.words, a.Station)
		found, _, why, err := w.byName(ctx, c)
		if err != nil || why != "" {
			return w.refused(why), err
		}
		want.of(found)
	}
	done, why, err := w.action(ctx, want, a.Record)
	if err != nil {
		return "", err
	}
	return w.put(done, why) + " Answer now.", nil
}

// action finds out what the page has to do. If that is not possible, why is the reason.
func (w *writer) action(ctx context.Context, want wish, record string) (a *Action, why string, err error) {
	allowed := w.mayStart()
	switch want.do {
	case actListen:
		if want.hz == 0 {
			return nil, "Say which station, with its frequency. aetherrf_read_signals has the strongest ones.", nil
		}
		hz, with := channel(want.hz), player(want.hz)
		if with == "" {
			kind := bands.At(max(want.hz, profile.MinHz))
			return nil, fmt.Sprintf("%s cannot be played. That is %s. %s", mhz(want.hz), kind.Title, guide(kind.Type)), nil
		}
		if why := w.able.silent(with); why != "" {
			return nil, why, nil
		}
		a := &Action{Action: want.do, Starts: allowed, UsesReceiver: true, Player: with, FrequencyHz: hz, ProfileID: w.able.recipe(with), Name: want.name, Program: want.program}
		if a.Name == "" {
			if a.Name, err = w.nameOf(ctx, hz); err != nil {
				return nil, "", err
			}
		}
		a.Title = verb[with] + a.called()
		return a, "", nil
	case actRecording:
		return w.recording(ctx, want, record)
	case actLive:
		a, why = w.live(want)
		if a != nil {
			a.Starts = allowed
		}
		return a, why, nil
	case actStop:
		return &Action{Action: want.do, Title: "Stop", Starts: true}, "", nil
	case actControl:
		a, why := w.steer(want.control, want.volume)
		return a, why, nil
	case actRefresh:
		if why := w.able.unfresh(); why != "" {
			return nil, why, nil
		}
		return &Action{Action: want.do, Title: "Look again at everything", Starts: allowed, UsesReceiver: true}, "", nil
	case actOpen:
		if record != "" {
			if _, ok, err := w.lookUp(ctx, "aetherrf_read_observations", arguments("observation_id", record)); err != nil || !ok {
				return nil, "There is no such record.", err
			}
			return &Action{Action: want.do, Title: "Open the record", ObservationID: record, Page: "#/record/" + record}, "", nil
		}
		if want.page == "" {
			return nil, "There is no such page.", nil
		}
		name := strings.TrimPrefix(want.page, "settings/")
		return &Action{Action: want.do, Title: "Open " + strings.ToUpper(name[:1]) + name[1:], Page: "#/" + want.page}, "", nil
	}
	return nil, "There is no such action. There are listen, play_recording, go_live, stop, control, refresh and open.", nil
}

// live finds the recipe for a live view.
func (w *writer) live(want wish) (*Action, string) {
	a := &Action{Action: actLive, UsesReceiver: true, Kind: want.kind, FrequencyHz: want.hz}
	if want.kind == "" {
		if why := w.able.closed(); why != "" {
			return nil, why
		}
		a.ProfileID, a.Title = w.able.sweeps(want.hz)
		if a.ProfileID == "" && want.hz > 0 {
			for _, e := range finder.Entries {
				if r := e.Recipe(); r.Sweep.StartHz <= want.hz && want.hz <= r.Sweep.StopHz && w.one.asker.MayUse(r.ID) {
					a.ProfileID, a.Title = r.ID, r.Title
					break
				}
			}
		}
		if a.ProfileID == "" {
			return nil, "No recipe that this login may use shows that live. A scan with look-closer can look there once."
		}
		a.Title = "Go live: " + a.Title
		return a, ""
	}
	r, ok := finder.DeviceRecipe(want.hz)
	if !ok {
		r, _ = finder.DeviceRecipe(433_920_000) // Where most of them are.
	}
	for _, e := range finder.Entries {
		p, reads := e.Decoder()
		if !reads || p.Class != readers[want.kind] || want.kind == bands.ReadDevices {
			continue
		}
		if at, named := bands.PicturesAt(want.hz); want.kind == picturesKind && named != (at == p.SSTV.FrequencyHz) {
			continue
		}
		r = p
	}
	if class, known := readers[want.kind]; !known || r.Class != class {
		return nil, "A live view of a kind is of aircraft, ships, devices or pictures."
	}
	if why := w.able.unread(r.Class); why != "" {
		return nil, why
	}
	if !w.one.asker.MayUse(r.ID) {
		return nil, "This person's login may not use the recipe for that. The owner can allow it."
	}
	a.FrequencyHz, a.ProfileID, a.Title = 0, r.ID, "Go live: "+r.Title
	return a, ""
}

// recording finds recorded sound or television: that of a record, or the newest, near a frequency if one was named.
func (w *writer) recording(ctx context.Context, want wish, record string) (*Action, string, error) {
	type found struct {
		ID      string    `json:"observation_id"`
		Holds   []string  `json:"holds"`
		Started time.Time `json:"started_at"`
	}
	var newest found
	with := ""
	for _, player := range []string{"audio", "video"} {
		if want.any == bands.TVBroadcast && player == "audio" {
			continue
		}
		near := map[string]any{"holds": player, "limit": 1}
		if want.hz > 0 {
			near["signal_from_hz"], near["signal_to_hz"] = want.hz-step, want.hz+step
		}
		if record != "" {
			near = map[string]any{"observation_id": record}
		}
		raw, _ := json.Marshal(near)
		text, ok, err := w.lookUp(ctx, "aetherrf_read_observations", raw)
		if err != nil {
			return nil, "", err
		}
		var got struct {
			Observations []found `json:"observations"`
		}
		if ok && json.Unmarshal([]byte(text), &got) == nil && len(got.Observations) > 0 {
			if o := got.Observations[0]; slices.Contains(o.Holds, player) && o.Started.After(newest.Started) {
				newest, with = o, player
			}
		}
	}
	if with == "" {
		return nil, "There is no recording of that. Playing it live, and pressing Record there, makes one.", nil
	}
	title := "Play the recording from " + newest.Started.In(w.one.zone).Format("15:04, 2 January")
	return &Action{Action: actRecording, Title: title, Starts: true, Player: with, ObservationID: newest.ID}, "", nil
}

// record keeps the sound or the picture of a station, if the person allowed scans. Otherwise it opens
// the live player, which has a button for it.
func (w *writer) record(ctx context.Context, hz int64) (observationID string, done bool, err error) {
	hz = channel(hz)
	if id := w.able.recorder(player(hz)); id != "" && w.mayStart() && !w.able.Held {
		s, none, err := w.run(ctx, id, "The person asked to record "+station(hz)+".", hz, nil)
		if err != nil || none == "" {
			return s.ObservationID, err == nil, err
		}
		w.did = "The person asked to record " + station(hz) + ", and that did not work: " + none + " Tell them this reason."
		return "", false, nil
	}
	a, why, err := w.action(ctx, wish{do: actListen, hz: hz}, "")
	if w.did = w.put(a, why); a != nil {
		w.did += " There they press Record to keep it, because you may not record by yourself."
	}
	return "", false, err
}

// strongest is the strongest station of a kind in the newest look at each band, or 0.
func (w *writer) strongest(ctx context.Context, kind bands.Type) (int64, error) {
	text, _, err := w.lookUp(ctx, "aetherrf_read_signals", arguments("limit", 50))
	var got struct {
		Signals []struct {
			Hz       int64  `json:"frequency_hz"`
			Type     string `json:"type"`
			Playable bool   `json:"playable"`
		} `json:"signals"`
	}
	_ = json.Unmarshal([]byte(text), &got)
	for _, s := range got.Signals {
		if s.Type == string(kind) && (s.Playable || kind == bands.TVBroadcast) {
			return channel(s.Hz), err
		}
	}
	return 0, err
}

// refused is what the model is told if nothing was done.
func (w *writer) refused(why string) string {
	return "Nothing was opened, because it is not possible now: " + why + " Tell the person this reason, and no other."
}

// called names what an action plays.
func (a Action) called() string {
	switch name := station(a.FrequencyHz); a.Name {
	case "", mhz(a.FrequencyHz):
		return name
	default:
		return a.Name + ", " + name
	}
}

// put keeps the action for the page, and returns what the model is told about it.
func (w *writer) put(a *Action, why string) string {
	if a == nil {
		return w.refused(why)
	}
	w.change(w.one, func(_ *document, t *Turn) { t.Action = a })
	// A small model takes a sentence to repeat better than a description of what to say.
	like := func(happened, words string) string {
		return happened + " Answer briefly, in the person's language, like this: “" + words + "” Do not say that you cannot do it, and do not say that you heard or saw it."
	}
	what := "“" + a.Title + "”"
	switch {
	case a.Action == actStop:
		return like("The page stopped what was playing or running live, as the person asked.", "It has stopped.")
	case a.Action == actControl:
		return like("Done just now, because the person asked for it: "+what+".", a.coming())
	case a.Action == actOpen:
		return like("A button for the person was put below your answer: "+what+".", "Press "+a.Title+" below.")
	case !a.Starts && w.one.doc.last().Operate:
		return like("A button for the person was put below your answer: "+what+". It waits for a click, because this discussion has something from outside the station in it, and then nothing starts by itself.", "Press "+a.Title+" below, and it starts on the page.")
	case !a.Starts:
		return like("A button for the person was put below your answer: "+what+". It waits for a click, because they have not allowed you to start things by yourself.", "Press "+a.Title+" below, and it starts on the page.")
	case a.Action == actRefresh:
		return like("Asked for just now, because the person wants it: "+what+". The page starts it, and nothing was received by it yet.", a.coming())
	case a.Action == actListen:
		return like("Done just now, because the person asked for it: "+what+". The player opened on the page and plays it live.", a.called()+" is playing live on the page. Press Stop there to end it.")
	case a.Action == actLive:
		return like("Done just now, because the person asked for it: "+what+". The live view opened on the page.", "The live view is open on the page, and fills as signals come in. Press Stop there to end it.")
	}
	return like("Done just now, because the person asked for it: "+what+". The player opened on the page.", "The recording is playing on the page.")
}

func arguments(name string, value any) json.RawMessage {
	raw, _ := json.Marshal(map[string]any{name: value})
	return raw
}

// guide says whether a kind of signal can be played, and if not, why.
func guide(t bands.Type) string {
	for _, k := range bands.Kinds {
		if k.Type == t {
			return k.Sound
		}
	}
	return ""
}

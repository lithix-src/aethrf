package discuss

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/profile"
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
	Page          string `json:"page,omitempty"`
}

const (
	doName = "do_on_page"

	actListen    = "listen"
	actRecording = "play_recording"
	actLive      = "go_live"
	actStop      = "stop"
	actOpen      = "open"

	keepSound = "record" // Not for the page: it is a scan that ends by itself.
)

var doTool = models.Tool{
	Name: doName,
	Description: "Does something on the person's page for them, once for each question. Use it when they want to hear, watch, stop or open something. " +
		"listen: plays a station live, with frequency_mhz. Only FM radio and NOAA weather radio have sound. " +
		"play_recording: plays recorded sound, with observation_id of a record that holds audio, or the newest one. " +
		"go_live: shows the receiver live, with kind for aircraft, ships or devices, or with frequency_mhz for a band. " +
		"stop: ends what plays or runs live. open: leads to another page. " +
		"The station answers with what happened, or why it is not possible.",
	Parameters: json.RawMessage(`{"type":"object","properties":{"action":{"type":"string","enum":["listen","play_recording","go_live","stop","open"]},` +
		`"frequency_mhz":{"type":"number","description":"Such as 98.5"},` +
		`"kind":{"type":"string","enum":["aircraft","ships","devices"]},` +
		`"observation_id":{"type":"string","maxLength":100},` +
		`"page":{"type":"string","enum":["live","find","map","history","queue","records","recipes","agents","settings","models","health"]}},` +
		`"required":["action"],"additionalProperties":false}`),
}

func (d document) last() Turn { return d.Turns[len(d.Turns)-1] }

// act does what the words of the question ask for, before the model answers.
func (w *writer) act(ctx context.Context) error {
	if !w.one.act {
		return nil
	}
	want := wished(w.one.doc.last().Question)
	if want.do == "" {
		return nil
	}
	if want.last {
		if want.hz = w.one.doc.named(); want.hz == 0 {
			return nil // The model asks which one, or finds it.
		}
	}
	if want.any != "" {
		hz, err := w.strongest(ctx, want.any)
		if err != nil {
			return err
		}
		if hz == 0 {
			w.did = "The person wants to hear a station, and no " + want.any.Title() + " is on record in the last day. Nothing was opened. Say so, and ask for a frequency or propose a scan for one."
			return nil
		}
		want.hz = hz
	}
	record := ""
	if want.do == keepSound {
		made, done, err := w.record(ctx, want.hz)
		if err != nil || !done {
			return err
		}
		want.do, record = actRecording, made
	}
	a, why, err := w.action(ctx, want, record)
	if err != nil {
		return err
	}
	w.did = w.put(a, why)
	w.direct = true                                                   // There is little to think about, and the person waits.
	if a != nil && a.FrequencyHz > 0 && len(w.one.doc.Sources) == 0 { // Enough to say what it is.
		raw, _ := json.Marshal(map[string]any{"frequency_hz": a.FrequencyHz})
		if text, ok, err := w.lookUp(ctx, "aetherrf_explain_frequency", raw); err != nil {
			return err
		} else if ok {
			w.add("aetherrf_explain_frequency", raw, text)
			w.change(w.one, func(d *document, _ *Turn) { d.Opening = len(d.Sources) })
		}
	}
	return nil
}

// brief is whether the question asks for the action and nothing else. Then there is nothing to
// look up. With its tools, qwen3.5:9b looked for a map of planes in the records, found none, and
// denied the live one that had just opened.
func (w *writer) brief() bool { return len(strings.Fields(w.one.doc.last().Question)) <= 8 }

// do is the tool for the model.
func (w *writer) do(ctx context.Context, raw json.RawMessage) (string, error) {
	var a struct {
		Action string  `json:"action"`
		MHz    float64 `json:"frequency_mhz"`
		Kind   string  `json:"kind"`
		Record string  `json:"observation_id"`
		Page   string  `json:"page"`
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
	want := wish{do: a.Action, hz: int64(a.MHz*1e6 + 0.5), kind: a.Kind, page: screens[a.Page]}
	done, why, err := w.action(ctx, want, a.Record)
	if err != nil {
		return "", err
	}
	return w.put(done, why) + " Answer now.", nil
}

// action finds out what the page has to do. If that is not possible, why is the reason.
func (w *writer) action(ctx context.Context, want wish, record string) (a *Action, why string, err error) {
	allowed := w.one.doc.last().Operate
	switch want.do {
	case actListen:
		if want.hz == 0 {
			return nil, "Say which station, with its frequency. aetherrf_read_signals has the strongest ones.", nil
		}
		hz := sounds(want.hz)
		if player(want.hz) == "" {
			kind := bands.At(max(want.hz, profile.MinHz))
			return nil, fmt.Sprintf("%s cannot be played. That is %s. %s", mhz(want.hz), kind.Title, guide(kind.Type)), nil
		}
		if why := w.able.silent(); why != "" {
			return nil, why, nil
		}
		return &Action{Action: want.do, Title: "Listen to " + mhz(hz), Starts: allowed, UsesReceiver: true, Player: player(hz), FrequencyHz: hz, ProfileID: w.able.listener()}, "", nil
	case actRecording:
		return w.recording(ctx, want.hz, record)
	case actLive:
		a, why = w.live(want)
		if a != nil {
			a.Starts = allowed
		}
		return a, why, nil
	case actStop:
		return &Action{Action: want.do, Title: "Stop", Starts: true}, "", nil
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
	return nil, "There is no such action. There are listen, play_recording, go_live, stop and open.", nil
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
		if p, reads := e.Decoder(); reads && p.Class == readers[want.kind] && want.kind != bands.ReadDevices {
			r = p
		}
	}
	if class, known := readers[want.kind]; !known || r.Class != class {
		return nil, "Live messages are of aircraft, ships or devices."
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

// recording finds recorded sound: that of a record, or the newest one, near a frequency if one was named.
func (w *writer) recording(ctx context.Context, hz int64, record string) (*Action, string, error) {
	const none = "There is no recorded sound of that."
	near := map[string]any{"holds": "audio", "limit": 1}
	if hz > 0 {
		near["signal_from_hz"], near["signal_to_hz"] = hz-step, hz+step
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
		Observations []struct {
			ID      string    `json:"observation_id"`
			Holds   []string  `json:"holds"`
			Started time.Time `json:"started_at"`
		} `json:"observations"`
	}
	if !ok || json.Unmarshal([]byte(text), &got) != nil || len(got.Observations) == 0 || !strings.Contains(strings.Join(got.Observations[0].Holds, " "), "audio") {
		return nil, none + " Listening live, and pressing Record there, makes one.", nil
	}
	o := got.Observations[0]
	title := "Play the recording from " + o.Started.In(w.one.zone).Format("15:04, 2 January")
	return &Action{Action: actRecording, Title: title, Starts: true, Player: "audio", ObservationID: o.ID}, "", nil
}

// record keeps the sound of a station, if the person allowed scans. Otherwise it opens the live
// player, which has a button for it.
func (w *writer) record(ctx context.Context, hz int64) (observationID string, done bool, err error) {
	hz = sounds(hz)
	if id := w.able.recorder(); id != "" && w.one.doc.last().Operate && !w.able.Held {
		s, none, err := w.run(ctx, id, "The person asked to record "+mhz(hz)+".", hz, nil)
		if err != nil || none == "" {
			return s.ObservationID, err == nil, err
		}
		w.did = "The person asked to record " + mhz(hz) + ", and that did not work: " + none + " Tell them this reason."
		return "", false, nil
	}
	a, why, err := w.action(ctx, wish{do: actListen, hz: hz}, "")
	if w.did = w.put(a, why); a != nil {
		w.did += " There they press Record to keep the sound, because you may not record by yourself."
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
		if s.Playable && s.Type == string(kind) {
			return sounds(s.Hz), err
		}
	}
	return 0, err
}

// put keeps the action for the page, and returns what the model is told about it.
func (w *writer) put(a *Action, why string) string {
	if a == nil {
		return "Nothing was opened, because it is not possible now: " + why + " Tell the person this reason, and no other."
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
	case a.Action == actOpen:
		return like("A button for the person was put below your answer: "+what+".", "Press "+a.Title+" below.")
	case !a.Starts:
		return like("A button for the person was put below your answer: "+what+". It waits for a click, because they have not allowed you to start things by yourself.", "Press "+a.Title+" below, and it starts above the chat.")
	case a.Action == actListen:
		return like("Done just now, because the person asked for it: "+what+". The player opened above the chat and plays it live.", mhz(a.FrequencyHz)+" is playing live above the chat. Press Stop there to end it.")
	case a.Action == actLive:
		return like("Done just now, because the person asked for it: "+what+". The live view opened above the chat.", "The live view is open above the chat, and fills as signals come in. Press Stop there to end it.")
	}
	return like("Done just now, because the person asked for it: "+what+". The player opened above the chat.", "The recording is playing above the chat.")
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

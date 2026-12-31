package discuss

import (
	"context"
	"encoding/json"
	"strings"
)

// act does what the words of the question ask for, before the model answers.
func (w *writer) act(ctx context.Context) error {
	if !w.one.act {
		return nil
	}
	q := w.wanted()
	if why, err := w.elsewhere(ctx, q); err != nil || why != "" {
		w.did, w.direct = w.refused(why), true
		return err
	}
	if w.meant.shows {
		return nil
	}
	if c, _ := called(q); c.sure && !w.meant.none() {
		return nil // “Connect us to Nimbus” is about the device, and no station has to be called so.
	}
	if raw := arranging(q); raw != nil {
		told, err := w.arrange(ctx, raw)
		w.did, w.direct = told, true
		return err
	}
	if raw := pictured(q, w.one.page); raw != nil {
		told, err := w.show(ctx, raw)
		w.did, w.direct, w.pictured = told, true, w.one.doc.last().Show != nil
		return err
	}
	want, err := w.wants(ctx, q)
	if err != nil || want.do == "" && want.why == "" {
		return err
	}
	if want.why != "" {
		w.did, w.direct = w.refused(want.why), true
		return nil
	}
	if want.last {
		if want.hz = w.that(q); want.hz == 0 {
			return nil // The model asks which one, or finds it.
		}
	}
	if want.any != "" && want.do == actListen {
		hz, err := w.strongest(ctx, want.any)
		if err != nil {
			return err
		}
		if hz == 0 {
			w.did = "The person wants a station, and no " + want.any.Title() + " is on record in the last day. Nothing was opened. Say so, and ask for a frequency or propose a scan for one."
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

// wants is what a question asks the page to do. First comes what is about the page and what the station
// knows by name, and then what the words say by themselves.
func (w *writer) wants(ctx context.Context, q string) (wish, error) {
	if aQuestion.MatchString(q) || declined.MatchString(q) {
		return wish{}, nil
	}
	if control, volume := steered(q); control != "" && w.one.page != nil {
		// What plays nowhere can still be played or recorded. So these two may mean another station.
		if on := w.one.page.Playing != nil; on || control != "play" && control != "start_recording" {
			return wish{do: actControl, control: control, volume: volume}, nil
		}
	}
	if m := toNext.FindStringSubmatch(q); m != nil {
		one, why, err := w.next(ctx, !strings.EqualFold(m[len(m)-3], "next"))
		return wish{do: actListen, hz: one.hz, why: why}, err
	}
	c, rest := called(q)
	if hz := weatherChannel(q); hz > 0 && (c.sure || toPlay.MatchString(q)) {
		return wish{do: actListen, hz: hz}, nil
	}
	if c.words != "" {
		one, fits, why, err := w.byName(ctx, c)
		none := fits == 0 && c.sure && tuned(q) == 0 && kindHere(q) == "" && (!aChannel.MatchString(rest) || otherwise.MatchString(rest)) && !aboutTheAir.MatchString(c.words)
		switch {
		case err != nil:
			return wish{}, err
		case fits == 1:
			want := wish{}
			if toKeep.MatchString(q) {
				want.do = keepSound
			}
			want.of(one)
			return want, nil
		case fits > 1, none:
			return wish{why: why}, nil
		}
	}
	if !c.sure {
		return wished(q), nil
	}
	if kind := kindHere(q); kind != "" {
		return wish{do: actLive, kind: kind, hz: tuned(q)}, nil
	}
	return wished(rest), nil
}

// brief is whether the question asks for the action and nothing else. Then there is nothing to
// look up. With its tools, qwen3.5:9b looked for a map of planes in the records, found none, and
// denied the live one that had just opened.
func (w *writer) brief() bool { return len(strings.Fields(w.wanted())) <= 8 }

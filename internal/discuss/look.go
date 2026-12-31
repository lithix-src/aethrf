package discuss

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/live"
	"github.com/lithix-src/aetherrf/internal/mcp"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/snapshot"
)

const (
	liveView = "live_view"
	liveWait = 5 * time.Second // Long enough to see what comes and goes.

	mostLook   = 6500 // Characters of the first look, and of each closer one.
	mostCloser = 2500
	// mostReading is for who was heard in one short reading.
	mostReading = 3000
	mostFollow  = 2
)

// look answers the question what is on the air before the model does, if it was asked for: from
// the live view, or from a scan of its own with what deserves a closer look. Small models do not
// take these steps reliably, but explain well what comes out of them.
func (w *writer) look(ctx context.Context) error {
	t := w.one.doc.Turns[len(w.one.doc.Turns)-1]
	t.Question = w.wanted()
	if w.did != "" || w.apart() || !w.one.look || w.one.doc.About.ObservationID != "" && !asksToScan.MatchString(t.Question) || !aboutNow(t.Question) {
		return nil
	}
	first := len(w.one.doc.Sources)
	looked := Looked{From: fromRecords}
	defer func() {
		w.change(w.one, func(d *document, t *Turn) {
			t.Looked = &looked
			if looked.From == fromRecords {
				return
			}
			d.Looks = nil
			for n := first; n < len(d.Sources); n++ {
				d.Looks = append(d.Looks, n+1)
			}
		})
	}()
	if at, ok, err := w.watch(ctx); err != nil || ok {
		looked.From, looked.At = fromLive, at
		if err == nil && fits(t.Question, w.one.doc.About).around {
			// The live view covers its own range, and this says who was heard elsewhere, and when.
			raw := json.RawMessage(`{"limit":1}`)
			var text string
			if text, ok, err = w.lookUp(ctx, "aetherrf_read_signals", raw); ok && err == nil {
				w.keep("aetherrf_read_signals", raw, text, mostReading)
			}
		}
		return err
	}
	p := fits(t.Question, w.one.doc.About)
	if outside := w.one.doc.fromOutside(); !t.Operate || outside {
		w.offer, _ = json.Marshal(map[string]any{"profile_id": p.id, "why": p.why, "range": p.at})
		looked.Detail = "Scanning was not allowed for this question."
		if outside {
			looked.Detail = "After a search on the internet, or an answer of a tool of the owner's own, only a person starts scans in this discussion."
		}
		return nil
	}
	s, none, err := w.plan(ctx, p.id, p.why, p.at)
	if err != nil || none != "" {
		looked.Detail = none
		return err
	}
	tool := "aetherrf_read_snapshot"
	if p.reads {
		tool = "aetherrf_read_observations"
	}
	if _, err := w.read(ctx, tool, s.ObservationID, mostLook); err != nil {
		return err
	}
	if len(w.one.doc.Sources) == first {
		looked.Detail = "The new scan could not be read."
		return nil
	}
	looked.From, looked.At = fromScan, stamp(w.station.Now())
	// The person sees it while the model still reads. The model may choose another visual.
	record, _ := json.Marshal(map[string]any{"observation_id": s.ObservationID})
	if _, err := w.show(ctx, record); err != nil {
		return err
	}
	if p.id != finder.Check {
		return nil
	}
	if p.around {
		looked.Detail, err = w.around(ctx)
		return err
	}
	return w.follow(ctx, w.whole)
}

// afterLook tells the model what the station did for the newest question.
func (d document) afterLook() string {
	l := d.Turns[len(d.Turns)-1].Looked
	if l == nil {
		return ""
	}
	switch from := d.Looks; l.From {
	case fromLive:
		return fmt.Sprintf("Source [%d] is what the receiver gets now, in the live view. Answer from it. Sources after it are older records of other ranges.\n\n", from[0])
	case fromScan:
		more := ""
		if around := fits(d.Turns[len(d.Turns)-1].Question, d.About).around; around {
			return fmt.Sprintf("The station looked and listened just now for this question. Source [%d] is a scan of everything, and the sources after it are short readings of messages. %s "+
				"Answer from them. Say what is there with one line for each of the kinds, not several signals of one kind. Then say for aircraft, for ships and for sensors who was heard. "+
				"If none was heard, say that too, for how long it listened, and that this does not mean that none is there. End with one thing that the person could do next.\n\n", from[0], l.Detail)
		} else if len(from) > 1 {
			more = fmt.Sprintf(" The sources after it, up to [%d], are closer looks at what stood out there.", from[len(from)-1])
		}
		return fmt.Sprintf("The station scanned just now for this question. Source [%d] is the result.%s Answer from them. Say what was found. Where a signal's reading is doubtful, say so and why. End with one thing that the person could do next about one of these signals: go live there on the page, listen if it is FM or weather radio, or ask again later to see whether it stays.\n\n", from[0], more)
	}
	return "There was no new look at what is on the air: " + l.Detail + " The sources are older records. Say so, with their time.\n\n"
}

// follow looks closer at what the snapshot of everything names first.
func (w *writer) follow(ctx context.Context, text string) error {
	var found struct {
		Snapshot struct {
			Closer []snapshot.Closer `json:"look_closer"`
		} `json:"snapshot"`
	}
	_ = json.Unmarshal([]byte(text), &found)
	done := 0
	for _, c := range found.Snapshot.Closer {
		if done == mostFollow || c.ProfileID == "" || !w.one.asker.MayUse(c.ProfileID) {
			continue
		}
		s, none, err := w.plan(ctx, c.ProfileID, c.Why, c.Range)
		if err != nil {
			return err
		}
		if none != "" {
			continue
		}
		done++
		tool := "aetherrf_read_snapshot"
		if c.Action == snapshot.ReadMessages {
			tool = "aetherrf_read_observations"
		}
		if _, err := w.read(ctx, tool, s.ObservationID, mostCloser); err != nil {
			return err
		}
	}
	return nil
}

// plan starts a scan of the station's own, which does not count as one of the model's.
func (w *writer) plan(ctx context.Context, id, why string, at *profile.Range) (mcp.Scan, string, error) {
	if w.looks >= w.one.limits.Count(limits.Looks) {
		w.reached(limits.Looks, "The station takes at most %d looks for one question, and left out the others.")
		return mcp.Scan{}, "The station has taken all the looks that it may for one question.", nil
	}
	s, none, err := w.run(ctx, id, why, 0, at)
	w.looks = w.scans
	return s, none, err
}

// around listens for aircraft, ships and sensors, one after the other. Their messages are short,
// so a scan of everything rarely meets one, and stronger signals would hide it. missed says for
// which it could not listen.
func (w *writer) around(ctx context.Context) (missed string, err error) {
	for _, p := range finder.Around {
		if !w.one.asker.MayUse(p.ID) {
			missed += p.Title + ": this login may not use it. "
			continue
		}
		s, none, err := w.plan(ctx, p.ID, "A scan of everything misses such short messages.", nil)
		if err != nil {
			return "", err
		}
		if none != "" {
			missed += p.Title + ": " + none + " "
			continue
		}
		if _, err := w.read(ctx, "aetherrf_read_observations", s.ObservationID, mostReading); err != nil {
			return "", err
		}
	}
	if missed != "" {
		missed = "It could not listen for everything. " + strings.TrimSpace(missed)
	}
	return missed, nil
}

// watch takes what the live view shows. It starts and ends nothing, and does not keep the
// session going.
func (w *writer) watch(ctx context.Context) (at string, ok bool, err error) {
	id, session, simulated := w.station.Watched(ctx, w.one.asker)
	if session == nil {
		return "", false, nil
	}
	w.change(w.one, func(_ *document, t *Turn) { t.Doing = "Looking at the live view" })
	frames, senders := collect(ctx, session)
	if ctx.Err() != nil {
		return "", false, ctx.Err()
	}
	if len(frames) == 0 && senders == nil {
		return "", false, nil
	}
	now := w.station.Now()
	text, err := json.Marshal(struct {
		Live     bool              `json:"live"`
		Senders  json.RawMessage   `json:"heard,omitempty"`
		Snapshot snapshot.Snapshot `json:"snapshot"`
	}{true, senders, snapshot.Of(frames, snapshot.Options{To: now, Simulated: simulated, ReadsMessages: senders != nil})})
	if err != nil {
		return "", false, err
	}
	arguments, _ := json.Marshal(map[string]any{"job_id": id})
	w.keep(liveView, arguments, ranges(megahertz(local(string(text), w.one.zone))), mostLook)
	return stamp(now), true, nil
}

// collect listens to a session for a moment. senders is the last list of who was heard.
func collect(ctx context.Context, s *live.Session) (frames []snapshot.Frame, senders json.RawMessage) {
	watcher := s.Watch(false)
	defer watcher.Leave()
	enough := time.After(liveWait)
	for {
		select {
		case <-ctx.Done():
			return nil, nil
		case <-enough:
			return frames, senders
		case line, open := <-watcher.Messages():
			if !open {
				return frames, senders
			}
			var m struct {
				Type       string    `json:"type"`
				At         time.Time `json:"at"`
				StartHz    int64     `json:"start_hz"`
				BinWidthHz float64   `json:"bin_width_hz"`
				OffsetDB   float64   `json:"offset_db"`
				ScaleDB    float64   `json:"scale_db"`
				Data       []byte    `json:"data"`
			}
			if strings.HasPrefix(string(line), `{"type":"audio"`) || json.Unmarshal(line, &m) != nil {
				continue
			}
			switch m.Type {
			case "spectrum":
				frames = append(frames, snapshot.Frame{At: m.At, Sweeps: 1, Spectrum: evidence.Spectrum{StartHz: m.StartHz, BinWidthHz: m.BinWidthHz, OffsetDB: m.OffsetDB, ScaleDB: m.ScaleDB, Data: m.Data}})
			case "aircraft", "ships", "devices":
				senders = json.RawMessage(line)
			}
		}
	}
}

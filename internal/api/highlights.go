package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/coverage"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/highlights"
	"github.com/lithix-src/aetherrf/internal/journal"
)

// before is how long before a record it matters that nobody was watching.
const before = time.Hour

// highlighted is a highlight with the review that holds for it.
type highlighted struct {
	highlights.Highlight
	Review object `json:"review,omitempty"`
	holds  []journal.Review
}

// find works out the highlights of a record, with their reviews.
func (s *Server) find(ctx context.Context, o journal.Observation) (highlights.Result, []highlighted, error) {
	record, err := s.recordOf(ctx, o)
	if err != nil {
		return highlights.Result{}, nil, err
	}
	found := highlights.Find(record)
	reviews, err := s.journal.Reviews(ctx, o)
	out := []highlighted{}
	for _, h := range found.Highlights {
		one := highlighted{Highlight: h}
		for _, v := range reviews {
			if h.Same(v.Kind, v.Subject, v.FrequencyHz) {
				one.holds = append(one.holds, v)
			}
		}
		if len(one.holds) > 0 {
			one.Review = reviewJSON(one.holds[0])
		}
		out = append(out, one)
	}
	return found, out, err
}

func reviewJSON(v journal.Review) object {
	out := object{"observation_id": v.ObservationID, "reviewed_at": journal.Stamp(v.ReviewedAt)}
	set(out, "note", v.Note)
	return out
}

// recordOf gathers what the rules look at.
func (s *Server) recordOf(ctx context.Context, o journal.Observation) (highlights.Record, error) {
	r := highlights.Record{
		ID: o.ID, Recipe: recipeOf(o), Simulated: o.Mode == evidence.ModeSimulation, Manual: o.ConfigSource == evidence.ManualOverride,
		Gains: o.Gains, Dropouts: o.Dropouts, Examined: o.Examined, Expired: o.SpectrumState != "available", Signals: o.Signals, StationText: o.StationText, Alerts: o.Alerts,
	}
	for _, one := range o.Recordings {
		r.Receptions = append(r.Receptions, highlights.Reception{FrequencyHz: one.FrequencyHz, Reception: one.Reception})
	}
	var err error
	if r.Blind, err = s.blindBefore(ctx, o); err != nil {
		return r, err
	}
	if o.Decoded != nil {
		r.Reads, r.ReadingKind = true, o.Decoded.Kind
		r.Read, err = s.whoWasRead(ctx, o)
		return r, err
	}
	if r.Recipe.Sweep == nil || r.Expired {
		return r, nil
	}
	c, err := s.compare(ctx, o.ID, "")
	switch {
	case errors.Is(err, journal.ErrSpectrumExpired): // Retention was faster.
		r.Expired = true
		return r, nil
	case err != nil:
		return r, err
	case c.state == "not_comparable":
		return r, nil
	}
	r.Compared = &highlights.Comparison{Scans: len(c.scans), TooFew: c.state == "too_few_scans", Unchanged: c.report.Unchanged}
	if n := len(c.scans); n > 0 {
		r.Compared.From, r.Compared.To = journal.Stamp(c.scans[0].StartedAt), journal.Stamp(o.EndedAt)
		r.Compared.Span, r.Compared.Swings = time.Duration(o.StartedAt-c.scans[0].StartedAt)*time.Millisecond, c.swings
	}
	for _, x := range c.report.Changes {
		r.Compared.Changes = append(r.Compared.Changes, highlights.Change{Change: x, Detail: inWords(x, len(c.scans)), Actions: actions(x)})
	}
	return r, nil
}

func (s *Server) whoWasRead(ctx context.Context, o journal.Observation) (evidence.Decoded, error) {
	d := evidence.Decoded{Messages: o.Decoded.Messages, HeardOnce: o.Decoded.HeardOnce}
	items, err := s.journal.DecodedItems(ctx, o.ID, o.Decoded.Kind)
	if err != nil {
		return d, err
	}
	all, err := json.Marshal(map[string]any{o.Decoded.Kind: items})
	if err != nil {
		return d, err
	}
	err = json.Unmarshal(all, &d) // The names of the kinds are those of the fields.
	return d, err
}

func (s *Server) blindBefore(ctx context.Context, o journal.Observation) (highlights.Blind, error) {
	from := o.StartedAt - before.Milliseconds()
	b := highlights.Blind{ReceiverID: o.ReceiverID, From: journal.Stamp(from), To: journal.Stamp(o.StartedAt)}
	spans, err := s.journal.Coverage(ctx, from, o.StartedAt, s.source.Live().NowMS, "", o.ReceiverID)
	for i, sp := range spans {
		switch sp.State {
		case coverage.StationOffline, coverage.HardwareFault, coverage.ReceiverUnavailable:
			if b.Total == 0 {
				b.Segment = i
			}
			b.Total += time.Duration(sp.To-sp.From) * time.Millisecond
		case coverage.Observed, coverage.Simulation, coverage.Idle, coverage.NoRecord:
		}
	}
	return b, err
}

func (s *Server) highlights(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	o, err := s.journal.Observation(r.Context(), r.PathValue("observation_id"))
	if err != nil {
		return nil, err
	}
	found, items, err := s.find(r.Context(), o)
	if err != nil {
		return nil, err
	}
	out := object{"observation_id": o.ID, "complete": found.Incomplete == "", "summary": found.Summary, "highlights": items}
	set(out, "incomplete_because", found.Incomplete)
	return out, nil
}

// toReview goes through the newest records and returns what nobody has looked at.
func (s *Server) toReview(r *http.Request) (any, error) {
	p := query(r, "limit", "page_token")
	page := p.pageOf(p.integer("limit", 20, 1, 50))
	if p.err != nil {
		return nil, p.err
	}
	records, more, err := s.journal.Observations(r.Context(), journal.ObservationFilter{}, page)
	if err != nil {
		return nil, err
	}
	items := []object{}
	for _, o := range records {
		_, found, err := s.find(r.Context(), o)
		if err != nil {
			return nil, err
		}
		for _, h := range found {
			if h.Weight == highlights.Look && h.Review == nil {
				items = append(items, object{
					"observation_id": o.ID, "profile_id": recipeOf(o).ID, "started_at": journal.Stamp(o.StartedAt), "highlight": h,
				})
			}
		}
	}
	out := object{"records_examined": len(records), "items": items}
	if more {
		out["next_page_token"] = pageToken(records[len(records)-1].Position)
	}
	return out, nil
}

// named returns the highlight that a request is about.
func (s *Server) named(r *http.Request) (h highlighted, err error) {
	o, err := s.journal.Observation(r.Context(), r.PathValue("observation_id"))
	if err != nil {
		return h, err
	}
	_, found, err := s.find(r.Context(), o)
	if err != nil {
		return h, err
	}
	for _, one := range found {
		if one.ID == r.PathValue("highlight_id") {
			return one, nil
		}
	}
	return h, journal.ErrNotFound
}

func (o operations) putReview(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Note *string `json:"note"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	v := journal.Review{ObservationID: r.PathValue("observation_id"), HighlightID: r.PathValue("highlight_id")}
	if b.Note != nil {
		v.Note = *b.Note
		if len(v.Note) < 1 || len(v.Note) > 500 {
			return nil, invalid("note must be 1 to 500 bytes")
		}
	}
	h, err := o.named(r)
	if err != nil {
		return nil, err
	}
	v.Kind, v.Subject, v.FrequencyHz = h.Kind, h.Subject, h.FrequencyHz
	if v, err = o.control.PutReview(r.Context(), p, v); err != nil {
		return nil, err
	}
	return reviewJSON(v), nil
}

func (o operations) deleteReview(r *http.Request, p authority.Principal) (any, error) {
	h, err := o.named(r)
	if err != nil {
		return nil, err
	}
	if err := o.control.RemoveReviews(r.Context(), p, r.PathValue("observation_id"), h.ID, h.holds); err != nil {
		return nil, err
	}
	return &reply{status: http.StatusNoContent}, nil
}

package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // The container has no time zones of its own.
	"unicode/utf8"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/discuss"
	"github.com/lithix-src/aetherrf/internal/journal"
)

// longestWait is in seconds. The server ends any answer after 30.
const longestWait = 20

type questionBody struct {
	Question *string         `json:"question"`
	Depth    string          `json:"depth"`
	Operate  bool            `json:"operate"`
	Look     bool            `json:"look"`
	Act      bool            `json:"act"`
	Spoken   bool            `json:"spoken"`
	Memory   bool            `json:"memory"`
	TimeZone *string         `json:"time_zone"`
	Page     *discuss.OnPage `json:"page"`
}

func (f *fields) question(b questionBody, p authority.Principal) discuss.Ask {
	q := strings.TrimSpace(given(f, "question", b.Question))
	f.check(q != "" && utf8.RuneCountInString(q) <= 2000, "question must have 1 to 2000 characters")
	f.check(b.Depth == "" || b.Depth == "plain" || b.Depth == "technical", "depth must be plain or technical")
	if b.Depth == "" {
		b.Depth = "plain"
	}
	if b.Operate && !p.May(authority.Entrust) && f.err == nil {
		f.err = authority.Forbidden("only a login that may scan itself can let the model scan")
	}
	var zone *time.Location
	if b.TimeZone != nil {
		var err error
		zone, err = time.LoadLocation(*b.TimeZone)
		f.check(err == nil && *b.TimeZone != "" && *b.TimeZone != "Local", "time_zone must be an IANA name such as America/New_York")
	}
	if err := b.Page.Check(); err != nil {
		f.check(false, "%s", err.Error())
	}
	return discuss.Ask{Page: b.Page, Question: q, Depth: b.Depth, Operate: b.Operate, Look: b.Look, Act: b.Act, Spoken: b.Spoken, Memory: b.Memory, Zone: zone}
}

// optionalKey is the idempotency key, or "" if there is none.
func (f *fields) optionalKey(r *http.Request) string {
	if len(r.Header.Values("Idempotency-Key")) == 0 {
		return ""
	}
	key, err := idempotencyKey(r)
	if err != nil && f.err == nil {
		f.err = err
	}
	return key
}

// asked tells a question that was asked now from one that was asked before.
func asked(v discuss.View, replayed bool, err error) (any, error) {
	if replayed {
		return v, err
	}
	return &reply{http.StatusAccepted, v}, err
}

func (o operations) startDiscussion(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		questionBody
		Connection string `json:"connection"`
		About      struct {
			ObservationID *string `json:"observation_id"`
			HighlightID   *string `json:"highlight_id"`
			FrequencyHz   *int64  `json:"frequency_hz"`
		} `json:"about"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	ask := f.question(b.questionBody, p)
	ask.Key = f.optionalKey(r)
	ask.Connection = b.Connection
	if b.About.ObservationID != nil {
		ask.About.ObservationID = *b.About.ObservationID
		f.check(ask.About.ObservationID != "", "observation_id must not be empty")
	}
	if b.About.HighlightID != nil {
		ask.About.HighlightID = *b.About.HighlightID
		f.check(ask.About.HighlightID != "" && b.About.ObservationID != nil, "highlight_id needs an observation_id")
	}
	if b.About.FrequencyHz != nil {
		ask.About.FrequencyHz = f.integer("frequency_hz", b.About.FrequencyHz, 1, 1_000_000_000_000)
	}
	if f.err != nil {
		return nil, f.err
	}
	if err := o.exists(r, ask.About); err != nil {
		return nil, err
	}
	return asked(o.control.Discussions().Start(r.Context(), p, ask))
}

// exists finds out whether there is something to talk about before the model is asked.
func (o operations) exists(r *http.Request, about discuss.About) error {
	if about.ObservationID == "" {
		return nil
	}
	record, err := o.journal.Observation(r.Context(), about.ObservationID)
	if err != nil || about.HighlightID == "" {
		return err
	}
	_, all, err := o.find(r.Context(), record)
	if err != nil {
		return err
	}
	for _, h := range all {
		if h.ID == about.HighlightID {
			return nil
		}
	}
	return journal.ErrNotFound
}

func (o operations) askAgain(r *http.Request, p authority.Principal) (any, error) {
	var b questionBody
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	ask := f.question(b, p)
	ask.Key = f.optionalKey(r)
	if f.err != nil {
		return nil, f.err
	}
	return asked(o.control.Discussions().Again(r.Context(), p, r.PathValue("discussion_id"), ask))
}

func (o operations) discussion(r *http.Request, p authority.Principal) (any, error) {
	q := query(r, "wait_seconds")
	wait := q.integer("wait_seconds", 0, 0, longestWait)
	if q.err != nil {
		return nil, q.err
	}
	return o.control.Discussions().Wait(r.Context(), p, r.PathValue("discussion_id"), time.Duration(wait)*time.Second)
}

func (o operations) stopAnswer(r *http.Request, p authority.Principal) (any, error) {
	return o.control.Discussions().Stop(r.Context(), p, r.PathValue("discussion_id"))
}

func (o operations) deleteDiscussion(r *http.Request, p authority.Principal) (any, error) {
	return &reply{status: http.StatusNoContent}, o.control.Discussions().Remove(r.Context(), p, r.PathValue("discussion_id"))
}

func (o operations) discussionSource(r *http.Request, p authority.Principal) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	n, err := strconv.Atoi(r.PathValue("number"))
	if err != nil {
		return nil, journal.ErrNotFound
	}
	title, text, err := o.control.Discussions().SourceText(r.Context(), p, r.PathValue("discussion_id"), n)
	return object{"number": n, "title": title, "text": text}, err
}

func (o operations) discussions(r *http.Request, p authority.Principal) (any, error) {
	q := query(r, "observation_id", "limit", "page_token")
	page := q.page()
	if q.err != nil {
		return nil, q.err
	}
	found, more, err := o.control.Discussions().List(r.Context(), p, journal.DiscussionQuery{ObservationID: q.values.Get("observation_id")}, page)
	if err != nil {
		return nil, err
	}
	items := []object{}
	for _, d := range found {
		items = append(items, object{
			"id": d.ID, "about": json.RawMessage(d.About), "first_question": d.First, "connection": d.Connection, "client_id": d.ClientID, "state": d.State,
			"questions": d.Questions, "created_at": journal.Stamp(d.CreatedAt), "updated_at": journal.Stamp(d.UpdatedAt),
		})
	}
	out := object{"discussions": items}
	if more {
		out["next_page_token"] = pageToken(found[len(found)-1].Position)
	}
	return out, nil
}

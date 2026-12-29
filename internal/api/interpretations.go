package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/discuss"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// Who wrote an interpretation.
const (
	byLocalAgent = "local_agent"
	byAgent      = "agent"
	byLogin      = "login"
)

// keptBody is what the journal keeps of an interpretation, in the form of the contract.
type keptBody struct {
	Model     string           `json:"model,omitempty"`
	Question  string           `json:"question,omitempty"`
	WrittenAt string           `json:"written_at,omitempty"`
	Cut       bool             `json:"cut,omitempty"`
	Parts     []discuss.Part   `json:"parts"`
	Sources   []discuss.Source `json:"sources"`
}

func (s *Server) interpretations(r *http.Request, caller authority.Principal) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	id := r.PathValue("observation_id")
	all, err := s.journal.Interpretations(r.Context(), id)
	if err != nil {
		return nil, err
	}
	items := []any{}
	for _, v := range all {
		one, err := s.interpretationJSON(r, caller, v)
		if err != nil {
			return nil, err
		}
		items = append(items, one)
	}
	return object{"observation_id": id, "interpretations": items}, nil
}

func (s *Server) interpretationJSON(r *http.Request, caller authority.Principal, v journal.Interpretation) (object, error) {
	o := object{}
	if err := json.Unmarshal(v.Body, &o); err != nil {
		return nil, err
	}
	o["id"], o["observation_id"], o["author"], o["created_at"] = v.ID, v.ObservationID, v.Author, journal.Stamp(v.CreatedAt)
	if caller.Sees(v.Who) {
		setWho(o, v.Who)
	}
	jobs, err := s.journal.ApprovedBy(r.Context(), v.ID)
	if err != nil {
		return nil, err
	}
	follow := []object{}
	for _, f := range v.FollowUps {
		one := object{"profile_id": f.ProfileID, "title": f.Title, "why": f.Why}
		if f.Range != nil {
			one["range"] = f.Range
		}
		for _, j := range jobs {
			if f.Asks(j.ProfileID, &j.Overrides) {
				approved := object{"at": journal.Stamp(j.RequestedAt), "state": j.State}
				set(approved, "reason", j.Reason)
				set(approved, "observation_id", j.ObservationID)
				one["approved"] = approved
				break // The newest.
			}
		}
		follow = append(follow, one)
	}
	o["follow_ups"] = follow
	return o, nil
}

func (o operations) interpret(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		DiscussionID *string `json:"discussion_id"`
		Turn         *int64  `json:"turn"`
		Text         *string `json:"text"`
		FollowUps    []struct {
			ProfileID *string        `json:"profile_id"`
			Range     *profile.Range `json:"range"`
			Why       *string        `json:"why"`
		} `json:"follow_ups"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	v := journal.Interpretation{ObservationID: r.PathValue("observation_id")}
	var body keptBody
	if b.DiscussionID != nil || b.Turn != nil {
		f.check(b.Text == nil && b.FollowUps == nil, "give discussion_id and turn, or a text")
		id, turn := f.label("discussion_id", b.DiscussionID), f.integer("turn", b.Turn, 1, 20)
		if f.err != nil {
			return nil, f.err
		}
		if !p.May(authority.Converse) {
			return nil, authority.Forbidden("this credential lacks discuss, which keeping an answer needs")
		}
		t, sources, err := o.control.Discussions().Answer(r.Context(), p, id, int(turn))
		if err != nil {
			return nil, err
		}
		body = keptBody{Model: t.Model, Question: t.Question, WrittenAt: t.EndedAt, Cut: t.Cut, Parts: t.Parts, Sources: sources}
		for _, x := range t.Proposals {
			v.FollowUps = append(v.FollowUps, journal.FollowUp{ProfileID: x.ProfileID, Title: x.Title, Range: x.Range, Why: x.Why})
		}
		v.Author, v.Origin = byLocalAgent, fmt.Sprintf("%s/%d", id, turn)
	} else {
		text := strings.TrimSpace(given(f, "text", b.Text))
		f.check(text != "" && utf8.RuneCountInString(text) <= 4000, "text must have 1 to 4000 characters")
		f.check(len(b.FollowUps) <= 3, "follow_ups can be at most 3")
		for _, x := range b.FollowUps {
			why := strings.TrimSpace(given(f, "why", x.Why))
			f.check(why != "" && utf8.RuneCountInString(why) <= 500, "why must have 1 to 500 characters")
			v.FollowUps = append(v.FollowUps, journal.FollowUp{ProfileID: f.slug("profile_id", x.ProfileID), Range: x.Range, Why: why})
		}
		if f.err != nil {
			return nil, f.err
		}
		if !p.May(authority.SubmitJob) {
			return nil, authority.Forbidden("this credential lacks submit, which a text of its own needs")
		}
		body = keptBody{Parts: []discuss.Part{{Text: text, Kind: "text"}}, Sources: []discuss.Source{}}
		v.Author = byLogin
		if p.Kind == authority.Agent {
			v.Author = byAgent
		}
		raw, err := json.Marshal([]any{p.ID(), text, v.FollowUps})
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(raw)
		v.Origin = hex.EncodeToString(sum[:])
	}
	var err error
	if v.Body, err = json.Marshal(body); err != nil {
		return nil, err
	}
	out, added, err := o.control.Interpret(r.Context(), p, v)
	if err != nil {
		return nil, err
	}
	shown, err := o.interpretationJSON(r, p, out)
	if err != nil || !added {
		return shown, err
	}
	return &reply{http.StatusCreated, shown}, nil
}

func (o operations) removeInterpretation(r *http.Request, p authority.Principal) (any, error) {
	v, err := o.journal.Interpretation(r.Context(), r.PathValue("interpretation_id"))
	if err != nil {
		return nil, err
	}
	// Someone else's is as good as none. It says nothing about who may see it.
	if v.ObservationID != r.PathValue("observation_id") || !p.Owns(v.Who) {
		return nil, journal.ErrNotFound
	}
	return &reply{status: http.StatusNoContent}, o.control.RemoveInterpretation(r.Context(), p, v)
}

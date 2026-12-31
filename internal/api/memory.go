package api

import (
	"net/http"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/discuss"
	"github.com/lithix-src/aetherrf/internal/journal"
)

// talkRoutes are the discussions with the owner's model, and what it remembers of them.
func (o operations) talkRoutes() map[string]map[string]route {
	return map[string]map[string]route{
		"/v1/discussions":                                           {"GET": {authority.Converse, o.discussions}, "POST": {authority.Converse, o.startDiscussion}},
		"/v1/discussions/{discussion_id}":                           {"GET": {authority.Converse, o.discussion}, "DELETE": {authority.Converse, o.deleteDiscussion}},
		"/v1/discussions/{discussion_id}/questions":                 {"POST": {authority.Converse, o.askAgain}},
		"/v1/discussions/{discussion_id}/stop":                      {"POST": {authority.Converse, o.stopAnswer}},
		"/v1/discussions/{discussion_id}/sources/{number}":          {"GET": {authority.Converse, o.discussionSource}},
		"/v1/discussions/{discussion_id}/questions/{number}/speech": {"GET": {authority.Converse, o.speakAnswer}},
		"/v1/discussions/{discussion_id}/calls/{number}":            {"POST": {authority.Converse, o.approveCall}},
		"/v1/memory":                 {"GET": {authority.Converse, o.memory}},
		"/v1/memory/notes":           {"POST": {authority.Converse, o.addNote}, "DELETE": {authority.Converse, o.forgetNotes}},
		"/v1/memory/notes/{note_id}": {"PUT": {authority.Converse, o.changeNote}, "DELETE": {authority.Converse, o.forgetNote}},
	}
}

func noteJSON(n journal.Note) object {
	return object{"id": n.ID, "text": n.Text, "created_at": journal.Stamp(n.CreatedAt), "changed_at": journal.Stamp(n.ChangedAt)}
}

func (o operations) memory(r *http.Request, p authority.Principal) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	kept, earlier, err := o.control.Discussions().Memory(r.Context(), p)
	if err != nil {
		return nil, err
	}
	notes, talks := []object{}, []object{}
	for _, n := range kept {
		notes = append(notes, noteJSON(n))
	}
	for _, d := range earlier {
		talks = append(talks, object{"id": d.ID, "question": d.Question, "at": journal.Stamp(d.At)})
	}
	return object{"notes": notes, "most_notes": journal.MostNotes, "discussions": talks}, nil
}

// noteText reads the words of a note, tidied as they are kept.
func noteText(r *http.Request) (string, error) {
	var b struct {
		Text *string `json:"text"`
	}
	if err := decode(r, &b); err != nil {
		return "", err
	}
	f := &fields{}
	text, refusal := discuss.TidyNote(given(f, "text", b.Text))
	f.check(refusal == "", "text: %s", refusal)
	return text, f.err
}

func (o operations) addNote(r *http.Request, p authority.Principal) (any, error) {
	text, err := noteText(r)
	if err != nil {
		return nil, err
	}
	n, added, err := o.control.KeepNote(r.Context(), p, text)
	if err != nil || !added {
		return noteJSON(n), err
	}
	return &reply{http.StatusCreated, noteJSON(n)}, nil
}

func (o operations) changeNote(r *http.Request, p authority.Principal) (any, error) {
	text, err := noteText(r)
	if err != nil {
		return nil, err
	}
	n, err := o.control.ChangeNote(r.Context(), p, r.PathValue("note_id"), text)
	return noteJSON(n), err
}

func (o operations) forgetNote(r *http.Request, p authority.Principal) (any, error) {
	return &reply{status: http.StatusNoContent}, o.control.ForgetNote(r.Context(), p, r.PathValue("note_id"))
}

func (o operations) forgetNotes(r *http.Request, p authority.Principal) (any, error) {
	return &reply{status: http.StatusNoContent}, o.control.ForgetNotes(r.Context(), p)
}

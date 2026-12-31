package discuss

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
)

// find returns a discussion that p may see. The one that is being answered is newer in
// memory than on the disk.
func (e *Engine) find(ctx context.Context, p authority.Principal, id string) (journal.Discussion, document, error) {
	var row journal.Discussion
	var d document
	e.mu.Lock()
	live := e.now != nil && e.now.row.ID == id
	if live {
		row, d = e.now.row, e.now.doc.copied()
	}
	e.mu.Unlock()
	if !live {
		var err error
		if row, d, err = e.stored(ctx, id); err != nil {
			return row, d, err
		}
	}
	if p.Kind != authority.Owner && row.ClientID != p.ClientID {
		return row, d, journal.ErrNotFound
	}
	return row, d, nil
}

// stored reads a discussion from the disk.
func (e *Engine) stored(ctx context.Context, id string) (row journal.Discussion, d document, err error) {
	if row, err = e.reader.Discussion(ctx, id); err != nil {
		return row, d, err
	}
	return row, d, json.Unmarshal(row.Body, &d)
}

func (e *Engine) view(row journal.Discussion, d document) View {
	d = d.copied()
	updated := time.UnixMilli(row.UpdatedAt)
	return View{
		ID: row.ID, About: d.About, Connection: row.Connection, ClientID: row.ClientID, State: d.state(),
		CreatedAt: stamp(time.UnixMilli(row.CreatedAt)), UpdatedAt: stamp(updated), ExpiresAt: stamp(updated.Add(e.station.Keep())),
		Turns: d.Turns, Sources: d.Sources,
	}
}

// Get returns a discussion of p.
func (e *Engine) Get(ctx context.Context, p authority.Principal, id string) (View, error) {
	row, d, err := e.find(ctx, p, id)
	if err != nil {
		return View{}, err
	}
	return e.view(row, d), nil
}

// List returns the discussions of p, or of everyone for an owner.
func (e *Engine) List(ctx context.Context, p authority.Principal, q journal.DiscussionQuery, page journal.Page) ([]journal.Discussion, bool, error) {
	if p.Kind != authority.Owner {
		q.ClientID = p.ClientID
	}
	return e.reader.Discussions(ctx, q, page)
}

// SourceText returns exactly what the model got.
func (e *Engine) SourceText(ctx context.Context, p authority.Principal, id string, number int) (title, text string, err error) {
	_, d, err := e.find(ctx, p, id)
	if err != nil {
		return "", "", err
	}
	if number < 1 || number > len(d.Sources) {
		return "", "", journal.ErrNotFound
	}
	return d.Sources[number-1].Title, d.Texts[number-1], nil
}

// Stop ends an answer and keeps what was written.
func (e *Engine) Stop(ctx context.Context, p authority.Principal, id string) (View, error) {
	if _, _, err := e.find(ctx, p, id); err != nil {
		return View{}, err
	}
	e.mu.Lock()
	if e.now != nil && e.now.row.ID == id {
		e.now.cancel(errStopped)
	}
	e.mu.Unlock()
	return e.Get(ctx, p, id)
}

// Remove deletes a discussion for good.
func (e *Engine) Remove(ctx context.Context, p authority.Principal, id string) error {
	_, d, err := e.find(ctx, p, id)
	if err != nil {
		return err
	}
	if d.state() == Answering {
		return wrongState(stillAnswering, "the model is still answering. Stop it first")
	}
	e.mu.Lock()
	busy := e.now != nil && e.now.row.ID == id
	e.mu.Unlock()
	if busy {
		return wrongState(stillAnswering, "a call is on its way. Try again when it has ended")
	}
	return e.station.RemoveDiscussion(ctx, id)
}

// Answer returns one answer of a discussion of p, counted from 1, with the sources that it names.
// It is for keeping it somewhere else, so it has to have ended.
func (e *Engine) Answer(ctx context.Context, p authority.Principal, id string, number int) (Turn, []Source, error) {
	_, d, err := e.find(ctx, p, id)
	if err != nil {
		return Turn{}, nil, err
	}
	if number < 1 || number > len(d.Turns) {
		return Turn{}, nil, journal.ErrNotFound
	}
	if d.placed(e.tools.GuidingTool().Name) {
		return Turn{}, nil, wrongState("", "this discussion knows where the station's people are, and everyone who may read the record would read it. Write down what matters in your own words")
	}
	t := d.Turns[number-1]
	switch t.State {
	case Answered:
	case Answering:
		return t, nil, wrongState(stillAnswering, "the model is still answering")
	default:
		return t, nil, wrongState("", "there is no answer to keep")
	}
	named := []Source{}
	for _, s := range d.Sources {
		if slices.ContainsFunc(t.Parts, func(p Part) bool { return p.Kind == "source" && p.Source == s.Number }) {
			named = append(named, s)
		}
	}
	return t, named, nil
}

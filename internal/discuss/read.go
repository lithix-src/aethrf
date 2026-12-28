package discuss

import (
	"context"
	"encoding/json"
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
		if row, err = e.reader.Discussion(ctx, id); err != nil {
			return row, d, err
		}
		if err := json.Unmarshal(row.Body, &d); err != nil {
			return row, d, err
		}
	}
	if p.Kind != authority.Owner && row.ClientID != p.ClientID {
		return row, d, journal.ErrNotFound
	}
	return row, d, nil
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
	return e.station.RemoveDiscussion(ctx, id)
}

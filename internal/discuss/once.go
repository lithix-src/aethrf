package discuss

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
)

// Reasons of a refusal, for programs that ask. They tell “later” from “never”.
const (
	modelBusy      = "model_busy"
	noModel        = "no_model"
	discussionFull = "discussion_full"
	stillAnswering = "still_answering"
)

func wrongState(reason, detail string) error {
	return &authority.Refusal{Code: "invalid_state", Reason: reason, Detail: detail}
}

// once runs begin, unless p sent the same request with the same key before. Then it returns
// the discussion of that one, as it is now. An empty id is a new discussion.
func (e *Engine) once(ctx context.Context, p authority.Principal, id string, a Ask, begin func(journal.Request) (View, error)) (v View, replayed bool, err error) {
	if a.Key == "" {
		v, err = begin(journal.Request{})
		return v, false, err
	}
	q := journal.Request{Principal: p.ID(), Key: a.Key}
	a.Key = ""
	raw, err := json.Marshal(a)
	if err != nil {
		return v, false, err
	}
	hash := sha256.Sum256(append([]byte("discussion\n"+id+"\n"), raw...))
	q.Hash = hash[:]
	// One at a time, so that two copies of a request cannot both find nothing.
	e.asking.Lock()
	defer e.asking.Unlock()
	earlier, err := e.reader.Replay(ctx, q)
	if err != nil {
		return v, false, err
	}
	if earlier != "" {
		v, err = e.Get(ctx, p, earlier)
		return v, true, err
	}
	v, err = begin(q)
	return v, false, err
}

// Wait returns a discussion of p when nothing is being answered in it any more, or after d.
func (e *Engine) Wait(ctx context.Context, p authority.Principal, id string, d time.Duration) (View, error) {
	v, err := e.Get(ctx, p, id)
	if err != nil || d <= 0 {
		return v, err
	}
	e.mu.Lock()
	var ended chan struct{}
	if e.now != nil && e.now.row.ID == id {
		ended = e.now.ended
	}
	e.mu.Unlock()
	if ended != nil {
		select {
		case <-ended:
		case <-time.After(d):
		case <-ctx.Done():
			return View{}, ctx.Err()
		}
		// Whoever lost their access in the meantime gets nothing.
		if err := e.station.StillValid(ctx, p); err != nil {
			return View{}, err
		}
	}
	return e.Get(ctx, p, id)
}

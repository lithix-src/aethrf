package discuss

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/live"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/mcp"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// Station is what a discussion needs.
type Station interface {
	Internet
	Workshop
	Connections() []models.State
	// AgentName is what the owner calls the one who answers.
	AgentName() string
	Now() time.Time
	// PlaceKnown is whether someone shared where we are.
	PlaceKnown() bool
	// Sharing are the names of those who share where they are.
	Sharing() []string
	// Keep is how long a discussion is kept after its last question.
	Keep() time.Duration
	// Limits are those in force. Each answer keeps the ones it began with.
	Limits() limits.Settings
	// PutDiscussion keeps a discussion, and with a key the request that it comes from.
	PutDiscussion(ctx context.Context, q journal.Request, d journal.Discussion) error
	RemoveDiscussion(ctx context.Context, id string) error
	// StillValid is an error once the login of p has ended.
	StillValid(ctx context.Context, p authority.Principal) error
	// Recipe is the title of a recipe that a job can use, or why it cannot. A nil range is none.
	Recipe(id string, at *profile.Range) (title string, err error)
	// KeepNote has the station remember a text for p, and ForgetNote deletes one of theirs.
	KeepNote(ctx context.Context, p authority.Principal, text string) (n journal.Note, added bool, err error)
	ForgetNote(ctx context.Context, p authority.Principal, id string) error
	// Permit lets the model start a few scans for p, and returns who it is while it does.
	Permit(ctx context.Context, p authority.Principal, discussionID string, question int, within limits.Settings) (authority.Principal, error)
	// Watched is the live session that runs now, or nil if there is none that p may see.
	Watched(ctx context.Context, p authority.Principal) (jobID string, s *live.Session, simulated bool)
	// Withdraw ends that, and scans that were not finished.
	Withdraw(ctx context.Context, agent authority.Principal) error
}

// Engine answers one question at a time, apart from the station's loop.
type Engine struct {
	station Station
	reader  *journal.Reader
	tools   *mcp.Toolbox
	client  func(models.State) *models.Client
	log     *logs.Log
	ctx     context.Context //nolint:containedctx // The life of the engine, which outlives every request.
	stop    context.CancelFunc
	running sync.WaitGroup

	asking sync.Mutex // Held while a request with a key is looked up and begun.

	mu  sync.Mutex
	now *answer // Nil if nobody waits for an answer.
}

// answer is the one that is being written. Its document is shared under the engine's lock.
type answer struct {
	row    journal.Discussion
	doc    document
	asker  authority.Principal
	model  models.State
	zone   *time.Location
	look   bool
	limits limits.Settings
	act    bool
	memory bool    // Whether it gets what is remembered for the asker.
	given  string  // What it got of that. It counts as known, and is not kept.
	page   *OnPage // What the person has in front of them. Used for this answer, and never kept.
	cancel context.CancelCauseFunc
	ended  chan struct{} // Closed once the answer is kept.
}

var (
	errStopped = errors.New("stop_requested")
	errClosing = errors.New("station_stopped")
	errAccess  = errors.New("access_ended")
)

// New answers nothing by itself.
func New(st Station, r *journal.Reader, tools *mcp.Toolbox, client func(models.State) *models.Client, log *logs.Log) *Engine {
	e := &Engine{station: st, reader: r, tools: tools, client: client, log: log}
	e.ctx, e.stop = context.WithCancel(context.Background())
	return e
}

// Recover ends answers that a station was writing when it stopped.
func Recover(ctx context.Context, r *journal.Reader, put func(journal.Discussion) error) error {
	left, _, err := r.Discussions(ctx, journal.DiscussionQuery{State: Answering}, journal.Page{Limit: 1000})
	if err != nil {
		return err
	}
	for _, one := range left {
		row, err := r.Discussion(ctx, one.ID)
		if err != nil {
			return err
		}
		var d document
		if err := json.Unmarshal(row.Body, &d); err != nil {
			return err
		}
		t := &d.Turns[len(d.Turns)-1]
		t.end(Stopped, errClosing.Error(), "", stamp(time.UnixMilli(row.UpdatedAt)))
		if row, err = d.row(row); err != nil {
			return err
		}
		if err := put(row); err != nil {
			return err
		}
	}
	return nil
}

func (t *Turn) end(state, reason, detail, at string) {
	t.State, t.Reason, t.Detail, t.Doing, t.EndedAt = state, reason, detail, "", at
	if t.Advice = advice[reason]; t.Advice == "" && reason != "" {
		t.Advice = (&models.Failure{Reason: reason}).Advice()
	}
}

func (d document) row(old journal.Discussion) (journal.Discussion, error) {
	body, err := json.Marshal(d)
	old.Body, old.State, old.Questions, old.First, old.ObservationID = body, d.state(), len(d.Turns), d.Turns[0].Question, d.About.ObservationID
	return old, err
}

// Close ends the answer that is being written, and waits for it.
func (e *Engine) Close() {
	e.mu.Lock()
	if e.now != nil {
		e.now.cancel(errClosing)
	}
	e.stop()
	e.mu.Unlock()
	e.running.Wait()
}

// Ready lists the connections that can be asked.
func (e *Engine) Ready() []models.State {
	var out []models.State
	for _, c := range e.station.Connections() {
		if c.Model != "" {
			out = append(out, c)
		}
	}
	return out
}

// Ask is a question.
type Ask struct {
	Question, Depth, Connection string
	About                       About
	// Operate lets the model start scans while it answers. The caller has checked that the asker may.
	Operate bool
	// Look makes the station look first, if the question is about now.
	Look bool
	// Act is whether the caller shows a page that carries out actions.
	Act bool
	// Spoken asks for an answer to listen to. Leaving it out of the hash of older requests keeps them known.
	Spoken bool `json:",omitempty"`
	// Memory gives the model what is remembered for the asker, and lets them add to it in their words.
	Memory bool `json:",omitempty"`
	// Page is what the page of the asker shows. Nil if it did not say.
	Page *OnPage `json:",omitempty"`
	// Key is empty, or makes sure that a request that is sent again asks only once.
	Key string
	// Zone is where the person is. Nil is UTC.
	Zone *time.Location
}

func (e *Engine) pick(name string) (models.State, error) {
	for _, c := range e.Ready() {
		if name == "" || c.Name == name {
			return c, nil
		}
	}
	if name != "" {
		return models.State{}, wrongState(noModel, "there is no connection "+name+" with a chosen model")
	}
	return models.State{}, wrongState(noModel, "no model is chosen. Settings, Models says how to connect one")
}

// Start begins a discussion, or returns the one that the same request began before. The caller
// has checked that what it is about exists.
func (e *Engine) Start(ctx context.Context, p authority.Principal, a Ask) (v View, replayed bool, err error) {
	return e.once(ctx, p, "", a, func(q journal.Request) (View, error) { return e.start(ctx, p, q, a) })
}

func (e *Engine) start(ctx context.Context, p authority.Principal, q journal.Request, a Ask) (View, error) {
	model, err := e.pick(a.Connection)
	if err != nil {
		return View{}, err
	}
	now := e.station.Now()
	row := journal.Discussion{ID: journal.NewDiscussionID(), ClientID: p.ClientID, Connection: model.Name, CreatedAt: now.UnixMilli()}
	return e.begin(ctx, p, q, row, document{About: a.About}, model, a)
}

// Again asks another question in a discussion of p, unless the same request did before.
func (e *Engine) Again(ctx context.Context, p authority.Principal, id string, a Ask) (v View, replayed bool, err error) {
	return e.once(ctx, p, id, a, func(q journal.Request) (View, error) { return e.again(ctx, p, q, id, a) })
}

func (e *Engine) again(ctx context.Context, p authority.Principal, q journal.Request, id string, a Ask) (View, error) {
	row, d, err := e.find(ctx, p, id)
	if err != nil {
		return View{}, err
	}
	if most := e.station.Limits().Count(limits.Questions); len(d.Turns) >= most {
		return View{}, wrongState(discussionFull, fmt.Sprintf("a discussion ends after %d questions. Start another one. %s", most, limits.Where))
	}
	model, err := e.pick(row.Connection)
	if err != nil {
		if model, err = e.pick(""); err != nil {
			return View{}, err
		}
		row.Connection = model.Name
	}
	return e.begin(ctx, p, q, row, d, model, a)
}

func (e *Engine) begin(ctx context.Context, p authority.Principal, q journal.Request, row journal.Discussion, d document, model models.State, a Ask) (View, error) {
	now := e.station.Now()
	d.Turns = append(d.Turns, Turn{
		Question: a.Question, Depth: a.Depth, State: Answering, Model: model.Model, AskedAt: stamp(now),
		Doing: "Collecting what the station knows", Parts: []Part{}, Proposals: []Proposal{}, Operate: a.Operate, Spoken: a.Spoken,
	})
	row.UpdatedAt = now.UnixMilli()
	row, err := d.row(row)
	if err != nil {
		return View{}, err
	}
	living, cancel := context.WithCancelCause(e.ctx)
	one := &answer{row: row, doc: d, asker: p, model: model, zone: cmp.Or(a.Zone, time.UTC), look: a.Look, act: a.Act, memory: a.Memory, page: a.Page, limits: e.station.Limits(), cancel: cancel, ended: make(chan struct{})}
	e.mu.Lock()
	if e.now != nil || e.ctx.Err() != nil {
		e.mu.Unlock()
		cancel(nil)
		return View{}, wrongState(modelBusy, "the model is answering another question. Try again when it is done")
	}
	e.now = one
	e.running.Add(1)
	e.mu.Unlock()
	if err := e.station.PutDiscussion(ctx, q, row); err != nil {
		e.mu.Lock()
		e.now = nil
		e.mu.Unlock()
		e.running.Done()
		cancel(nil)
		return View{}, err
	}
	view := e.view(row, d)
	go func() {
		defer e.running.Done()
		defer cancel(nil)
		e.run(living, one)
	}()
	return view, nil
}

// change edits the turn that is being answered.
func (e *Engine) change(one *answer, f func(d *document, t *Turn)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	f(&one.doc, &one.doc.Turns[len(one.doc.Turns)-1])
}

func (e *Engine) run(ctx context.Context, one *answer) {
	answerTime := one.limits.Time(limits.AnswerSeconds)
	limited, cancel := context.WithTimeout(ctx, answerTime)
	defer cancel()
	err := e.write(limited, one)
	if err == nil {
		err = e.allowed(limited, one)
	}
	at := e.station.Now()
	e.change(one, func(d *document, t *Turn) {
		var f *models.Failure
		cause := context.Cause(ctx)
		if err != nil && ctx.Err() == nil && limited.Err() != nil {
			t.reach(one.limits, limits.AnswerSeconds, "An answer may take %d seconds with all that it looks up, and this one was not finished.")
		}
		switch {
		case errors.Is(cause, errStopped), errors.Is(cause, errClosing), errors.Is(cause, context.Canceled):
			reason := errStopped.Error()
			if !errors.Is(cause, errStopped) {
				reason = errClosing.Error()
			}
			t.Parts = parts(tidy(t.text()), len(d.Sources), one.known())
			t.end(Stopped, reason, "", stamp(at))
		case errors.Is(err, errAccess):
			// What they may no longer read is not kept for them either.
			t.Parts, t.Proposals = []Part{}, []Proposal{}
			t.end(Stopped, errAccess.Error(), "", stamp(at))
		case errors.As(err, &f):
			e.log.Write(logs.AnswerFailed, logs.Fields{Connection: one.model.Name, Reason: f.Reason})
			t.end(Failed, f.Reason, f.Detail, stamp(at))
		case limited.Err() != nil:
			e.log.Write(logs.AnswerFailed, logs.Fields{Connection: one.model.Name, Reason: "no_answer"})
			t.end(Failed, "no_answer", "The answer took longer than "+answerTime.String()+".", stamp(at))
		case err != nil:
			e.log.Write(logs.AnswerFailed, logs.Fields{Connection: one.model.Name, Reason: "internal", Err: err})
			t.end(Failed, "internal", "The station could not go on.", stamp(at))
		default:
			d.Pressed = nil
			t.end(Answered, "", "", stamp(at))
		}
	})
	e.change(one, func(d *document, t *Turn) {
		if t.Spoken {
			t.Say = aloud(*t)
		}
		d.forget()
	})
	row, err := one.doc.row(one.row)
	row.UpdatedAt = at.UnixMilli()
	if err == nil {
		// When the station is stopping this fails, and the next start says what happened.
		err = e.station.PutDiscussion(context.WithoutCancel(ctx), journal.Request{}, row)
	}
	if err != nil && e.ctx.Err() == nil {
		e.log.Write(logs.AnswerLost, logs.Fields{Err: err})
	}
	e.mu.Lock()
	e.now = nil
	e.mu.Unlock()
	close(one.ended)
}

// allowed asks whether the one who asked still may.
func (e *Engine) allowed(ctx context.Context, one *answer) error {
	if err := e.station.StillValid(ctx, one.asker); errors.Is(err, journal.ErrUnauthenticated) {
		return errAccess
	} else if err != nil {
		return err
	}
	return nil
}

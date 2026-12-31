package api

import (
	"context"
	"net/http"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/phones"
	"github.com/lithix-src/aetherrf/internal/root"
)

// loginSource is the part of Source about the owner's logins.
type loginSource interface {
	// Root knows who has unlocked an owner's rights.
	Root() *root.Set
	// Phones has what the owner's phones are asked for.
	Phones() *phones.Store
}

// phoneControl is the part of Control about them. No method connects to a phone.
type phoneControl interface {
	TrustDevice(ctx context.Context, p authority.Principal, clientID string, trusted bool) error
	// AskPhone adds a request. fresh is false if a look that is there is the answer already.
	AskPhone(ctx context.Context, p authority.Principal, clientID string, w phones.Want) (r phones.Request, fresh bool, err error)
	AnswerRequest(ctx context.Context, p authority.Principal, requestID string, a phones.Reply) (phones.Request, error)
	KeepLastPlace(ctx context.Context, p authority.Principal, at phones.Fix) (phones.Kept, error)
	SearchPhone(ctx context.Context, p authority.Principal, clientID string, ring bool) error
	EndSearch(ctx context.Context, p authority.Principal, clientID string) error
}

const longestAsk = 300

func (s *Server) wallNow() time.Time { return time.UnixMilli(s.source.Live().NowMS) }

// wanted is a request as the phone gets it.
func wanted(r phones.Request) object {
	o := object{"request_id": r.ID, "kind": r.Kind, "tap": r.Tap, "for": r.For, "made_at": journal.Stamp(r.MadeAt.UnixMilli()), "until": journal.Stamp(r.Until.UnixMilli())}
	switch {
	case r.Look != nil:
		o["look"] = object{"senses": r.Look.Senses, "newer_than": journal.Stamp(r.Look.NewerThan.UnixMilli())}
	case r.Show != nil:
		o["show"] = r.Show
	case r.Ask != nil:
		o["ask"] = r.Ask
	case r.Find != nil:
		o["find"] = r.Find
	}
	return o
}

// askedFor is a request as an owner sees it.
func askedFor(r phones.Request) object {
	o := wanted(r)
	o["state"], o["open"] = r.State, r.Open
	if !r.StateAt.IsZero() {
		o["state_at"] = journal.Stamp(r.StateAt.UnixMilli())
	}
	if !r.LookedAt.IsZero() {
		o["looked_at"] = journal.Stamp(r.LookedAt.UnixMilli())
	}
	if r.Reason != "" {
		o["reason"] = r.Reason
	}
	if r.Answer != "" {
		o["answer"] = r.Answer
	}
	return o
}

func allOf(all []phones.Request, as func(phones.Request) object) object {
	out := []object{}
	for _, r := range all {
		out = append(out, as(r))
	}
	return object{"requests": out}
}

func (o operations) myRequests(r *http.Request, p authority.Principal) (any, error) {
	q := query(r, "wait_seconds")
	wait := q.integer("wait_seconds", 0, 0, longestAsk)
	if q.err != nil {
		return nil, q.err
	}
	return raw(func(w http.ResponseWriter, r *http.Request) {
		if long := time.Duration(wait) * time.Second; long > 0 && r.Method != http.MethodHead {
			// The server's own limits are for short answers. Not every writer has them, such as the one in tests.
			conn := http.NewResponseController(w)
			_ = conn.SetReadDeadline(time.Time{})
			_ = conn.SetWriteDeadline(time.Now().Add(long + watcherTimeout))
			o.source.Phones().Wait(r.Context(), o.wallNow(), p.ClientID, long)
			if err := o.journal.StillValid(r.Context(), p, o.source.Live().NowMS); err != nil {
				o.fail(w, r, err)
				return
			}
		}
		open, _ := o.source.Phones().Pending(o.wallNow(), p.ClientID)
		o.send(w, r, http.StatusOK, "application/json", allOf(open, wanted))
	}), nil
}

func (o operations) answerRequest(r *http.Request, p authority.Principal) (any, error) {
	var a phones.Reply
	if err := decode(r, &a); err != nil {
		return nil, err
	}
	got, err := o.control.AnswerRequest(r.Context(), p, r.PathValue("request_id"), a)
	if err != nil {
		return nil, err
	}
	out := object{"open": got.Open}
	if got.Open {
		out["request"] = wanted(got)
	}
	return out, nil
}

func (o operations) keepLastPlace(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Latitude  *float64   `json:"latitude"`
		Longitude *float64   `json:"longitude"`
		AccuracyM *float64   `json:"accuracy_m"`
		FoundAt   *time.Time `json:"found_at"`
		Battery   *int       `json:"battery_percent"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	battery := given(f, "battery_percent", b.Battery)
	at := phones.Fix{Latitude: given(f, "latitude", b.Latitude), Longitude: given(f, "longitude", b.Longitude),
		AccuracyM: given(f, "accuracy_m", b.AccuracyM), FoundAt: given(f, "found_at", b.FoundAt), Battery: &battery}
	if f.err != nil {
		return nil, f.err
	}
	kept, err := o.control.KeepLastPlace(r.Context(), p, at)
	return object{"kept_until": journal.Stamp(kept.Until().UnixMilli())}, err
}

func (o operations) phoneRequests(r *http.Request, _ authority.Principal) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	id := r.PathValue("client_id")
	if _, err := o.ownDevice(r, id); err != nil {
		return nil, err
	}
	return allOf(o.source.Phones().List(o.wallNow(), id), askedFor), nil
}

func (o operations) askPhone(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Kind string `json:"kind"`
		Look *struct {
			Senses []string `json:"senses"`
		} `json:"look"`
		Show *phones.Opens    `json:"show"`
		Ask  *phones.Question `json:"ask"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	w := phones.Want{Kind: b.Kind, Show: b.Show, Ask: b.Ask}
	if b.Look != nil {
		w.Look = &phones.LookFor{Senses: b.Look.Senses}
	}
	if err := w.Check(); err != nil {
		return nil, invalid("%v", err)
	}
	if w.Show != nil && w.Show.ObservationID != "" {
		if _, err := o.journal.Observation(r.Context(), w.Show.ObservationID); err != nil {
			return nil, err
		}
	}
	id := r.PathValue("client_id")
	if _, err := o.ownDevice(r, id); err != nil {
		return nil, err
	}
	got, fresh, err := o.control.AskPhone(r.Context(), p, id, w)
	if err != nil {
		return nil, err
	}
	status := http.StatusOK
	if fresh {
		status = http.StatusCreated
	}
	return &reply{status, askedFor(got)}, nil
}

func (o operations) trustDevice(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Trusted *bool `json:"trusted"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	trusted, id := given(f, "trusted", b.Trusted), r.PathValue("client_id")
	if f.err != nil {
		return nil, f.err
	}
	if _, err := o.ownDevice(r, id); err != nil {
		return nil, err
	}
	if err := o.control.TrustDevice(r.Context(), p, id, trusted); err != nil {
		return nil, err
	}
	return o.ownDevice(r, id)
}

func (o operations) phoneSearch(r *http.Request, _ authority.Principal) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	id := r.PathValue("client_id")
	if _, err := o.ownDevice(r, id); err != nil {
		return nil, err
	}
	last, place := o.source.Phones().Found(o.wallNow(), id)
	out := object{"searching": last != nil && last.Open}
	if last != nil {
		out["request"] = askedFor(*last)
	}
	if place != nil {
		found := object{"latitude": place.Latitude, "longitude": place.Longitude, "accuracy_m": place.AccuracyM, "found_at": journal.Stamp(place.FoundAt.UnixMilli())}
		if place.Battery != nil {
			found["battery_percent"] = *place.Battery
		}
		out["found"], out["kept_until"], out["from"] = found, journal.Stamp(place.Until().UnixMilli()), "search"
		if place.Low {
			out["from"] = "low_battery"
		}
	}
	return out, nil
}

func (o operations) searchPhone(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Ring *bool `json:"ring"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	ring, id := given(f, "ring", b.Ring), r.PathValue("client_id")
	if f.err != nil {
		return nil, f.err
	}
	if _, err := o.ownDevice(r, id); err != nil {
		return nil, err
	}
	if err := o.control.SearchPhone(r.Context(), p, id, ring); err != nil {
		return nil, err
	}
	return o.phoneSearch(r, p)
}

func (o operations) endPhoneSearch(r *http.Request, p authority.Principal) (any, error) {
	id := r.PathValue("client_id")
	if _, err := o.ownDevice(r, id); err != nil {
		return nil, err
	}
	return &reply{status: http.StatusNoContent}, o.control.EndSearch(r.Context(), p, id)
}

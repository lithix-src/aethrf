package api

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/changes"
	"github.com/lithix-src/aetherrf/internal/channels"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/refresh"
	"github.com/lithix-src/aetherrf/internal/signals"
)

const (
	mostNews    = 5
	mostChanged = 2             // Signals without an explanation among them.
	newsFor     = 2 * time.Hour // Later it is no news any more.
)

// kindFound is what the newest looks at a kind found.
type kindFound struct {
	refresh.About
	can      bool
	at       int64
	record   string
	now      int
	usual    float64
	compared bool // usual is known.
}

// item is one piece of news.
type item struct {
	kind         refresh.Kind
	state        string
	title, why   string
	now          int
	usual        float64
	signal       bands.Type
	hz, from, to int64
	at           int64
	record       string
	actions      []string
}

type everythingFound struct {
	kinds []kindFound
	items []item
	known bool // Whether any look can be compared with ones before.
}

// remembered is the last answer. Records never change, so it holds until there is a newer look.
type remembered struct {
	sync.Mutex
	key   string
	found everythingFound
}

func (s *Server) found(ctx context.Context, l Live, since []journal.Since) (everythingFound, error) {
	looks, err := s.journal.NewestBy(ctx, since, refresh.Recipes())
	if err != nil {
		return everythingFound{}, err
	}
	key := strconv.FormatInt(l.MovedMS, 10)
	for _, id := range refresh.Recipes() {
		key += " " + looks[id].ObservationID
	}
	can := func(recipe string) bool {
		p, ok := s.profile(recipe)
		return ok && slices.ContainsFunc(l.Radios, func(r Radio) bool { return r.can(p) })
	}
	s.fresh.Lock()
	defer s.fresh.Unlock()
	if s.fresh.key != key {
		found, err := s.look(ctx, looks, since)
		if err != nil {
			return everythingFound{}, err
		}
		s.fresh.key, s.fresh.found = key, found
	}
	out := s.fresh.found
	out.kinds = slices.Clone(out.kinds)
	at := refresh.Looks{}
	for id, look := range looks {
		at[id] = look.At
	}
	for i := range out.kinds {
		k := &out.kinds[i]
		k.can = k.Can(can)
		if k.can {
			k.at = k.At(at, can)
		} else {
			k.at = k.At(at, func(string) bool { return true })
		}
	}
	return out, nil
}

// look reads the newest looks and those before them.
func (s *Server) look(ctx context.Context, looks map[string]journal.Look, since []journal.Since) (out everythingFound, err error) {
	for _, a := range refresh.Kinds {
		k := kindFound{About: a}
		for _, id := range slices.Concat(a.Recipes, a.Longer) {
			if o := looks[id]; o.At > k.at {
				k.at, k.record = o.At, o.ObservationID
			}
		}
		if k.at == 0 {
			out.kinds = append(out.kinds, k)
			continue
		}
		var items []item
		if of, ok := kindOf(a.Kind); ok {
			items, err = s.newChannels(ctx, &k, of, since)
		} else {
			items, err = s.busier(ctx, &k, since)
		}
		if err != nil {
			return out, err
		}
		out.known = out.known || k.compared
		out.kinds, out.items = append(out.kinds, k), append(out.items, items...)
	}
	order := []string{"new", "busier", "changed"}
	slices.SortStableFunc(out.items, func(a, b item) int { return slices.Index(order, a.state) - slices.Index(order, b.state) })
	return out, nil
}

// newChannels finds the broadcasts that the newest look shows, and neither of the two before.
func (s *Server) newChannels(ctx context.Context, k *kindFound, of channels.Kind, since []journal.Since) ([]item, error) {
	looks, err := s.looksAt(ctx, of, since, true)
	if err != nil {
		return nil, err
	}
	tries, err := s.journal.Played(ctx, since)
	if err != nil {
		return nil, err
	}
	all, _ := of.List(looks, filter(tries, func(t channels.Try) bool { _, ok := of.At(t.Hz); return ok }), nil, k.at)
	for _, c := range all {
		if c.State == channels.Here {
			k.now++
		}
	}
	out := []item{}
	fresh, compared := of.Fresh(looks)
	k.compared = false
	if compared {
		k.compared = true
		k.usual = float64(k.now - len(fresh))
	}
	for _, c := range all {
		if c.State != channels.Here || c.Received || !slices.Contains(fresh, c.Hz) {
			continue
		}
		one := item{
			kind: k.Kind, state: "new", title: mhz(c.Hz) + " MHz", hz: c.Hz, at: c.SeenAt, record: c.ObservationID, actions: []string{"listen", "open_record"},
			why: fmt.Sprintf("It stands %.0f dB above the noise in the newest look, and was in neither of the two before.", c.AboveDB),
		}
		if of.Type == bands.TVBroadcast {
			tv, _ := bands.TelevisionAt(c.Hz)
			one.title, one.actions[0] = "Channel "+strconv.Itoa(tv.Number), "watch"
		}
		out = append(out, one)
	}
	return out, nil
}

// broadcasts have lists of their own, and what has no type is told as a change.
var notCounted = []bands.Type{bands.TVBroadcast, bands.FMBroadcast, bands.WeatherRadio, bands.Unknown}

// busier compares the number of senders, or of signals of each type, with the looks before.
func (s *Server) busier(ctx context.Context, k *kindFound, since []journal.Since) ([]item, error) {
	recipe, everything := k.Recipes[0], k.Kind == refresh.Everything
	looks, err := s.journal.Counts(ctx, since, recipe, refresh.Before+1, everything)
	if err != nil {
		return nil, err
	}
	if len(looks) == 0 || looks[0].ObservationID != k.record {
		// The newest one listened for longer, so its number cannot be compared.
		o, err := s.journal.Observation(ctx, k.record)
		if err == nil && o.Decoded != nil {
			k.now = o.Decoded.Count
		}
		return nil, err
	}
	newest := looks[0]
	before := func(count func(journal.Count) int) []int {
		out := []int{}
		for _, l := range looks[1:] {
			out = append(out, count(l))
		}
		return out
	}
	if !everything {
		k.now = newest.Senders
		all := before(func(c journal.Count) int { return c.Senders })
		k.usual, k.compared = refresh.UsualNumber(all)
		if !refresh.Busier(k.now, all) {
			return nil, nil
		}
		one := item{kind: k.Kind, state: "busier", title: k.Title, now: k.now, usual: k.usual, at: newest.At, record: newest.ObservationID, actions: []string{"open_record"}}
		one.why = fmt.Sprintf("%d were heard in the newest look, and usually it is %s in the same time.", k.now, plain(k.usual))
		if k.Kind != refresh.Sensors {
			one.actions = []string{"show_map", "open_record"}
		}
		return []item{one}, nil
	}
	total := func(c journal.Count) int {
		n := 0
		for _, more := range c.Signals {
			n += more
		}
		return n
	}
	k.now = total(newest)
	k.usual, k.compared = refresh.UsualNumber(before(total))
	out := []item{}
	for t, n := range newest.Signals {
		all := before(func(c journal.Count) int { return c.Signals[t] })
		if slices.Contains(notCounted, t) || !refresh.Busier(n, all) {
			continue
		}
		usual, _ := refresh.UsualNumber(all)
		many := count(n, "signal", "signals")
		if n >= signals.MostPerBand {
			many = fmt.Sprintf("%d signals or more", n)
		}
		out = append(out, item{
			kind: k.Kind, state: "busier", title: t.Title(), now: n, usual: usual, signal: t, from: newest.LowHz[t], to: newest.HighHz[t], at: newest.At, record: newest.ObservationID,
			why:     fmt.Sprintf("%s in the newest look, and usually it is %s. This is only how much is on the air, not what it is about.", many, plain(usual)),
			actions: []string{"look_closer", "open_record"},
		})
	}
	slices.SortFunc(out, func(a, b item) int {
		if d := b.now - a.now; d != 0 {
			return d
		}
		return strings.Compare(a.title, b.title)
	})
	changed, err := s.unexplained(ctx, newest, out)
	return append(out, changed...), err
}

// unexplained takes the signals of the look at everything that the records do not explain.
func (s *Server) unexplained(ctx context.Context, newest journal.Count, already []item) ([]item, error) {
	c, err := s.compare(ctx, newest.ObservationID, "")
	if errors.Is(err, journal.ErrSpectrumExpired) {
		return nil, nil // Retention was faster.
	}
	if err != nil || c.state != "compared" {
		return nil, err
	}
	out := []item{}
	for _, one := range c.report.Changes {
		if one.Subject != changes.Signal || one.Explained || one.Kind == changes.Disappeared || len(out) == mostChanged {
			continue
		}
		t := bands.At(one.Hz).Type
		if slices.ContainsFunc(already, func(i item) bool { return i.signal == t }) || slices.Contains(notCounted[:3], t) {
			continue
		}
		out = append(out, item{
			kind: refresh.Everything, state: "changed", title: t.Title() + " at " + mhz(one.Hz) + " MHz", why: inWords(one, len(c.scans)), signal: t, hz: one.Hz,
			at: newest.At, record: newest.ObservationID, actions: []string{"look_closer", "open_record"},
		})
	}
	return out, nil
}

func plain(n float64) string { return strconv.FormatFloat(n, 'f', -1, 64) }

// news is what is recent enough to be some, and in words what there is.
func (s *Server) news(f everythingFound, now int64) ([]object, string) {
	out, old := []object{}, 0
	for _, i := range f.items {
		if now-i.at > newsFor.Milliseconds() {
			old++
			continue
		}
		if len(out) == mostNews {
			continue
		}
		o := object{"kind": i.kind, "state": i.state, "title": i.title, "why": i.why, "seen_at": journal.Stamp(i.at), "observation_id": i.record, "actions": i.actions}
		set(o, "signal_type", i.signal)
		set(o, "frequency_hz", i.hz)
		set(o, "from_hz", i.from)
		set(o, "to_hz", i.to)
		if i.state == "busier" {
			o["now"], o["usual"] = i.now, i.usual
		}
		out = append(out, o)
	}
	newest := int64(0)
	for _, k := range f.kinds {
		newest = max(newest, k.at)
	}
	switch {
	case newest == 0:
		return out, "Nobody has looked yet at this place, so nothing can be new."
	case now-newest > newsFor.Milliseconds():
		return out, "The newest look is too old for news. A refresh takes about 3 minutes."
	case len(out) > 0:
		return out, count(len(out), "thing is", "things are") + " new or busier than usual."
	case !f.known:
		return out, "After the first looks at a place nothing is news, because there is nothing to compare with yet."
	}
	return out, "Everything is as usual in the newest looks."
}

func (k kindFound) json() object {
	out := object{"kind": k.Kind, "title": k.Title, "can": k.can}
	switch {
	case k.at == 0 && !k.can:
		out["summary"] = "No radio of this station can look for it now."
	case k.at == 0:
		out["summary"] = "Nobody has looked at all of it yet here."
	default:
		out["now"], out["observation_id"] = k.now, k.record
		out["summary"] = k.words()
		if k.compared {
			out["usual"] = k.usual
			if _, broadcast := kindOf(k.Kind); !broadcast {
				out["summary"] = k.words() + ", usually " + plain(k.usual)
			}
		}
	}
	if k.at != 0 {
		out["looked_at"] = journal.Stamp(k.at)
	}
	return out
}

func (k kindFound) words() string {
	switch k.Kind {
	case refresh.Television:
		return count(k.now, "channel", "channels")
	case refresh.FMRadio, refresh.WeatherRadio:
		return count(k.now, "station", "stations")
	case refresh.Aircraft:
		return count(k.now, "aircraft", "aircraft")
	case refresh.Ships:
		return count(k.now, "ship", "ships")
	case refresh.Sensors:
		return count(k.now, "sender", "senders")
	case refresh.Everything:
	}
	return count(k.now, "signal", "signals")
}

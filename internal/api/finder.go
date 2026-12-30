package api

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/signals"
)

const (
	// activeFor is how long a look says something about now.
	activeFor = time.Hour
	// receptionDays is how far back reception is judged.
	receptionDays = 7
)

type entry struct {
	finder.Entry
	source  string
	recipe  listedProfile
	decoder *listedProfile // Nil if this station cannot read its messages.
}

func (s *Server) entries() []entry {
	out, can := []entry{}, s.source.Live().Classes()
	for _, e := range finder.Entries {
		one := entry{e, "built_in", listed(e.Recipe(), "built_in"), nil}
		if p, ok := e.Decoder(); ok && slices.Contains(can, p.Class) {
			d := listed(p, "built_in")
			one.decoder = &d
		}
		out = append(out, one)
	}
	for _, p := range s.allProfiles() {
		recipe, _ := s.profile(p.ID)
		if e, ok := finder.Mine(recipe); ok {
			out = append(out, entry{e, "own", p, nil})
		}
	}
	return out
}

func (s *Server) finder(r *http.Request) (any, error) {
	p, live := query(r, "q", "receiver_id"), s.source.Live()
	only := p.radio(live)
	q := strings.TrimSpace(p.values.Get("q"))
	if p.values.Has("q") && (q == "" || len(q) > 100) {
		p.fail("q must have 1 to 100 characters")
	}
	if p.err != nil {
		return nil, p.err
	}
	antennas, err := s.antennas(r.Context())
	if err != nil {
		return nil, err
	}
	antenna, now := antennas[cmp.Or(only, radios.Main)], live.NowMS
	since := []journal.Since{}
	for _, one := range live.Radios {
		if only == "" || one.ID == only {
			since = append(since, journal.Since{ReceiverID: one.ID, MS: max(antennas[one.ID].SinceMS, now-receptionDays*24*time.Hour.Milliseconds())})
		}
	}
	looks, err := s.journal.Looks(r.Context(), since)
	if err != nil {
		return nil, err
	}
	type found struct {
		rank int
		out  object
	}
	items, entries, ranges := []found{}, []entry{}, [][2]int64{}
	for _, e := range s.entries() {
		if q == "" || e.Matches(q) {
			entries, ranges = append(entries, e), append(ranges, [2]int64{e.FromHz, e.ToHz})
		}
	}
	heard, err := s.journal.Heard(r.Context(), since, ranges)
	if err != nil {
		return nil, err
	}
	for i, e := range entries {
		reception, active, err := s.reception(r.Context(), e.Entry, antenna, looks, heard[i], since, now)
		if err != nil {
			return nil, err
		}
		rank := finder.Rank(e.Entry, antenna.Antenna, active)
		out := object{
			"id": e.ID, "source": e.source, "title": e.Title, "group": e.Group, "from_hz": e.FromHz, "to_hz": e.ToHz,
			"about": e.About, "look": e.Look, "when": e.When, "needs": e.Needs, "ease": e.Ease, "rank": rank,
			"antenna": antenna.Fit(e.Entry), "antenna_advice": antenna.Advice(e.Entry), "view": e.View(), "output": e.Output(e.decoder != nil), "reception": reception, "recipe": e.recipe,
		}
		set(out, "signal_type", e.Type)
		set(out, "decoder", e.decoder)
		items = append(items, found{slices.Index(finder.Ranks, rank), out})
	}
	slices.SortStableFunc(items, func(a, b found) int { return a.rank - b.rank })
	sorted := []object{}
	for _, i := range items {
		sorted = append(sorted, i.out)
	}
	check, err := s.receptionCheck(r.Context(), looks)
	if err != nil {
		return nil, err
	}
	return object{"region": bands.Region, "antenna": antennaJSON(antenna), "check": check, "groups": finder.Groups, "entries": sorted}, nil
}

// reception says what was received of an entry, from records alone.
func (s *Server) reception(ctx context.Context, e finder.Entry, a journal.Antenna, looks []journal.Look, heard journal.Heard, since []journal.Since, now int64) (out object, active bool, err error) {
	var looked int64
	for _, l := range looks {
		if l.FromHz <= e.FromHz && l.ToHz >= e.ToHz {
			looked = max(looked, l.At)
		}
	}
	// Reading its messages is a look too, and the surest one.
	var newest, read journal.Reading
	decoder, _ := e.Decoder()
	about, readable := bands.ReadingOf(decoder.Reads())
	if readable {
		if newest, read, err = s.journal.Readings(ctx, about.Kind, decoder.Reading().FrequencyHz, since); err != nil {
			return nil, false, err
		}
	}
	came := fmt.Sprintf("Messages of %d %s were read", read.Count, about.Many)
	if decoder.SSTV != nil {
		if newest, read, err = s.journal.PictureLooks(ctx, decoder.SSTV.FrequencyHz, since); err != nil {
			return nil, false, err
		}
		came = "Pictures were received"
	}
	out = object{}
	if looked = max(looked, heard.At, newest.At); looked != 0 {
		out["looked_at"] = journal.Stamp(looked)
	}
	switch {
	case looked == 0:
		out["state"], out["detail"] = "not_checked", "Nobody has looked at this range with this antenna in the last 7 days."
		return out, false, nil
	case heard.N == 0 && read.Count == 0:
		out["state"], out["detail"] = "nothing", e.Silence(a.Antenna)
		return out, false, nil
	}
	at, id, what := heard.At, heard.ObservationID, "Signals stood out in this range"
	if read.Count > 0 && read.At >= heard.At {
		at, id, what = read.At, read.ObservationID, came
	}
	out["heard_at"], out["observation_id"] = journal.Stamp(at), id
	if id == heard.ObservationID {
		out["signals"], out["strongest_hz"], out["above_db"] = heard.N, heard.StrongestHz, heard.AboveDB
	}
	if at >= looked && now-at <= activeFor.Milliseconds() {
		out["state"], out["detail"] = "active", what+" in the newest look at it."
		return out, true, nil
	}
	out["state"], out["detail"] = "earlier", what+" in an earlier look. Look again to see whether they are there now."
	return out, false, nil
}

// receptionCheck sums up the last look at everything.
func (s *Server) receptionCheck(ctx context.Context, looks []journal.Look) (object, error) {
	out := object{"profile_id": finder.Check, "detail": "No reception check was made with this antenna in the last 7 days."}
	i := slices.IndexFunc(looks, func(l journal.Look) bool { return l.ProfileID == finder.Check })
	if i < 0 {
		return out, nil
	}
	o, err := s.journal.Observation(ctx, looks[i].ObservationID)
	if err != nil {
		return nil, err
	}
	with := 0
	for _, e := range finder.Entries {
		if slices.ContainsFunc(o.Signals, func(f signals.Signal) bool { return f.Hz >= e.FromHz && f.Hz < e.ToHz }) {
			with++
		}
	}
	out["observation_id"], out["looked_at"] = o.ID, journal.Stamp(o.EndedAt)
	out["ranges_with_signals"], out["ranges"] = with, len(finder.Entries)
	out["detail"] = fmt.Sprintf("Something stood out in %d of %d ranges. The others may still be in use: short bursts and weak signals are often missed.", with, len(finder.Entries))
	if with == 0 {
		out["detail"] = "Nothing stood out anywhere, not even strong broadcasts. Check that the antenna is connected, and try it at a window or outside."
	}
	return out, nil
}

func antennaJSON(a journal.Antenna) object {
	out := object{"name": a.Name, "assumed": !a.Named}
	set(out, "kind", a.Kind)
	if a.ToHz != 0 {
		out["from_hz"], out["to_hz"] = a.FromHz, a.ToHz
	}
	if a.SinceMS != 0 {
		out["since"] = journal.Stamp(a.SinceMS)
	}
	return out
}

func (o operations) putAntenna(r *http.Request, p authority.Principal) (any, error) {
	var b antennaBody
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	a := f.antenna(&b)
	if f.err != nil {
		return nil, f.err
	}
	if err := o.control.SetAntenna(r.Context(), p, *a); err != nil {
		return nil, err
	}
	now, err := o.journal.Antenna(r.Context())
	if err != nil {
		return nil, err
	}
	return antennaJSON(now), nil
}

type antennaBody struct {
	Name *string             `json:"name"`
	Kind *finder.AntennaKind `json:"kind"`
	From *int64              `json:"from_hz"`
	To   *int64              `json:"to_hz"`
}

func (f *fields) antenna(b *antennaBody) *finder.Antenna {
	if b == nil {
		return nil
	}
	const low, high = 100_000, 10_000_000_000
	a := finder.Antenna{Name: f.label("name", b.Name)}
	if b.Kind != nil {
		a.Kind = *b.Kind
		f.check(slices.Contains(finder.AntennaKinds, a.Kind), "kind must be one of %v", finder.AntennaKinds)
	}
	if b.From != nil || b.To != nil {
		a.FromHz, a.ToHz = f.integer("from_hz", b.From, low, high), f.integer("to_hz", b.To, low, high)
		f.check(a.FromHz < a.ToHz, "from_hz must be below to_hz")
	}
	return &a
}

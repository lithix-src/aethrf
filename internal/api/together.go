package api

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/reception"
)

// Receiving is a piece of the spectrum in which a radio receives broadcasts, and others can join.
type Receiving struct {
	ID      string // Empty until there were two.
	Piece   reception.Piece
	Gains   profile.Gains
	UntilMS int64
	Jobs    []ReceivingJob
}

// ReceivingJob is one of the broadcasts.
type ReceivingJob struct {
	ID          string
	FrequencyHz int64
	Program     int
	Who         authority.Attribution
}

var receptionID = regexp.MustCompile(`^rcp_[A-Za-z0-9]+$`)

// receivingJSON names only the jobs that the caller may see, and counts all.
func (s *Server) receivingJSON(ctx context.Context, caller authority.Principal, now Receiving) (object, error) {
	jobs := []object{}
	for _, one := range now.Jobs {
		j, err := s.journal.Job(ctx, one.ID)
		if err != nil && !errors.Is(err, journal.ErrNotFound) {
			return nil, err
		}
		if err == nil && caller.Sees(j.Who) {
			o := object{"job_id": one.ID, "frequency_hz": one.FrequencyHz}
			set(o, "program", one.Program)
			jobs = append(jobs, o)
		}
	}
	o := object{
		"class": now.Piece.Class, "from_hz": now.Piece.FromHz, "to_hz": now.Piece.ToHz, "lna_gain_db": now.Gains.LNAGainDB, "vga_gain_db": now.Gains.VGAGainDB,
		"ends_by": journal.Stamp(now.UntilMS), "broadcasts": len(now.Jobs), "jobs": jobs,
	}
	set(o, "reception_id", now.ID)
	return o, nil
}

// maxTogether is how many broadcasts one question can be about.
const maxTogether = 16

// frequencies reads a list with commas.
func (p *params) frequencies(name string) []int64 {
	var out []int64
	for _, part := range strings.Split(p.values.Get(name), ",") {
		hz, err := strconv.ParseInt(part, 10, 64)
		if err != nil || hz < 0 || hz > 1e12 {
			p.fail("%s must be one to %d frequencies in Hz with a comma between them", name, maxTogether)
		}
		out = append(out, hz)
	}
	if len(out) > maxTogether {
		p.fail("%s can have at most %d frequencies", name, maxTogether)
	}
	return out
}

// whyNot says each reason in words.
var whyNot = map[reception.Reason]string{
	reception.NotABroadcast: "This is no public broadcast that the station may play.",
	reception.TooFarApart:   "The radio takes in only what lies close to its first broadcast, and this is further away. It fits when that has ended, or on another radio.",
	reception.ReceiverLine:  "The radio is tuned so close to this frequency that its own false signal covers it. It fits if this one is started first.",
	reception.OtherGain:     "The radio receives with other gains than this recipe has. Use the same ones, or wait until it has ended.",
	reception.EndsSoon:      "The radio that receives here stops in less than a minute. Ask again then.",
	reception.NoDecoder:     "As many broadcasts and readings run as the owner allows. See the limit decoders_at_once.",
	reception.Busy:          "The radio does something else now. A request waits for it.",
	reception.Unable:        "No radio of this station can receive this, or a program for it is missing.",
	reception.Held:          "The owner has stopped the receiver. Only the owner can release it.",
}

func (s *Server) together(r *http.Request, caller authority.Principal) (any, error) {
	p := query(r, "frequency_hz", "profile_id", "make_room")
	wanted, id, room := p.frequencies("frequency_hz"), p.slug("profile_id"), p.yes("make_room")
	live := s.source.Live()
	var gains *profile.Gains
	if id != "" {
		recipes := s.recipes()
		if i := slices.IndexFunc(recipes, func(q profile.Profile) bool { return q.ID == id }); i < 0 {
			p.fail("there is no profile %s", id)
		} else {
			own := recipes[i].Gains()
			gains = &own
		}
	}
	if p.err != nil {
		return nil, p.err
	}
	var all []reception.Radio
	for _, one := range live.Radios {
		now := reception.Radio{ID: one.ID, Kind: one.Kind, Classes: one.Classes, Busy: one.busy(), Moves: one.movesFor(caller)}
		if on := one.Receiving; on != nil && !one.StopRequested {
			now.On, now.Gains, now.Left = &on.Piece, on.Gains, time.Duration(on.UntilMS-live.NowMS)*time.Millisecond
			now.Receives = on.broadcasts()
		}
		all = append(all, now)
	}
	limit := live.Limits.Count(limits.Decoders)
	places := withRoom(all, wanted, gains, limit-live.Decoding, room)
	items, fits := []object{}, true
	for i, at := range places {
		if live.HeldSinceMS != 0 && at.Reason != reception.NotABroadcast && at.Reason != reception.Unable {
			at = place{Place: reception.Place{Reason: reception.Held}}
		}
		fits = fits && at.Reason == ""
		items = append(items, placeJSON(wanted[i], at))
	}
	return object{"all": fits, "broadcasts": items, "decoders": object{"limit": limit, "in_use": live.Decoding}}, nil
}

// broadcasts are the ones that a radio receives.
func (r *Receiving) broadcasts() (out []reception.Broadcast) {
	for _, j := range r.Jobs {
		out = append(out, reception.Broadcast{Class: r.Piece.Class, Hz: j.FrequencyHz})
	}
	return out
}

// movesFor says whether a radio may be tuned anew for a caller: nothing of anyone else is on it.
func (r Receiver) movesFor(p authority.Principal) bool {
	return r.Receiving == nil || !slices.ContainsFunc(r.Receiving.Jobs, func(j ReceivingJob) bool { return !j.Who.Caller(p.Attribution) })
}

// place is where a broadcast would play. helps means that it does not, but would with make_room.
type place struct {
	reception.Place
	helps bool
}

// withRoom plans, and without room it also finds out what that would have changed.
func withRoom(all []reception.Radio, wanted []int64, gains *profile.Gains, decoders int, room bool) (out []place) {
	best := reception.Plan(all, wanted, gains, decoders)
	if room {
		for _, at := range best {
			out = append(out, place{Place: at})
		}
		return out
	}
	still := slices.Clone(all)
	for i := range still {
		still[i].Moves = false
	}
	for i, at := range reception.Plan(still, wanted, gains, decoders) {
		out = append(out, place{at, at.Reason == reception.TooFarApart && best[i].Reason == ""})
	}
	return out
}

func placeJSON(hz int64, at place) object {
	o := object{"frequency_hz": hz, "title": bands.At(hz).Type.Title(), "fits": at.Reason == ""}
	if b, ok := reception.At(hz); ok {
		o["frequency_hz"], o["kind"] = b.Hz, "sound"
		if b.Class == profile.BroadcastTV {
			c, _ := bands.TelevisionAt(b.Hz)
			o["kind"], o["channel"], o["title"] = "video", c.Number, "Television, channel "+strconv.Itoa(c.Number)
		}
	}
	if at.Reason != "" {
		o["reason"], o["detail"] = at.Reason, whyNot[at.Reason]
		if at.helps {
			o["make_room"], o["detail"] = true, "It lies right beside your other channel. With make_room the radio is tuned between the two, which interrupts yours for about a second."
		}
		return o
	}
	o["order"], o["receiver_id"], o["joins"], o["detail"] = at.Order, at.RadioID, at.Joins, "It can start now on a radio that is free."
	if at.Joins {
		o["detail"] = "It can play together with what the same radio receives."
	}
	if at.MakeRoom {
		o["make_room"], o["detail"] = true, "It can play together with the channel beside it. Send make_room with the job. The radio is tuned anew, which interrupts your other broadcasts on it for about a second."
	}
	return o
}

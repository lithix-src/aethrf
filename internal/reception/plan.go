package reception

import (
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
)

// Shortest is how much time must be left for one more live session to begin.
const Shortest = time.Minute

// Radio is one that may take broadcasts.
type Radio struct {
	ID      string
	Kind    radios.Kind
	Classes []profile.Class
	Busy    bool // It does something.
	// On is what it receives now, if others can join that.
	On    *Piece
	Gains profile.Gains
	Left  time.Duration // Until that ends at the latest.
	// Receives is what is in that piece. Moves means that whoever asks may have the radio tuned anew
	// for one more television channel, and wants that.
	Receives []Broadcast
	Moves    bool
}

// Can says whether a radio is made for a broadcast.
func (r Radio) Can(b Broadcast) bool {
	return slices.Contains(r.Classes, b.Class) && r.Kind.Receives(b.span())
}

// Place says where a broadcast would be received.
type Place struct {
	RadioID string
	Order   int // From 1. The first on a free radio decides what else fits there.
	Joins   bool
	// MakeRoom means that the radio is tuned anew for it, which interrupts what it receives.
	MakeRoom bool
	Reason   Reason // Why there is no place for it.
}

// Plan finds places for as many of the wanted frequencies as it can. gains, if not nil, are those
// that will be asked for, and decoders is how many more may run.
func Plan(all []Radio, wanted []int64, gains *profile.Gains, decoders int) []Place {
	out := make([]Place, len(wanted))
	left := map[int]Broadcast{}
	order := 0
	take := func(i int, id string, joins bool) {
		order++
		out[i] = Place{RadioID: id, Order: order, Joins: joins}
		delete(left, i)
	}
	for i, hz := range wanted {
		b, ok := At(hz)
		switch {
		case !ok:
			out[i].Reason = NotABroadcast
			continue
		case !slices.ContainsFunc(all, func(r Radio) bool { return r.Can(b) }):
			out[i].Reason = Unable
			continue
		}
		out[i].Reason = Busy
		for _, r := range all {
			if !r.Can(b) || r.On == nil {
				continue
			}
			why := r.On.Fits(b)
			switch {
			case why != "":
			case gains != nil && *gains != r.Gains:
				why = OtherGain
			case r.Left < Shortest:
				why = EndsSoon
			case order >= decoders:
				why = NoDecoder
			}
			if why == "" {
				take(i, r.ID, true)
				break
			}
			if out[i].Reason == Busy || out[i].Reason == TooFarApart { // The others say more.
				out[i].Reason = why
			}
		}
		if out[i].Reason != "" {
			left[i] = b
		}
	}
	var free []Radio
	for _, r := range all {
		if !r.Busy {
			free = append(free, r)
		}
	}
	groups := best(free, left)
	for _, g := range groups {
		for n, i := range g.of {
			if order >= decoders {
				break
			}
			take(i, g.radio.ID, n > 0)
		}
	}
	for _, m := range movable(all, groups, wanted, gains) {
		for i := range wanted {
			b, waits := left[i]
			if !waits || order >= decoders || !m.radio.Can(b) {
				continue
			}
			if moves, ok := m.add(b); ok {
				take(i, m.radio.ID, true)
				out[i].MakeRoom = moves
			}
		}
	}
	for i, b := range left {
		switch taken := slices.ContainsFunc(free, func(r Radio) bool { return r.Can(b) }); {
		case order >= decoders:
			out[i].Reason = NoDecoder
		case taken && out[i].Reason == Busy:
			out[i].Reason = TooFarApart // Others of the wanted ones have the radio.
		}
	}
	return out
}

// group is what one free radio would receive, the first one first.
type group struct {
	radio Radio
	of    []int
}

// best shares what is left among the free radios. It tries them in both orders, because what only one
// of them can do should not lose its radio to something that another one could do.
func best(free []Radio, left map[int]Broadcast) []group {
	forward, count := share(free, left)
	free = slices.Clone(free)
	slices.Reverse(free)
	if backward, more := share(free, left); more > count {
		return backward
	}
	return forward
}

func share(free []Radio, left map[int]Broadcast) (out []group, count int) {
	var open []int
	for i := range left {
		open = append(open, i)
	}
	slices.Sort(open)
	for _, r := range free {
		var most []int
		for _, first := range open {
			if !r.Can(left[first]) {
				continue
			}
			piece, of := Around(r.Kind, left[first]), []int{first}
			for _, i := range open {
				if i != first && r.Can(left[i]) && piece.Fits(left[i]) == "" {
					of = append(of, i)
				}
			}
			if len(of) > len(most) {
				most = of
			}
		}
		if len(most) > 0 {
			out, count = append(out, group{r, most}), count+len(most)
			open = slices.DeleteFunc(open, func(i int) bool { return slices.Contains(most, i) })
		}
	}
	return out, count
}

// moving is a radio that can be tuned anew, with what it receives by then.
type moving struct {
	radio Radio
	piece Piece
	have  []Broadcast
}

// movable are the radios that receive, or will with what they got from best.
func movable(all []Radio, groups []group, wanted []int64, gains *profile.Gains) (out []*moving) {
	for _, r := range all {
		if r.Moves && r.On != nil && r.Left >= Shortest && (gains == nil || *gains == r.Gains) {
			out = append(out, &moving{r, *r.On, slices.Clone(r.Receives)})
		}
	}
	for _, g := range groups {
		if !g.radio.Moves {
			continue
		}
		m := &moving{radio: g.radio}
		for n, i := range g.of {
			b, _ := At(wanted[i])
			if m.have = append(m.have, b); n == 0 {
				m.piece = Around(g.radio.Kind, b)
			}
		}
		out = append(out, m)
	}
	return out
}

// add takes b too, if it can. moves means that the radio has to be tuned anew for it.
func (m *moving) add(b Broadcast) (moves, ok bool) {
	if m.piece.Fits(b) != "" {
		if m.piece, moves = m.beside(b); !moves {
			return false, false
		}
	}
	m.have = append(m.have, b)
	return moves, true
}

// beside is Beside, and leaves the piece as it is if that fails.
func (m *moving) beside(b Broadcast) (Piece, bool) {
	if p, ok := Beside(m.radio.Kind, m.have, b); ok {
		return p, true
	}
	return m.piece, false
}

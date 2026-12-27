package adsb

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// PairTime is how far apart the two halves of a position may be. An aircraft moves on.
const PairTime = 10 * time.Second

// mostAddresses bounds the memory of a long session. No receiver has this many aircraft in
// range, so more than that is something else.
const mostAddresses = 10_000

type key struct {
	address  uint32
	assigned bool
}

type aircraft struct {
	evidence.Aircraft
	even, odd half
}

// tracker puts together what each aircraft said. The zero value is ready.
type tracker struct {
	messages int
	seen     map[key]*aircraft
}

// hear takes a valid message.
func (t *tracker) hear(m []byte, at time.Time, levelDB float64) {
	t.messages++
	k, ms := key{address(m), assigned(m)}, at.UnixMilli()
	a := t.seen[k]
	if a == nil {
		if len(t.seen) >= mostAddresses {
			return
		}
		if t.seen == nil {
			t.seen = map[key]*aircraft{}
		}
		a = &aircraft{Aircraft: evidence.Aircraft{
			Address: fmt.Sprintf("%06x", k.address), AddressKind: evidence.AddressOther, FirstHeard: evidence.Moment(ms), LevelDB: levelDB,
		}}
		if k.assigned {
			a.AddressKind = evidence.AddressICAO
		}
		t.seen[k] = a
	}
	a.Messages++
	a.LastHeard, a.LevelDB = evidence.Moment(ms), max(a.LevelDB, levelDB)
	if p, ok := payload(m); ok {
		a.learn(p, ms)
	}
}

// learn takes over what one message says. The first five bits say what it is about.
func (a *aircraft) learn(p uint64, ms int64) {
	switch about := bits(p, 0, 5); {
	case about >= 1 && about <= 4:
		if s := callsign(p); s != "" {
			a.Callsign = s
		}
		if c := categories[[2]int{about, bits(p, 5, 3)}]; c != "" {
			a.Category = c
		}
	case about >= 5 && about <= 8:
		// Its place on the ground needs to be known roughly before it can be read.
		a.OnGround = ptr(true)
	case about >= 9 && about <= 18 || about >= 20 && about <= 22:
		a.OnGround = ptr(false)
		if ft, ok := altitude(p); ok && about <= 18 { // The others give a height above the ellipsoid.
			a.AltitudeFt = &ft
		}
		a.locate(p, ms)
	case about == 19:
		if kt, track, ok := ground(p); ok {
			a.SpeedKt, a.TrackDeg = ptr(round(kt, 10)), ptr(mod(round(track, 10), 360))
		}
		if fpm, ok := climb(p); ok {
			a.ClimbFpm = &fpm
		}
	}
}

func (a *aircraft) locate(p uint64, ms int64) {
	isOdd, h := halfOf(p, ms)
	mine, match := &a.even, a.odd
	if isOdd {
		mine, match = &a.odd, a.even
	}
	*mine = h
	if match.at == 0 || ms-match.at > PairTime.Milliseconds() || ms < match.at {
		return
	}
	if lat, lon, ok := place(a.even, a.odd); ok {
		a.Latitude, a.Longitude, a.PositionAt = ptr(round(lat, 1e5)), ptr(round(lon, 1e5)), ptr(evidence.Moment(ms))
	}
}

// decoded returns what was read, with the aircraft that were heard since then.
func (t *tracker) decoded(since time.Time) evidence.Decoded {
	out := evidence.Decoded{Messages: t.messages}
	for _, a := range t.seen {
		switch {
		case a.Messages < evidence.EnoughMessages:
			out.HeardOnce++
		case since.IsZero() || a.LastHeard >= evidence.At(since):
			// Pointers in it are replaced and never written through, so a copy stays as it is.
			one := a.Aircraft
			one.LevelDB = round(one.LevelDB, 10)
			out.Aircraft = append(out.Aircraft, one)
		}
	}
	slices.SortFunc(out.Aircraft, func(a, b evidence.Aircraft) int {
		return cmp.Or(cmp.Compare(b.LastHeard, a.LastHeard), cmp.Compare(a.Address, b.Address), cmp.Compare(a.AddressKind, b.AddressKind))
	})
	return out
}

func ptr[T any](v T) *T { return &v }

func round(v, steps float64) float64 { return math.Round(v*steps) / steps }

package ais

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// mostSenders bounds the memory of a long session. No receiver has this many ships in range,
// so more than that is something else.
const mostSenders = 10_000

// tracker puts together what each ship said. The zero value is ready.
type tracker struct {
	messages int
	seen     map[int]*evidence.Ship
}

// hear takes a message with a right checksum, and reports whether it is one that is read.
func (t *tracker) hear(m message, at time.Time, levelDB float64) bool {
	if !m.known() {
		return false
	}
	t.messages++
	number, now := m.number(8, 30), evidence.At(at)
	s := t.seen[number]
	if s == nil {
		if len(t.seen) >= mostSenders {
			return true
		}
		if t.seen == nil {
			t.seen = map[int]*evidence.Ship{}
		}
		s = &evidence.Ship{MMSI: fmt.Sprintf("%09d", number), FirstHeard: now, LevelDB: levelDB}
		t.seen[number] = s
	}
	s.Messages++
	s.LastHeard, s.LevelDB = now, max(s.LevelDB, levelDB)
	learn(s, m, now)
	return true
}

// decoded returns what was read, with the ships that were heard since then.
func (t *tracker) decoded(since time.Time) evidence.Decoded {
	out := evidence.Decoded{Messages: t.messages}
	for _, s := range t.seen {
		switch {
		case s.Messages < evidence.EnoughMessages:
			out.HeardOnce++
		case since.IsZero() || s.LastHeard >= evidence.At(since):
			// Pointers in it are replaced and never written through, so a copy stays as it is.
			one := *s
			one.LevelDB = round(one.LevelDB, 10)
			out.Ships = append(out.Ships, one)
		}
	}
	slices.SortFunc(out.Ships, func(a, b evidence.Ship) int {
		return cmp.Or(cmp.Compare(b.LastHeard, a.LastHeard), cmp.Compare(a.MMSI, b.MMSI))
	})
	return out
}

func ptr[T any](v T) *T { return &v }

func round(v, steps float64) float64 { return math.Round(v*steps) / steps }

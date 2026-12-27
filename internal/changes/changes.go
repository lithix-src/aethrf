// Package changes compares a scan with what is usual, or with one other. It says which
// changes follow from what the station recorded, and which it cannot explain. It never
// names a cause that nobody measured. It is pure.
package changes

import (
	"cmp"
	"math"
	"slices"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// Enough is how many earlier scans it takes to know what is usual.
const Enough = 12

const (
	common   = 4   // Signals that must move together before it means something.
	together = 4.0 // dB by which each of them moves at least.
	near     = 6.0 // dB that a common explanation may be off for one signal.
	staying  = 3   // Scans in a row that are too many for a burst.
	ampDB    = 11
)

// How much something must differ to count.
const (
	LeastDB      = 6.0 // A signal, if both sides average at least SteadySweeps.
	LeastFewDB   = 8.0 // A signal, if one side averages fewer.
	SteadySweeps = 4
	BackgroundDB = 4.0
)

// Most is how many earlier scans are worth reading.
const Most = 200

// Subject is what changed.
type Subject string

// Subjects, kinds and reasons are part of the contract.
const (
	Signal     Subject = "signal"
	AllSignals Subject = "all_signals"
	Background Subject = "background"
)

// Kind is how it changed.
type Kind string

// Kinds.
const (
	Appeared    Kind = "appeared"
	Disappeared Kind = "disappeared"
	Stronger    Kind = "stronger"
	Weaker      Kind = "weaker"
)

// Reason is why, or what is unusual about it.
type Reason string

// Reasons. The first group explains a change.
const (
	GainMismatch      Reason = "gain_mismatch"
	BinWidthMismatch  Reason = "bin_width_mismatch"
	ReceiverMismatch  Reason = "receiver_mismatch"
	AllSignalsChanged Reason = "all_signals_changed"
	ComesAndGoes      Reason = "comes_and_goes"
	NormalForBand     Reason = "normal_for_band"

	NewSignal          Reason = "new_signal"
	StaysOn            Reason = "stays_on"
	MissingSignal      Reason = "missing_signal"
	UnusualLevel       Reason = "unusual_level"
	MostSignalsChanged Reason = "most_signals_changed"
	BackgroundChanged  Reason = "background_changed"
)

// Change is one difference that is large enough to mention.
type Change struct {
	Subject   Subject
	Kind      Kind
	Explained bool
	Reason    Reason
	Hz        int64 // Of a signal.
	LevelDB   float64
	BeforeDB  float64
	ChangeDB  float64
	// Low and High hold 8 of 10 earlier levels. Both are 0 if one baseline was named.
	Low, High float64
	SeenIn    int // Of the earlier scans.
	// Since is the first scan of the unbroken run that shows a signal's change, as an index
	// into the earlier scans. Their number stands for the scan itself.
	Since int
}

// Report is the result of a comparison.
type Report struct {
	Changes   []Change // Those without an explanation first, then the largest.
	Unchanged int      // Signals that are as before.
}

type comparison struct {
	now       Reading
	reference []Reading // What it is compared with.
	history   []Reading // Earlier scans made alike, oldest first.
	one       bool      // The reference is one named baseline.
	gain      float64   // Of now over the reference.
}

// WithUsual compares a scan with at least Enough earlier ones that were made alike, oldest
// first.
func WithUsual(now Reading, earlier []Reading) Report {
	return comparison{now: now, reference: earlier, history: earlier}.run()
}

// With compares a scan with one baseline. The earlier scans, which may be few, only say how
// a signal behaved.
func With(now, baseline Reading, earlier []Reading) Report {
	return comparison{now: now, reference: []Reading{baseline}, history: earlier, one: true, gain: gain(now.Gains) - gain(baseline.Gains)}.run()
}

func gain(g profile.Gains) float64 {
	db := float64(g.LNAGainDB + g.VGAGainDB)
	if g.AmpEnabled {
		db += ampDB
	}
	return db
}

// track is one frequency at which there is a signal, or was.
type track struct {
	Change
	before, now bool
	seen        []bool // In each scan of the history.
}

func (c comparison) run() Report {
	tracks := c.tracks()
	var r Report
	all, moved := c.allSignals(tracks)
	if moved {
		r.Changes = append(r.Changes, all)
	}
	for _, t := range tracks {
		if !c.large(t) {
			if t.now {
				r.Unchanged++
			}
			continue
		}
		switch {
		case !t.before && t.now:
			t.Kind = Appeared
		case t.before && !t.now:
			t.Kind = Disappeared
		case !t.now:
			continue // Never was a signal.
		default:
			t.Kind = direction(t.ChangeDB)
		}
		t.Since = since(t.seen, t.now)
		c.explain(&t, all, moved)
		r.Changes = append(r.Changes, t.Change)
	}
	if b, ok := c.background(); ok {
		r.Changes = append(r.Changes, b)
	}
	slices.SortStableFunc(r.Changes, func(a, b Change) int {
		return cmp.Or(order(a)-order(b), cmp.Compare(math.Abs(b.ChangeDB), math.Abs(a.ChangeDB)))
	})
	return r
}

// order puts what is unexplained first, and what concerns everything before one signal.
func order(c Change) int {
	n := 0
	if c.Explained {
		n = 2
	}
	if c.Subject == Signal {
		n++
	}
	return n
}

func direction(db float64) Kind {
	if db > 0 {
		return Stronger
	}
	return Weaker
}

// tracks follows each signal of the scan, and each one that was there before.
func (c comparison) tracks() []track {
	var hz []int64
	add := func(r Reading) {
		for _, s := range r.Signals {
			if !slices.ContainsFunc(hz, func(have int64) bool { return same(have, s.Hz, r.Spectrum.BinWidthHz) }) {
				hz = append(hz, s.Hz)
			}
		}
	}
	add(c.now)
	for _, r := range slices.Backward(c.reference) {
		add(r)
	}
	var out []track
	for _, f := range hz {
		t := track{Change: Change{Subject: Signal, Hz: f}, now: c.now.has(f)}
		here := 0
		for _, r := range c.reference {
			if r.has(f) {
				here++
			}
		}
		for _, r := range c.history {
			t.seen = append(t.seen, r.has(f))
			if r.has(f) {
				t.SeenIn++
			}
		}
		t.before = 2*here > len(c.reference)
		if c.measure(&t.Change, func(r Reading) float64 { return r.level(f) }) {
			out = append(out, t)
		}
	}
	return out
}

// measure fills in the levels. It is false if either side did not measure this.
func (c comparison) measure(x *Change, level func(Reading) float64) bool {
	var before []float64
	for _, r := range c.reference {
		if v := level(r); !math.IsNaN(v) {
			before = append(before, v)
		}
	}
	x.LevelDB = level(c.now)
	if len(before) == 0 || math.IsNaN(x.LevelDB) {
		return false
	}
	slices.Sort(before)
	x.BeforeDB = quantile(before, 0.5)
	if !c.one {
		x.Low, x.High = quantile(before, 0.1), quantile(before, 0.9)
	}
	x.ChangeDB = x.LevelDB - x.BeforeDB
	return true
}

// large says whether a signal differs by more than one scan varies by. One that came or
// went counts even if it did so before, because then that explains it.
func (c comparison) large(t track) bool {
	least := LeastDB
	if c.now.Sweeps < SteadySweeps || c.reference[0].Sweeps < SteadySweeps {
		least = LeastFewDB
	}
	return math.Abs(t.ChangeDB) >= least && (t.before != t.now || c.outside(t.Change))
}

func (c comparison) outside(x Change) bool {
	return c.one || x.LevelDB > x.High+1 || x.LevelDB < x.Low-1
}

// allSignals looks for most signals that were there before becoming stronger or weaker at
// once.
func (c comparison) allSignals(tracks []track) (Change, bool) {
	var deltas []float64
	up, down := 0, 0
	for _, t := range tracks {
		if !t.before {
			continue
		}
		deltas = append(deltas, t.ChangeDB)
		if t.ChangeDB >= together {
			up++
		} else if t.ChangeDB <= -together {
			down++
		}
	}
	if len(deltas) < common || 4*max(up, down) < 3*len(deltas) {
		return Change{}, false
	}
	var now, before []float64
	for _, t := range tracks {
		if t.before {
			now, before = append(now, t.LevelDB), append(before, t.BeforeDB)
		}
	}
	for _, v := range [][]float64{deltas, now, before} {
		slices.Sort(v)
	}
	x := Change{Subject: AllSignals, ChangeDB: quantile(deltas, 0.5), LevelDB: quantile(now, 0.5), BeforeDB: quantile(before, 0.5), Reason: MostSignalsChanged, Since: len(c.history)}
	x.Kind = direction(x.ChangeDB)
	c.settings(&x)
	return x, true
}

func (c comparison) background() (Change, bool) {
	x := Change{Subject: Background, Reason: BackgroundChanged, Since: len(c.history)}
	if !c.measure(&x, Reading.noise) || math.Abs(x.ChangeDB) < BackgroundDB || !c.outside(x) {
		return x, false
	}
	x.Kind = direction(x.ChangeDB)
	c.settings(&x)
	return x, true
}

// settings explains a change by what differed in how the two were measured.
func (c comparison) settings(x *Change) bool {
	was := c.reference[0]
	width := math.Abs(was.Spectrum.BinWidthHz-c.now.Spectrum.BinWidthHz) > 1e-6*was.Spectrum.BinWidthHz
	level := x.Kind == Stronger || x.Kind == Weaker
	switch {
	case c.gain*x.ChangeDB > 0 && math.Abs(x.ChangeDB) <= math.Abs(c.gain)+near:
		x.Reason = GainMismatch
	case width && level:
		x.Reason = BinWidthMismatch
	case was.Serial != c.now.Serial && level:
		x.Reason = ReceiverMismatch
	default:
		return false
	}
	x.Explained = true
	return true
}

func (c comparison) explain(t *track, all Change, moved bool) {
	if c.settings(&t.Change) {
		return
	}
	bursts := bands.At(t.Hz).Pattern != bands.Steady && bands.At(t.Hz).Type != bands.Unknown
	stays := len(t.seen)-t.Since >= staying
	switch {
	case moved && all.ChangeDB*t.ChangeDB > 0 && (t.Kind == Disappeared || math.Abs(t.ChangeDB-all.ChangeDB) <= near):
		t.Reason, t.Explained = AllSignalsChanged, true
	case (t.Kind == Appeared || t.Kind == Disappeared) && turns(t.seen, t.now) >= 3:
		t.Reason, t.Explained = ComesAndGoes, true
	case bursts && t.Kind == Appeared && stays:
		t.Reason = StaysOn
	case bursts:
		t.Reason, t.Explained = NormalForBand, true
	case t.Kind == Appeared:
		t.Reason = NewSignal
	case t.Kind == Disappeared:
		t.Reason = MissingSignal
	default:
		t.Reason = UnusualLevel
	}
}

// since returns the index of the first scan of the run that ends with now.
func since(seen []bool, now bool) int {
	i := len(seen)
	for i > 0 && seen[i-1] == now {
		i--
	}
	return i
}

// turns counts how often a signal came or went.
func turns(seen []bool, now bool) int {
	n := 0
	for i, v := range seen {
		next := now
		if i+1 < len(seen) {
			next = seen[i+1]
		}
		if v != next {
			n++
		}
	}
	return n
}

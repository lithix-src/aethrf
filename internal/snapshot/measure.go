package snapshot

import (
	"math"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/library/kinds"
	"github.com/lithix-src/aetherrf/internal/signals"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

// How something is measured. The numbers are our judgement.
const (
	enoughLooks   = 10              // To say whether something comes and goes,
	enoughTime    = 3 * time.Second // over at least this time.
	steadyShare   = 0.9
	enoughRepeats = 4    // Times that something came, before it has a rhythm,
	regular       = 0.15 // if its pauses differ by no more than this share.
	thinBins      = 3
	blockHz       = 1_000_000
	flatDB        = 3.5 // How much the levels within a block differ at most.
	crowdedDB     = 8   // Between the quietest tenth and the middle of a range.
)

// Measured is one signal.
type Measured struct {
	FrequencyHz int64         `json:"frequency_hz"`
	Type        bands.Type    `json:"type"`
	Title       string        `json:"title"`
	KindID      string        `json:"kind_id"`
	AboveDB     float64       `json:"above_noise_db"`
	LevelDB     float64       `json:"level_db"`
	WidthHz     int64         `json:"width_hz"`
	WidthIs     string        `json:"width_is"`
	Shape       kinds.Shape   `json:"shape"`
	Pattern     kinds.Pattern `json:"pattern"`
	SeenIn      int           `json:"seen_in,omitempty"`
	Longest     float64       `json:"longest_seconds,omitempty"`
	Repeats     float64       `json:"repeats_every_seconds,omitempty"`
	Earlier     *Earlier      `json:"earlier,omitempty"`
	Fits        Fit           `json:"fits"`
	Reading     Reading       `json:"reading"`
	Because     []string      `json:"because"`
}

// Earlier counts the scans that were made alike before.
type Earlier struct {
	Scans  int `json:"scans"`
	SeenIn int `json:"seen_in"`
}

// How a width came about.
const (
	widthMeasured = "measured"
	widthAtMost   = "at_most"
	widthCut      = "cut"
)

// looks are the frames, decoded once.
type looks struct {
	frames []Frame
	width  float64
	bins   int
	start  int64
	db     [][]float64
	noise  [][]float64
	mean   Frame // Of all.
	middle float64
	low    float64
}

func newLooks(frames []Frame) *looks {
	s := frames[0].Spectrum
	l := &looks{frames: frames, width: s.BinWidthHz, bins: len(s.Data), start: s.StartHz}
	every := make([]int, len(frames))
	for i, f := range frames {
		l.db, l.noise, every[i] = append(l.db, decode(f.Spectrum)), append(l.noise, signals.Noise(f.Spectrum, f.Sweeps)), i
	}
	l.mean = l.average(every)
	sorted := slices.DeleteFunc(decode(l.mean.Spectrum), math.IsNaN)
	slices.Sort(sorted)
	if len(sorted) > 0 {
		l.middle, l.low = spectrum.Quantile(sorted, 0.5), spectrum.Quantile(sorted, 0.1)
	}
	return l
}

// crowded is true if the middle level is no longer that of the noise. Of noise alone, the two
// are 8 dB apart at most, and that only for a single sweep.
func (l *looks) crowded() bool {
	limit := crowdedDB/math.Sqrt(float64(l.mean.Sweeps)) + 4
	return l.middle-l.low > limit && float64(l.bins)*l.width <= 200_000_000
}

// average is the mean power of some frames.
func (l *looks) average(which []int) Frame {
	if len(which) == 1 {
		return l.frames[which[0]]
	}
	b, sweeps := spectrum.NewBins(l.start, l.width, l.bins), 0
	for _, f := range which {
		for i, v := range l.db[f] {
			b.Add(i, v)
		}
		sweeps += l.frames[f].Sweeps
	}
	return Frame{At: l.frames[which[0]].At, Spectrum: packed(b), Sweeps: sweeps}
}

func packed(b *spectrum.Bins) evidence.Spectrum {
	offset, scale, data := spectrum.Quantize(b.Mean())
	return evidence.Spectrum{StartHz: b.StartHz, BinWidthHz: b.Width, OffsetDB: offset, ScaleDB: scale, Data: data}
}

// highest keeps the highest level of each bin, which shows what the mean dilutes.
func (l *looks) highest() evidence.Spectrum {
	db := slices.Clone(l.db[0])
	for _, one := range l.db[1:] {
		for i, v := range one {
			if math.IsNaN(db[i]) || v > db[i] {
				db[i] = v
			}
		}
	}
	offset, scale, data := spectrum.Quantize(db)
	return evidence.Spectrum{StartHz: l.start, BinWidthHz: l.width, OffsetDB: offset, ScaleDB: scale, Data: data}
}

func (l *looks) bin(hz int64) int {
	return max(0, min(l.bins-1, int(math.Floor(float64(hz-l.start)/l.width))))
}

// signals finds and measures them, in no particular order.
func (l *looks) signals() []Measured {
	found := signals.Find(l.mean.Spectrum, l.mean.Sweeps)
	if len(l.frames) > 1 {
		// A burst in one of many looks is lost in their mean.
		for _, s := range signals.Find(l.highest(), 1) {
			near := func(o signals.Signal) bool {
				return math.Abs(float64(o.Hz-s.Hz)) <= max(float64(bands.At(s.Hz).ApartHz)/2, 1.5*l.width)
			}
			if !slices.ContainsFunc(found, near) {
				found = append(found, s)
			}
		}
		slices.SortFunc(found, func(a, b signals.Signal) int { return int(a.Hz - b.Hz) })
	}
	out := make([]Measured, 0, len(found))
	for i, s := range found {
		// It ends half way to its neighbors at the latest.
		low, high := 0, l.bins-1
		if i > 0 {
			low = l.bin((found[i-1].Hz + s.Hz) / 2)
		}
		if i < len(found)-1 {
			high = l.bin((s.Hz + found[i+1].Hz) / 2)
		}
		out = append(out, l.measure(s, low, high))
	}
	return out
}

func (l *looks) measure(s signals.Signal, low, high int) Measured {
	t := bands.At(s.Hz).Type
	m := Measured{
		FrequencyHz: s.Hz, Type: t, Title: t.Title(), KindID: kinds.For(t, s.Hz).ID, Pattern: kinds.NotKnown,
		AboveDB: s.AboveDB, LevelDB: s.LevelDB, Because: []string{},
	}
	from, to := l.extent(&m, l.mean, low, high)
	if on := l.present(&m, from, to); on != nil && m.Pattern != kinds.Steady {
		// Measured again while it was there, because the pauses pull the mean down.
		while := l.average(on)
		noise, peak := signals.Noise(while.Spectrum, while.Sweeps), l.bin(s.Hz)
		db := decode(while.Spectrum)
		for i := max(low, peak-2); i <= min(high, peak+2); i++ {
			if db[i] > db[peak] {
				peak = i
			}
		}
		m.LevelDB, m.AboveDB = tenth(db[peak]), tenth(db[peak]-noise[peak])
		l.extent(&m, while, low, high)
	}
	return m
}

// extent measures width and shape between two neighbors, and returns the bins that are part
// of the signal. They are those that stand out around the peak. One bin may be missing.
func (l *looks) extent(m *Measured, f Frame, low, high int) (from, to int) {
	db, noise := decode(f.Spectrum), signals.Noise(f.Spectrum, f.Sweeps)
	peak := l.bin(m.FrequencyHz)
	for i := max(low, peak-2); i <= min(high, peak+2); i++ {
		if db[i] > db[peak] {
			peak = i
		}
	}
	// A third of the height is far enough down for the sides of an FM station, and for a
	// television channel, whose pilot is much higher than the rest.
	limit := noise[peak] + max(signals.Margin(f.Sweeps)-2, (db[peak]-noise[peak])/3)
	reach := func(step, end int) int {
		i := peak
		for i != end {
			switch {
			case db[i+step] >= limit:
				i += step
			case i+step != end && db[i+2*step] >= limit:
				i += 2 * step
			default:
				return i
			}
		}
		return i
	}
	from, to = reach(-1, low), reach(1, high)
	n := to - from + 1
	m.WidthHz, m.WidthIs = int64(math.Round(float64(n)*l.width)), widthMeasured
	inside := slices.DeleteFunc(slices.Clone(db[from:to+1]), math.IsNaN)
	slices.Sort(inside)
	spread := math.Inf(1)
	if len(inside) > 0 {
		spread = (spectrum.Quantile(inside, 0.85) - spectrum.Quantile(inside, 0.15)) / 2
	}
	switch {
	case n <= thinBins:
		m.Shape, m.WidthIs = kinds.Thin, widthAtMost
	case m.WidthHz >= blockHz && spread <= flatDB:
		m.Shape = kinds.Block
	default:
		m.Shape = kinds.Hill
	}
	if n > thinBins && (from == low || to == high) {
		m.WidthIs = widthCut
	}
	return from, to
}

// present says in which looks a signal was there, and what follows from that. Nil means that
// there are too few looks to tell.
func (l *looks) present(m *Measured, from, to int) []int {
	n := len(l.frames)
	if n < enoughLooks || l.frames[n-1].At.Sub(l.frames[0].At) < enoughTime {
		return nil
	}
	mean := decode(l.mean.Spectrum)
	top := l.bin(m.FrequencyHz)
	for i := from; i <= to; i++ {
		if mean[i] > mean[top] {
			top = i
		}
	}
	if m.Shape == kinds.Thin {
		from, to = top, top
	}
	above := make([]float64, n)
	for i := range l.frames {
		part := make([]float64, 0, to-from+1)
		for k := from; k <= to; k++ {
			if v := l.db[i][k] - l.noise[i][k]; !math.IsNaN(v) {
				part = append(part, v)
			}
		}
		if len(part) > 0 {
			slices.Sort(part)
			above[i] = spectrum.Quantile(part, 0.5)
		}
	}
	// Half of its usual height, but not so little that noise reaches it.
	sorted := slices.Clone(above)
	slices.Sort(sorted)
	limit := max(5, spectrum.Quantile(sorted, 0.95)/2)
	var on []int
	for i, v := range above {
		if v >= limit {
			on = append(on, i)
		}
	}
	if limit == 5 && l.frames[0].Sweeps < 4 && m.Shape == kinds.Thin || len(on) == 0 {
		// So weak in single sweeps that noise looks the same, or shorter than its bin shows.
		on = nil
		for i := range above {
			if above[i] >= signals.Margin(l.frames[i].Sweeps) {
				on = append(on, i)
			}
		}
		if len(on) == 0 {
			return nil
		}
	}
	m.SeenIn = len(on)
	m.rhythm(l, on)
	return on
}

// rhythm tells what is steady, what came once, and what repeats.
func (m *Measured) rhythm(l *looks, on []int) {
	n := len(l.frames)
	at := func(i int) float64 { return l.frames[i].At.Sub(l.frames[0].At).Seconds() }
	each := at(n-1) / float64(n-1)
	var begins []float64
	run := 0.0
	for i, k := range on {
		// A single look without it is no pause.
		if i == 0 || k-on[i-1] > 2 {
			begins, run = append(begins, at(k)), at(k)
		}
		m.Longest = max(m.Longest, tenth(at(k)-run+each))
	}
	switch {
	case float64(len(on)) >= steadyShare*float64(n):
		m.Pattern = kinds.Steady
		return
	case len(begins) == 1:
		m.Pattern = kinds.Once
		return
	}
	m.Pattern = kinds.OnAndOff
	if len(begins) < enoughRepeats {
		return
	}
	mean := (begins[len(begins)-1] - begins[0]) / float64(len(begins)-1)
	differ := 0.0
	for i := range begins[1:] {
		off := begins[i+1] - begins[i] - mean
		differ += off * off
	}
	if math.Sqrt(differ/float64(len(begins)-1)) <= regular*mean {
		m.Repeats = tenth(mean)
	}
}

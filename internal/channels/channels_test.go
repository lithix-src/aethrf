package channels

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/finder"
)

func kind(t bands.Type) Kind {
	return Kinds[slices.IndexFunc(Kinds, func(k Kind) bool { return k.Type == t })]
}

const minute = int64(time.Minute / time.Millisecond)

func fm(at int64, seen ...int64) Look {
	l := Look{Scan{"main", fmt.Sprint("obs_", at), at, 87_500_000, 108_000_000, 50_000}, map[int64]float64{}}
	for i, hz := range seen {
		l.Seen[hz] = float64(40 - i)
	}
	return l
}

func words(all []Channel) string {
	out := []string{}
	for _, c := range all {
		out = append(out, fmt.Sprintf("%.1f %s", float64(c.Hz)/1e6, c.State))
	}
	return strings.Join(out, ", ")
}

func TestList(t *testing.T) {
	const a, b, c = 94_900_000, 98_100_000, 101_100_000
	now := 10 * 24 * 60 * minute
	at := func(minutes int64) int64 { return now - minutes*minute }
	missing := Try{"main", "obs_t", at(30), a, false, false, "", nil}
	for name, x := range map[string]struct {
		looks []Look
		tries []Try
		kept  []Kept
		want  string
	}{
		"nothing":                        {},
		"the strongest first":            {looks: []Look{fm(at(5), b, a)}, want: "98.1 here, 94.9 here"},
		"one weak scan":                  {looks: []Look{fm(at(5), b), fm(at(10), a, b)}, want: "98.1 here, 94.9 missed"},
		"three scans without it":         {looks: []Look{fm(at(5), b), fm(at(6), b), fm(at(7), b), fm(at(8), a, b)}, want: "98.1 here"},
		"nobody looked for a day":        {looks: []Look{fm(at(2000), a)}, want: "94.9 old"},
		"received before stronger":       {looks: []Look{fm(at(5), b, a)}, tries: []Try{{"main", "o", at(60), a, true, true, "KXYZ", nil}}, want: "94.9 here, 98.1 here"},
		"received and never scanned":     {tries: []Try{{"main", "o", at(60), a, true, true, "", nil}}, want: "94.9 here"},
		"received, then three misses":    {looks: []Look{fm(at(5)), fm(at(6)), fm(at(7))}, tries: []Try{{"main", "o", at(60), a, true, true, "", nil}}},
		"tried in vain":                  {looks: []Look{fm(at(5), b, a)}, tries: []Try{missing}, want: "98.1 here, 94.9 unreadable"},
		"tried in vain, and nothing":     {looks: []Look{fm(at(5), b)}, tries: []Try{missing}, want: "98.1 here"},
		"tried in vain, long ago":        {looks: []Look{fm(at(5), b, a)}, tries: []Try{{"main", "o", at(400), a, false, true, "", nil}}, want: "98.1 here, 94.9 here"},
		"tried in vain, then it arrived": {looks: []Look{fm(at(5), b, a)}, tries: []Try{{"main", "o", at(6), a, true, true, "", nil}, missing}, want: "94.9 here, 98.1 here"},
		"kept":                           {looks: []Look{fm(at(5), b, a)}, kept: []Kept{{a, ""}, {c, "Jazz"}}, want: "94.9 here, 98.1 here, 101.1 gone"},
		"kept, and nobody looked":        {kept: []Kept{{c, ""}}, want: "101.1 not_checked"},
		"another radio hears it": {looks: []Look{fm(at(5)), fm(at(6)), fm(at(7)), {Scan{"attic", "o", at(9), 87_500_000, 108_000_000, 50_000}, map[int64]float64{a: 20}}},
			want: "94.9 here"},
		"a scan of a part says nothing about the rest": {looks: []Look{
			{Scan{"main", "o", at(1), 97_000_000, 100_000_000, 25_000}, map[int64]float64{b: 30}}, {Scan{"main", "o", at(2), 97_000_000, 100_000_000, 25_000}, nil},
			{Scan{"main", "o", at(3), 97_000_000, 100_000_000, 25_000}, nil}, fm(at(4), a)}, want: "94.9 here, 98.1 here"},
	} {
		got, _ := kind(bands.FMBroadcast).List(x.looks, x.tries, x.kept, now)
		if words(got) != x.want {
			t.Errorf("%s: %s, want %s", name, words(got), x.want)
		}
	}
	got, looked := kind(bands.FMBroadcast).List([]Look{fm(at(5), a)}, []Try{{"main", "o", at(60), a, true, true, "KXYZ", nil}}, []Kept{{a, ""}}, now)
	if one := got[0]; one.Name != "KXYZ" || !one.Received || !one.Kept || one.AboveDB != 40 || one.SeenAt != at(5) || looked != at(5) {
		t.Errorf("%+v, looked %d", one, looked)
	}
}

// The newest three that cover a channel are enough, and a coarse look at everything says nothing.
func TestNewest(t *testing.T) {
	k := kind(bands.TVBroadcast)
	scan := func(id string, from, to int64, bin float64) Scan {
		return Scan{"main", id, 0, from * 1e6, to * 1e6, bin}
	}
	got := []string{}
	for _, s := range k.Newest([]Scan{scan("everything", 1, 6000, 1e6), scan("a", 470, 608, 1e5), scan("b", 470, 608, 1e5), scan("fm", 88, 108, 1e5), scan("c", 470, 608, 1e5),
		scan("too many", 470, 608, 1e5), scan("other piece", 174, 216, 1e5), scan("elsewhere", 2400, 2500, 1e5)}) {
		got = append(got, s.ObservationID)
	}
	if strings.Join(got, " ") != "a b c other piece" {
		t.Errorf("read %v", got)
	}
}

// A block is a channel, and a line is not. Stretches without data are neither.
func TestBlocks(t *testing.T) {
	s := evidence.Spectrum{StartHz: 470_000_000, BinWidthHz: 100_000, OffsetDB: -100, ScaleDB: 1, Data: make([]byte, 1380)}
	for i := range s.Data {
		hz := 470_000_000 + int64(i)*100_000
		switch c, _ := bands.TelevisionAt(hz); {
		case c.Number == 25 && max(hz-c.MiddleHz, c.MiddleHz-hz) < 2_700_000:
			s.Data[i] = 40
		case hz == 485_000_000:
			s.Data[i] = 70
		case c.Number == 30:
			s.Data[i] = 255
		default:
			s.Data[i] = byte(18 + i%4)
		}
	}
	if got := kind(bands.TVBroadcast).Seen(nil, s); len(got) != 1 || got[539_000_000] < 20 {
		t.Errorf("channels %v", got)
	}
	if got := blocks(evidence.Spectrum{StartHz: 470_000_000, BinWidthHz: 1e5}); len(got) != 0 {
		t.Errorf("an empty one shows %v", got)
	}
}

func TestKinds(t *testing.T) {
	for _, k := range Kinds {
		if len(k.all()) == 0 {
			t.Errorf("%s has no channels", k.Type)
		}
		left := k.all()
		for _, id := range k.Recipes {
			p, ok := finder.Recipe(id)
			if !ok {
				t.Fatalf("%s: there is no recipe %s", k.Type, id)
			}
			s := Scan{StartHz: p.Sweep.StartHz, StopHz: p.Sweep.StopHz, BinHz: float64(p.Sweep.BinWidthHz)}
			if !k.Useful(s) {
				t.Errorf("%s: a scan with %s does not count", k.Type, id)
			}
			left = slices.DeleteFunc(left, func(hz int64) bool { return k.covers(s, hz) })
		}
		if len(left) > 0 {
			t.Errorf("%s: no recipe looks at %v", k.Type, left)
		}
	}
	for hz, want := range map[int64]int64{540_000_000: 539_000_000, 94_950_000: 94_900_000, 162_551_000: 162_550_000, 1_090_000_000: 0, 73_000_000: 0} {
		if _, at, ok := Of(hz); at != want && ok || ok != (want != 0) {
			t.Errorf("%d belongs to %d, %v", hz, at, ok)
		}
	}
}

func TestFresh(t *testing.T) {
	far := fm(1)
	far.ReceiverID = "second"
	for name, c := range map[string]struct {
		looks    []Look
		want     []int64
		compared bool
	}{
		"nobody looked":               {},
		"looked at twice":             {looks: []Look{fm(2, 98_100_000), fm(1)}},
		"in the newest look only":     {looks: []Look{fm(3, 98_100_000, 101_300_000), fm(2, 101_300_000), fm(1)}, want: []int64{98_100_000}, compared: true},
		"it came back":                {looks: []Look{fm(3, 98_100_000), fm(2), fm(1, 98_100_000)}, compared: true},
		"it is gone":                  {looks: []Look{fm(3), fm(2), fm(1)}, compared: true},
		"another radio looked before": {looks: []Look{fm(3, 98_100_000), fm(2), far}},
	} {
		if got, compared := kind(bands.FMBroadcast).Fresh(c.looks); !slices.Equal(got, c.want) || compared != c.compared {
			t.Errorf("%s: %v %v", name, got, compared)
		}
	}
}

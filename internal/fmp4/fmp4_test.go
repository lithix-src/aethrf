package fmp4_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/lithix-src/aetherrf/internal/fmp4"
	"github.com/lithix-src/aetherrf/internal/receiver/simulated/testcard"
)

func TestPiecesSayWhatTheyAre(t *testing.T) {
	card := testcard.New()
	about, err := fmp4.Read(card.First)
	if err != nil || about.Width != 640 || about.Height != 360 || about.Codecs != "avc1.4d401f,mp4a.40.2" {
		t.Fatalf("%+v, %v", about, err)
	}
	last := 0.0
	for n := range 9 {
		from, to := about.Seconds(card.Next())
		if math.Abs(from-last) > 0.03 || to-from < 0.98 || to-from > 1.05 {
			t.Errorf("piece %d is from %.3f to %.3f, after %.3f", n, from, to, last)
		}
		last = to
	}
}

// However the bytes arrive, the same pieces come out.
func TestSplitting(t *testing.T) {
	card := testcard.New()
	want := [][]byte{card.First, card.Next(), card.Next()}
	all := bytes.Join(want, nil)
	for _, size := range []int{1, 7, 1000, len(all)} {
		var s fmp4.Splitter
		var got [][]byte
		for rest := all; len(rest) > 0; rest = rest[min(size, len(rest)):] {
			if err := s.Push(rest[:min(size, len(rest))], func(p []byte) { got = append(got, p) }); err != nil {
				t.Fatal(err)
			}
		}
		if len(got) != len(want) || !bytes.Equal(bytes.Join(got, nil), all) || !bytes.Equal(got[1], want[1]) {
			t.Errorf("in steps of %d: %d pieces", size, len(got))
		}
	}
}

// What is recorded in the middle of a session begins at zero and says how long it is.
func TestAPartBecomesAVideoOfItsOwn(t *testing.T) {
	card := testcard.New()
	about, _ := fmp4.Read(card.First)
	card.Next()
	card.Next()
	one := card.Next()
	begin, _ := about.Seconds(one)
	about.Move(one, begin)
	if from, to := about.Seconds(one); from > 0.001 || to < 0.98 {
		t.Errorf("it is from %.3f to %.3f", from, to)
	}
	about.Last(card.First, 12.5)
	at := bytes.Index(card.First, []byte("mvhd"))
	if scale, n := binary.BigEndian.Uint32(card.First[at+16:]), binary.BigEndian.Uint32(card.First[at+20:]); float64(n)/float64(scale) != 12.5 {
		t.Errorf("it says %d of %d", n, scale)
	}
}

func TestWhatIsNoVideo(t *testing.T) {
	if _, err := fmp4.Read([]byte("\x00\x00\x00\x08moov")); !errors.Is(err, fmp4.ErrBroken) {
		t.Errorf("empty: %v", err)
	}
	var s fmp4.Splitter
	if err := s.Push([]byte("this is only text"), func([]byte) {}); !errors.Is(err, fmp4.ErrBroken) {
		t.Errorf("text: %v", err)
	}
}

func FuzzPieces(f *testing.F) {
	card := testcard.New()
	f.Add(card.First)
	f.Add(card.Next())
	f.Fuzz(func(_ *testing.T, b []byte) {
		about, _ := fmp4.Read(b)
		about.Seconds(b)
		about.Move(b, 1)
		about.Last(b, 1)
	})
}

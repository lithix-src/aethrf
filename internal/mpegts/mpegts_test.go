package mpegts

import (
	"bytes"
	"testing"

	"github.com/lithix-src/aetherrf/internal/mpegts/mpegtstest"
)

func TestProgramsAreFound(t *testing.T) {
	s := New()
	s.Push(mpegtstest.Lists())
	got := s.Programs()
	if len(got) != 2 || got[0] != (Program{3, 9, 1, "KQED-HD", true, false}) || got[1] != (Program{4, 9, 2, "Kids", true, false}) {
		t.Fatalf("%+v", got)
	}
}

// Encrypted programs are named as such, and nothing of them comes out.
func TestEncryptedProgramsStayClosed(t *testing.T) {
	s := New()
	s.Push(mpegtstest.Lists())
	closed := bytes.Repeat(mpegtstest.Content(0x31, 0x80), enough)
	s.Push(closed)
	if got := s.Programs(); !got[0].Encrypted || got[0].Video || got[1].Encrypted {
		t.Errorf("%+v", got)
	}
	if out := s.Take(3, closed, nil); len(out) != 0 {
		t.Errorf("%d bytes came out", len(out))
	}
}

func TestOneProgramIsTakenOut(t *testing.T) {
	s := New()
	all := mpegtstest.Lists()
	s.Push(all)
	damaged := mpegtstest.Content(0x41, 0)
	damaged[1] |= 0x80
	out := s.Take(4, bytes.Join([][]byte{all, mpegtstest.Content(0x41, 0), mpegtstest.Content(0x31, 0), mpegtstest.Content(0x44, 0), damaged, mpegtstest.Content(0x1ff, 0)}, nil), nil)
	again := New()
	again.Push(out)
	got := again.Programs()
	if len(got) != 1 || got[0].Number != 4 || !got[0].Video {
		t.Errorf("%+v", got)
	}
	var pids []int
	for ; len(out) > 0; out = out[packetSize:] {
		pids = append(pids, pidOf(out))
	}
	if want := []int{0, 0x40, 0x41, 0x44}; len(pids) != 4 || pids[0] != want[0] || pids[1] != want[1] || pids[2] != want[2] || pids[3] != want[3] {
		t.Errorf("packets of %#x", pids)
	}
	if out := s.Take(5, all, nil); len(out) != 0 {
		t.Error("a program that is not there came out")
	}
}

// A table with a mistake in it, or with a missing packet, is not believed.
func TestDamagedTablesAreNotRead(t *testing.T) {
	all := mpegtstest.Lists()
	bad := bytes.Clone(all)
	bad[20] ^= 1
	s := New()
	s.Push(bad)
	if got := s.Programs(); len(got) != 0 {
		t.Errorf("%+v", got)
	}
	s = New()
	last := len(all) - 2*packetSize
	s.Push(append(bytes.Clone(all[:last]), all[last+packetSize:]...))
	if got := s.Programs(); len(got) != 2 || got[0].Name != "" {
		t.Errorf("%+v", got)
	}
}

func FuzzPush(f *testing.F) {
	f.Add(mpegtstest.Lists())
	f.Fuzz(func(_ *testing.T, b []byte) {
		s := New()
		s.Push(b)
		for _, p := range s.Programs() {
			s.Take(p.Number, b, nil)
		}
	})
}

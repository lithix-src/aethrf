package whereabouts

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"
)

var greenwich = Point{51.4779, -0.0015}

func TestDistanceAndDirection(t *testing.T) {
	for _, c := range []struct {
		name    string
		to      Point
		km      float64
		bearing int
		wind    string
	}{
		{"Eiffel Tower", Point{48.8584, 2.2945}, 334, 150, "southeast"},
		{"Statue of Liberty", Point{40.6892, -74.0445}, 5583, 288, "west"},
		{"Sydney Opera House", Point{-33.8568, 151.2153}, 16990, 60, "northeast"},
		{"the same", greenwich, 0, 0, "north"},
	} {
		if km := Distance(greenwich, c.to) / 1000; math.Abs(km-c.km) > c.km/100 {
			t.Errorf("%s: %.0f km", c.name, km)
		}
		if b := Bearing(greenwich, c.to); b < c.bearing-2 || b > c.bearing+2 || Direction(b) != c.wind {
			t.Errorf("%s: %d, %s", c.name, b, Direction(b))
		}
	}
	// Over the line where the date changes, the short way.
	if a, b := (Point{0, 179.5}), (Point{0, -179.5}); Distance(a, b) > 112_000 || Bearing(a, b) != 90 {
		t.Errorf("%.0f m, %d", Distance(a, b), Bearing(a, b))
	}
	for bearing, want := range map[int]string{0: "north", 22: "north", 23: "northeast", 180: "south", 338: "north", 337: "northwest", 359: "north"} {
		if got := Direction(bearing); got != want {
			t.Errorf("%d is %s", bearing, got)
		}
	}
	for m, want := range map[float64]int{0: 0, 49: 0, 151: 200, 9_940: 9_900, 9_990: 10_000, 10_600: 11_000} {
		if got := Round(m); got != want {
			t.Errorf("%.0f m became %d", m, got)
		}
	}
}

func TestStore(t *testing.T) {
	dir, now := t.TempDir(), time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range []time.Time{now, now.Add(time.Hour)} {
		if err := s.Set(Place{Point: greenwich, AccuracyM: 10, Source: FromDevice, SharedAt: at}); err != nil {
			t.Fatal(err)
		}
	}
	if s, err = Open(dir); err != nil {
		t.Fatal(err)
	}
	if p, known := s.Get(now.Add(Lifetime)); !known || p.Point != greenwich {
		t.Errorf("%+v %v", p, known)
	}
	if _, known := s.Get(now.Add(Lifetime + time.Hour)); known {
		t.Error("still known")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*")); len(left) != 1 {
		t.Errorf("%v", left)
	}
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte(`{"lat`), 0o600); err != nil {
		t.Fatal(err)
	}
	if s, err = Open(dir); err != nil {
		t.Fatal(err)
	}
	if _, known := s.Get(now); known {
		t.Error("a broken file is a place")
	}
	if was, err := s.Forget(); was || err != nil {
		t.Errorf("%v %v", was, err)
	}
}

func TestBrokenTile(t *testing.T) {
	for name, body := range map[string]string{"x_y.json": `{}`, "0_0.json": `{"towns":[["A",1]]}`} {
		if _, err := ReadNames(fstest.MapFS{name: {Data: []byte(body)}}); err == nil {
			t.Errorf("%s was read", name)
		}
	}
}

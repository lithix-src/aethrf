// Package whereabouts keeps where the people who use the station are, as one of them shared it, and works
// out how far away something is and in which direction. It asks nobody and is apart from the journal,
// so that a journal can be read by others without telling them.
package whereabouts

import (
	"encoding/json"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	fileName    = "place.json"
	stationFile = "station-place.json"
	// Lifetime is how long a place is known after it was shared last. It protects people who forget
	// that they shared it, so it is no limit that can be raised.
	Lifetime = 24 * time.Hour

	earthRadius = 6_371_000 // Meters.
)

// Where a place comes from.
const (
	FromDevice = "device"
	FromMap    = "map"
)

// Point is a position in degrees.
type Point struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Place is where we are. AccuracyM is how far off that may be.
type Place struct {
	Point
	AccuracyM float64   `json:"accuracy_m"`
	Source    string    `json:"source"`
	SharedAt  time.Time `json:"shared_at"`
	SharedBy  string    `json:"shared_by"`
}

// Store holds the last place, and nothing from before.
type Store struct {
	file  string
	stays bool // It is no person's place, so it does not get too old.
	mu    sync.Mutex
	now   *Place
}

// Open reads what is in the directory. A file that cannot be understood is as good as none.
func Open(dir string) (*Store, error) { return open(&Store{file: filepath.Join(dir, fileName)}) }

// OpenStation reads where the station itself is. That stays until someone changes it.
func OpenStation(dir string) (*Store, error) {
	return open(&Store{file: filepath.Join(dir, stationFile), stays: true})
}

func open(s *Store) (*Store, error) {
	raw, err := os.ReadFile(s.file)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var p Place
	if json.Unmarshal(raw, &p) == nil && !p.SharedAt.IsZero() {
		s.now = &p
		return s, nil
	}
	return s, os.Remove(s.file)
}

// Get returns the place, unless it is too old. One from the future was shared before the clock went back.
func (s *Store) Get(now time.Time) (Place, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.now == nil || s.old(now) {
		return Place{}, false
	}
	return *s.now, true
}

// Set replaces the place. It is on the disk whole or not at all.
func (s *Store) Set(p Place) error {
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := replace(s.file, raw); err != nil {
		return err
	}
	s.now = &p
	return nil
}

// replace writes a file whole or not at all. Only the station can read it.
func replace(file string, raw []byte) error {
	f, err := os.CreateTemp(filepath.Dir(file), filepath.Base(file)+".*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = f.Write(raw)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), file)
}

// Forget removes the place, and reports whether there was one.
func (s *Store) Forget() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.forget()
}

// Expire removes a place that is too old, and reports whether there was one.
func (s *Store) Expire(now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.now == nil || !s.old(now) {
		return false, nil
	}
	return s.forget()
}

func (s *Store) old(now time.Time) bool { return !s.stays && now.Sub(s.now.SharedAt) >= Lifetime }

func (s *Store) forget() (bool, error) {
	if s.now == nil {
		return false, nil
	}
	if err := os.Remove(s.file); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	s.now = nil
	return true, nil
}

func radians(degrees float64) float64 { return degrees * math.Pi / 180 }

// Distance is the shortest way over the globe, in meters.
func Distance(a, b Point) float64 {
	north, east := radians(b.Latitude-a.Latitude)/2, radians(b.Longitude-a.Longitude)/2
	h := math.Pow(math.Sin(north), 2) + math.Cos(radians(a.Latitude))*math.Cos(radians(b.Latitude))*math.Pow(math.Sin(east), 2)
	return 2 * earthRadius * math.Asin(math.Sqrt(min(1, h)))
}

// Bearing is the direction in which the way from a to b begins, in whole degrees from true north.
func Bearing(a, b Point) int {
	from, to, east := radians(a.Latitude), radians(b.Latitude), radians(b.Longitude-a.Longitude)
	y, x := math.Sin(east)*math.Cos(to), math.Cos(from)*math.Sin(to)-math.Sin(from)*math.Cos(to)*math.Cos(east)
	return (int(math.Round(math.Atan2(y, x)*180/math.Pi)) + 360) % 360
}

var winds = [8]string{"north", "northeast", "east", "southeast", "south", "southwest", "west", "northwest"}

// Direction puts a bearing into a word.
func Direction(bearing int) string { return winds[(bearing*2+45)/90%8] }

// Round leaves out digits of a distance that nobody knows.
func Round(meters float64) int {
	step := 1000.0
	if meters < 9950 {
		step = 100
	}
	return int(math.Round(meters/step) * step)
}

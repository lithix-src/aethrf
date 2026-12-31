package mesh

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/whereabouts"
)

const suffix = ".json"

// Reasons why the store refuses something.
var (
	ErrUnknown = errors.New("no such source")
	ErrFull    = errors.New("as many sources as fit take part")
)

// Store has a file for each source, which only the station can read.
type Store struct {
	dir string
	mu  sync.Mutex
	all map[string]Source
}

// Open reads what is in the directory. A file that cannot be understood is as good as none.
func Open(dir string) (*Store, error) {
	s := &Store{dir: dir, all: map[string]Source{}}
	files, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		name := filepath.Join(dir, f.Name())
		raw, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		var one Source
		if id, ok := strings.CutSuffix(f.Name(), suffix); ok && json.Unmarshal(raw, &one) == nil && one.ID == id {
			s.all[id] = one
		} else if err := os.Remove(name); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// Sources returns all that were heard from lately, by name, with what is not too old.
func (s *Store) Sources(now time.Time) []Source {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Source{}
	for _, one := range s.all {
		if now.Sub(one.lastSign()) < Lifetime {
			out = append(out, one.fresh(now))
		}
	}
	slices.SortFunc(out, func(a, b Source) int {
		return strings.Compare(a.Name+"\x00"+a.ID, b.Name+"\x00"+b.ID)
	})
	return out
}

// Get returns one source.
func (s *Store) Get(id string) (Source, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	one, ok := s.all[id]
	return one, ok
}

// Join registers a source, or changes its name and kind.
func (s *Store) Join(now time.Time, id, name, kind string, simulated bool, owner authority.Attribution) (Source, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	one, known := s.all[id]
	if !known {
		if len(s.all) >= MostSources {
			return one, ErrFull
		}
		one = Source{ID: id, Since: now, Owner: owner}
	}
	one.Name, one.Kind, one.Simulated = name, kind, simulated
	return one, s.keep(one)
}

// Report adds what a source found.
func (s *Store) Report(now time.Time, id string, foundAt time.Time, place *whereabouts.Point, found []Finding) (Source, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	one, known := s.all[id]
	if !known {
		return one, ErrUnknown
	}
	one = one.with(now, foundAt, place, found)
	return one, s.keep(one)
}

// Leave removes a source and everything that it reported.
func (s *Store) Leave(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.remove(id)
}

// Expire removes what is too old, on the disk too, and returns the sources that are gone.
func (s *Store) Expire(now time.Time) (gone []Source, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, one := range s.all {
		if now.Sub(one.lastSign()) >= Lifetime {
			if e := s.remove(id); e != nil {
				err = errors.Join(err, e)
				continue
			}
			gone = append(gone, one)
		} else if left := one.fresh(now); len(left.Findings) != len(one.Findings) {
			err = errors.Join(err, s.keep(left))
		}
	}
	return gone, err
}

func (s *Store) remove(id string) error {
	if err := os.Remove(filepath.Join(s.dir, id+suffix)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	delete(s.all, id)
	return nil
}

// keep writes a source. It is on the disk whole or not at all.
func (s *Store) keep(one Source) error {
	raw, err := json.Marshal(one)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(s.dir, one.ID+".*") // Only the station can read it. Open removes one that was left over.
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = f.Write(raw)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), filepath.Join(s.dir, one.ID+suffix)); err != nil {
		return err
	}
	s.all[one.ID] = one
	return nil
}

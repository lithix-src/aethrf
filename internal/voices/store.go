package voices

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/logs"
)

const (
	// OnFile is there while the speech program shall work. It is written when all pieces are complete.
	OnFile = "on"
	// done is in the directory of a complete piece, with its checksum.
	done = ".done"
	// starting is how long the program may need until it answers.
	starting = 90 * time.Second
)

// Progress is how it is now.
type Progress struct {
	On bool
	// Ready says that the program has all it needs. It may still be loading.
	Ready bool
	// Starting says that this is so recent that the program may not answer yet.
	Starting  bool
	Unpacking bool
	// Failed says why the station gave up, in words for people. Turning it on again tries once more.
	Failed string
	// Bytes of Total are here. Disk is what they take in the end.
	Bytes, Total, Disk int64
}

// Store is the directory that the station shares with the speech program.
type Store struct {
	dir    string
	pieces []Piece
	fetch  Fetch
	log    *logs.Log
	// busy is full while someone changes the directory.
	busy chan struct{}
	wake chan struct{}

	mu        sync.Mutex
	on        bool
	cancel    context.CancelFunc // Of what is being downloaded.
	unpacking bool
	failed    string
	since     time.Time // When it became ready.
}

// Open does not look at the internet. Run does the work.
func Open(dir string, pieces []Piece, on bool, fetch Fetch, log *logs.Log) *Store {
	return &Store{dir: dir, pieces: pieces, fetch: fetch, log: log, on: on, busy: make(chan struct{}, 1), wake: make(chan struct{}, 1), since: time.Now()}
}

func (s *Store) at(parts ...string) string {
	return filepath.Join(append([]string{s.dir}, parts...)...)
}

func (s *Store) complete(p Piece) bool {
	raw, err := os.ReadFile(s.at(p.Name, done))
	return err == nil && string(raw) == p.mark()
}

// Progress reads what is on the disk, so it is also right after a restart.
func (s *Store) Progress() Progress {
	s.mu.Lock()
	out := Progress{On: s.on, Unpacking: s.unpacking, Failed: s.failed, Starting: time.Since(s.since) < starting}
	s.mu.Unlock()
	for _, p := range s.pieces {
		out.Total += p.Bytes
		out.Disk += p.Disk
		if s.complete(p) {
			out.Bytes += p.Bytes
		} else if info, err := os.Stat(s.at(p.part())); err == nil {
			out.Bytes += min(info.Size(), p.Bytes)
		}
	}
	raw, err := os.ReadFile(s.at(OnFile))
	out.Ready = out.On && err == nil && string(raw) == version(s.pieces)
	return out
}

// Switch turns speech on or off. On returns at once, and Run goes on with it. Off ends a download
// and keeps what arrived, unless it is to be deleted.
func (s *Store) Switch(ctx context.Context, on, forget bool) error {
	s.mu.Lock()
	s.on, s.failed = on, ""
	if !on && s.cancel != nil {
		s.cancel()
	}
	s.mu.Unlock()
	if on {
		select {
		case s.wake <- struct{}{}:
		default: // It will look anyway.
		}
		return nil
	}
	select {
	case s.busy <- struct{}{}:
		defer func() { <-s.busy }()
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := remove(s.at(OnFile)); err != nil || !forget {
		return err
	}
	for _, p := range s.pieces {
		if err := os.RemoveAll(s.at(p.Name)); err != nil {
			return err
		}
	}
	return s.sweep(nil)
}

func remove(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// sweep removes what is half done, except of the pieces to keep.
func (s *Store) sweep(keep []Piece) error {
	half, err := filepath.Glob(s.at("*" + partEnd))
	if err != nil {
		return err
	}
	unpacked, err := filepath.Glob(s.at("*" + newEnd))
	if err != nil {
		return err
	}
	for _, path := range append(half, unpacked...) {
		wanted := false
		for _, p := range keep {
			wanted = wanted || path == s.at(p.part())
		}
		if wanted {
			continue
		}
		if err := os.RemoveAll(path); err != nil {
			return err
		}
	}
	return nil
}

// Run gets what is missing whenever speech is on, until ctx ends.
func (s *Store) Run(ctx context.Context) {
	for {
		s.once(ctx)
		select {
		case <-s.wake:
		case <-ctx.Done():
			return
		}
	}
}

func (s *Store) once(ctx context.Context) {
	select {
	case s.busy <- struct{}{}:
		defer func() { <-s.busy }()
	case <-ctx.Done():
		return
	}
	s.mu.Lock()
	on := s.on
	ctx, cancel := context.WithCancel(ctx)
	s.cancel = cancel
	s.mu.Unlock()
	defer cancel()
	if !on {
		// Someone may have turned it off in the file, or the station ended too early.
		if err := remove(s.at(OnFile)); err != nil {
			s.log.Write(logs.VoicesFailed, logs.Fields{Doing: "turning speech off", Err: err})
		}
		return
	}
	if s.Progress().Ready {
		return
	}
	began := time.Now()
	loaded, err := s.complement(ctx)
	if ctx.Err() != nil {
		return // Someone turned it off, or the station ends. What arrived stays.
	}
	s.mu.Lock()
	s.failed, s.since = "", time.Now()
	if err != nil {
		s.failed = err.Error()
	}
	s.mu.Unlock()
	if err != nil {
		s.log.Write(logs.VoicesFailed, logs.Fields{Doing: "getting the voices", Err: err})
		return
	}
	s.log.Write(logs.VoicesReady, logs.Fields{Count: loaded, Detail: fmt.Sprintf("count is how many files were downloaded, in %.0f s.", time.Since(began).Seconds())})
}

// complement gets every missing piece and then lets the program begin. It returns how many it got.
func (s *Store) complement(ctx context.Context) (int, error) {
	missing := []Piece{}
	for _, p := range s.pieces {
		if !s.complete(p) {
			missing = append(missing, p)
		}
	}
	if len(missing) > 0 {
		// The program must not read what is about to change.
		if err := remove(s.at(OnFile)); err != nil {
			return 0, disk(err)
		}
	}
	if err := s.sweep(missing); err != nil {
		return 0, disk(err)
	}
	if err := s.room(missing); err != nil {
		return 0, err
	}
	for i, p := range missing {
		if err := s.get(ctx, p); err != nil {
			return i, err
		}
	}
	if err := ctx.Err(); err != nil {
		return len(missing), err
	}
	return len(missing), disk(write(s.at(OnFile), version(s.pieces)))
}

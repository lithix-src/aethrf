package voices

import (
	"archive/tar"
	"compress/bzip2"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	partEnd, newEnd = ".part", ".new"
	// spare is left free beside what is needed.
	spare = 200 << 20
)

// pauses are between tries that brought nothing. One that brought something starts them anew.
var pauses = []time.Duration{2 * time.Second, 5 * time.Second, 15 * time.Second, 30 * time.Second, time.Minute}

// Fetch reads what is behind an address, beginning after so many bytes. resumed says whether it does,
// because some servers begin at the start again.
type Fetch func(ctx context.Context, address string, after int64) (body io.ReadCloser, resumed bool, err error)

var errWrong = errors.New("what arrived is not what was expected, so it was thrown away")

func (p Piece) part() string { return p.Name + "-" + p.SHA256[:12] + partEnd }

// mark also has the files, because another version may need more of the same archive.
func (p Piece) mark() string { return p.SHA256 + " " + strings.Join(p.Files, " ") }

func disk(err error) error {
	if err == nil || errors.Is(err, context.Canceled) {
		return err
	}
	return fmt.Errorf("the voices could not be written to the disk: %w", err)
}

// room checks the space before a long download, not after it.
func (s *Store) room(missing []Piece) error {
	var need, largest int64
	for _, p := range missing {
		need += p.Disk
		largest = max(largest, p.Bytes)
	}
	if need == 0 {
		return nil
	}
	need += largest + spare
	if free, ok := freeBytes(s.dir); ok && free < need {
		return fmt.Errorf("the disk has %d MB free, and the voices need %d MB while they are unpacked", free/1e6, need/1e6)
	}
	return nil
}

// get downloads a piece and unpacks it. A connection that breaks is normal for a file of this size.
func (s *Store) get(ctx context.Context, p Piece) error {
	failures, wrong := 0, false
	for {
		had := size(s.at(p.part()))
		err := s.download(ctx, p)
		if err == nil {
			err = s.unpack(ctx, p)
		}
		switch {
		case err == nil || ctx.Err() != nil:
			return errors.Join(err, ctx.Err())
		case errors.Is(err, errWrong):
			if wrong {
				return fmt.Errorf("the download did not work: %w", err)
			}
			wrong = true
		case size(s.at(p.part())) > had:
			failures = 0
		}
		if failures == len(pauses) {
			return fmt.Errorf("the download did not work: %w", err)
		}
		select {
		case <-time.After(pauses[failures]):
		case <-ctx.Done():
			return ctx.Err()
		}
		failures++
	}
}

func size(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}

func (s *Store) download(ctx context.Context, p Piece) (err error) {
	path := s.at(p.part())
	had := size(path)
	if had == p.Bytes {
		return nil
	}
	if had > p.Bytes {
		had = 0
	}
	body, resumed, err := s.fetch(ctx, p.URL, had)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()
	how := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	if !resumed || had == 0 {
		had, how = 0, os.O_CREATE|os.O_WRONLY|os.O_TRUNC
	}
	f, err := os.OpenFile(path, how, 0o644) //nolint:gosec // The speech program reads it, and it is public.
	if err != nil {
		return disk(err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	n, err := io.Copy(f, io.LimitReader(body, p.Bytes-had))
	if err != nil {
		return err
	}
	if had+n < p.Bytes {
		return errors.New("the connection broke")
	}
	return f.Sync()
}

// unpack checks a piece as a whole before anything of it is used.
func (s *Store) unpack(ctx context.Context, p Piece) (err error) {
	s.setUnpacking(true)
	defer s.setUnpacking(false)
	part, fresh := s.at(p.part()), s.at(p.Name+newEnd)
	f, err := os.Open(part) //nolint:gosec // The name is from the list of pieces.
	if err != nil {
		return disk(err)
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, &until{ctx, f}); err != nil {
		return disk(err)
	}
	if hex.EncodeToString(h.Sum(nil)) != p.SHA256 {
		return errors.Join(errWrong, os.Remove(part))
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return disk(err)
	}
	if err := errors.Join(os.RemoveAll(fresh), os.MkdirAll(fresh, 0o755)); err != nil { //nolint:gosec // As above.
		return disk(err)
	}
	if p.archive() {
		err = extract(&until{ctx, f}, fresh, p)
	} else {
		err = save(filepath.Join(fresh, p.Files[0]), &until{ctx, f}, p.Disk)
	}
	if err != nil {
		return disk(err)
	}
	return disk(errors.Join(
		write(filepath.Join(fresh, done), p.mark()),
		os.RemoveAll(s.at(p.Name)),
		os.Rename(fresh, s.at(p.Name)),
		os.Remove(part),
	))
}

func (s *Store) setUnpacking(yes bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.unpacking = yes
}

// extract takes only the named files. No name of the archive becomes a path.
func extract(r io.Reader, dir string, p Piece) error {
	left := slices.Clone(p.Files)
	for t := tar.NewReader(bzip2.NewReader(r)); len(left) > 0; {
		head, err := t.Next()
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%s has no %s", p.Name, left[0])
		}
		if err != nil {
			return err
		}
		_, name, _ := strings.Cut(strings.TrimPrefix(head.Name, "./"), "/")
		i := slices.Index(left, name)
		if i < 0 || head.Typeflag != tar.TypeReg {
			continue
		}
		if err := save(filepath.Join(dir, left[i]), t, 2*p.Disk); err != nil {
			return err
		}
		left = slices.Delete(left, i, i+1)
	}
	return nil
}

func save(path string, r io.Reader, most int64) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644) //nolint:gosec // As above.
	if err != nil {
		return err
	}
	n, err := io.Copy(f, io.LimitReader(r, most+1))
	if err == nil && n > most {
		err = errors.New("it is larger than expected")
	}
	return errors.Join(err, f.Sync(), f.Close())
}

// write replaces a small file in one step.
func write(path, text string) error {
	if err := save(path+newEnd, strings.NewReader(text), int64(len(text))); err != nil {
		return err
	}
	return os.Rename(path+newEnd, path)
}

// until ends reading when ctx does.
type until struct {
	ctx context.Context
	r   io.Reader
}

func (u *until) Read(b []byte) (int, error) {
	if err := u.ctx.Err(); err != nil {
		return 0, err
	}
	return u.r.Read(b)
}

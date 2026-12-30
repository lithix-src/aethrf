package logs

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"
	"time"
)

const (
	newer     = "log.jsonl"
	older     = "log.1.jsonl"
	crashFile = "crash.txt"
)

// mostBytes is how large each of the two files gets. Tests make it smaller.
var mostBytes int64 = 1 << 20

// disk is where the log is kept. Without a directory it is kept nowhere.
type disk struct {
	dir   string
	file  *os.File
	size  int64
	fails bool
	retry time.Time // Not before.
}

// Open continues the log in dir, which only one process may do at a time. It never fails: a
// station works without a log, and says so in it. An empty dir keeps nothing.
func Open(screen *slog.Logger, dir string, now func() time.Time) *Log {
	l := &Log{screen: screen, now: now, open: map[string]*Entry{}, disk: disk{dir: dir}}
	if dir == "" {
		return l
	}
	l.load()
	crash := lastCrash(filepath.Join(dir, crashFile))
	for _, e := range slices.Backward(l.entries) {
		// Whatever the program had to say about its own end is the newest of these.
		if k := Find(e.Code); k == StationStopped || k == StationFailed || k == Crashed {
			break
		} else if k == StationStarted && crash == "" {
			l.Write(EndedAbruptly, Fields{})
			break
		}
	}
	if crash != "" {
		l.Write(Crashed, Fields{Error: crash})
	}
	return l
}

func (l *Log) load() {
	place := map[int64]int{}
	for _, name := range []string{older, newer} {
		raw, err := os.ReadFile(filepath.Join(l.disk.dir, name))
		if err != nil {
			continue // Writing will say what is wrong.
		}
		lines := bufio.NewScanner(bytes.NewReader(raw))
		lines.Buffer(nil, len(raw)+1)
		for lines.Scan() {
			var e Entry
			// A power cut can leave half a line.
			if json.Unmarshal(lines.Bytes(), &e) != nil || e.ID < 1 || !e.Level.Valid() || !e.Part.Valid() || !code.MatchString(e.Code) || e.Message == "" {
				continue
			}
			// The same entry comes again once it is known how often it was repeated.
			if i, known := place[e.ID]; known {
				l.entries[i] = &e
				continue
			}
			place[e.ID] = len(l.entries)
			l.entries = append(l.entries, &e)
			l.last = max(l.last, e.ID)
		}
	}
	slices.SortStableFunc(l.entries, func(a, b *Entry) int { return int(a.ID - b.ID) })
	if extra := len(l.entries) - mostKept; extra > 0 {
		l.entries = slices.Delete(l.entries, 0, extra)
	}
}

var code = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,62}$`)

// save writes what is not on the disk yet. If that fails it tries again later, with all of it.
func (l *Log) save() {
	if l.disk.dir == "" {
		l.unsaved = nil
		return
	}
	if l.disk.fails && time.Now().Before(l.disk.retry) {
		if extra := len(l.unsaved) - mostKept; extra > 0 {
			l.unsaved = slices.Delete(l.unsaved, 0, extra)
		}
		return
	}
	err := l.disk.write(l.unsaved)
	if err == nil {
		l.unsaved, l.disk.fails = nil, false
		return
	}
	l.disk.close()
	l.disk.retry = time.Now().Add(retryAfter)
	if !l.disk.fails {
		l.disk.fails = true
		l.show(l.append(LogNotKept, Fields{Err: err}.ready(), l.now().UTC().Truncate(time.Millisecond)))
	}
}

func (d *disk) write(all []*Entry) error {
	for _, e := range all {
		line, err := json.Marshal(e)
		if err != nil {
			return err
		}
		if d.file == nil {
			if err := d.begin(); err != nil {
				return err
			}
		}
		if d.size > 0 && d.size+int64(len(line)) >= mostBytes {
			d.close()
			if err := os.Rename(filepath.Join(d.dir, newer), filepath.Join(d.dir, older)); err != nil {
				return err
			}
			if err := d.begin(); err != nil {
				return err
			}
		}
		n, err := d.file.Write(append(line, '\n'))
		d.size += int64(n)
		if err != nil {
			return err
		}
	}
	return nil
}

// begin opens the newer file, and ends a line that a power cut broke off.
func (d *disk) begin() error {
	if err := os.MkdirAll(d.dir, 0o750); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(d.dir, newer), os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o640)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		return errors.Join(err, f.Close())
	}
	d.file, d.size = f, info.Size()
	if last := make([]byte, 1); d.size > 0 {
		if _, err := f.ReadAt(last, d.size-1); err != nil {
			return err
		}
		if last[0] != '\n' {
			n, err := f.WriteString("\n")
			d.size += int64(n)
			return err
		}
	}
	return nil
}

func (d *disk) close() {
	if d.file != nil {
		_ = d.file.Close() // Each line was written when it came.
		d.file = nil
	}
}

// CatchCrash has Go write the reason of a crash to a file in dir, for the next start. It is
// for the whole process.
func CatchCrash(dir string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, crashFile), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
	if err != nil {
		return err
	}
	return errors.Join(debug.SetCrashOutput(f, debug.CrashOptions{}), f.Close())
}

// lastCrash returns the reason of a crash, and the first function of this program in it. It
// empties the file, so that each crash is told once.
func lastCrash(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) == 0 {
		return ""
	}
	if err := os.Truncate(path, 0); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	why, rest, _ := strings.Cut(string(raw), "\n")
	for line := range strings.Lines(rest) {
		if _, at, ours := strings.Cut(line, "github.com/lithix-src/aetherrf/"); ours && !strings.HasPrefix(line, "\t") {
			if end := strings.LastIndex(at, "("); end > 0 {
				at = at[:end]
			}
			return why + " in " + strings.TrimSpace(at)
		}
	}
	return why
}

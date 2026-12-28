package update

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A stand-in for Docker. Files in its folder say what exists: the version of the station's container and
// of the image that was just built, whether records exist, and what fails.
const docker = `#!/bin/sh
cd "$(dirname "$0")" || exit 1
echo "$*" >> log
case "$*" in
"compose ps --all --quiet station") [ ! -e container ] || echo c1 ;;
"compose ps --quiet --status running station") [ ! -e running ] || echo c1 ;;
"volume inspect aetherrf_journal") [ -e records ] ;;
"inspect "*c1) cat container ;;
"image inspect "*aetherrf:local) cat image ;;
"compose create "*) echo v2 > container ;;
"compose cp station:/var/lib/aetherrf/. "*) # Without the dot it would go one folder deeper.
	mkdir -p "$OLDPWD/$4/live" && cp records "$OLDPWD/$4/live/journal.db" && [ ! -e copy-fails ] ;;
esac
`

type station struct {
	t            *testing.T
	folder, fake string
}

func newStation(t *testing.T, files ...string) station {
	s := station{t, t.TempDir(), t.TempDir()}
	write(t, filepath.Join(s.fake, "docker"), docker)
	write(t, filepath.Join(s.fake, "log"), "")
	write(t, filepath.Join(s.fake, "image"), "v2\n")
	for _, f := range files {
		name, text, _ := strings.Cut(f, "=")
		write(t, filepath.Join(s.fake, name), text+"\n")
	}
	return s
}

func (s station) backUp() (out, log string, ok bool) {
	cmd := exec.Command("sh", script("back-up.sh"))
	cmd.Dir = s.folder
	cmd.Env = append(os.Environ(), "PATH="+s.fake+":"+os.Getenv("PATH"))
	raw, err := cmd.CombinedOutput()
	return string(raw), read(s.t, filepath.Join(s.fake, "log")), err == nil
}

func (s station) copies() []string {
	found, _ := filepath.Glob(filepath.Join(s.folder, "backups", "*"))
	return found
}

func TestRecordsAreCopiedBeforeAnotherVersionStarts(t *testing.T) {
	s := newStation(t, "container=v1", "running", "records=evidence")
	out, log, ok := s.backUp()
	copies := s.copies()
	if !ok || len(copies) != 1 || read(t, filepath.Join(copies[0], "live/journal.db")) != "evidence\n" {
		t.Fatalf("copies %v: %s", copies, out)
	}
	if info, err := os.Stat(copies[0]); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("others can read the logins in it: %v, %v", info.Mode(), err)
	}
	if !strings.Contains(out, filepath.Base(copies[0])) {
		t.Errorf("does not say where: %s", out)
	}
	stop, copied := strings.Index(log, "compose stop station"), strings.Index(log, "compose cp")
	if stop < 0 || copied < stop {
		t.Errorf("copied while the station was writing:\n%s", log)
	}
}

// The same program cannot change how records are stored. One built from changed files may be another.
func TestTheSameVersionNeedsNoCopy(t *testing.T) {
	for version, wanted := range map[string]int{"v2": 0, "dev": 1, "v2-dirty": 1} {
		s := newStation(t, "container="+version, "image="+version, "running", "records=evidence")
		out, log, ok := s.backUp()
		if !ok || len(s.copies()) != wanted || strings.Contains(log, "compose stop") != (wanted == 1) {
			t.Errorf("%s: %d copies, wanted %d: %s%s", version, len(s.copies()), wanted, out, log)
		}
	}
}

func TestAFailedCopyStartsTheOldStationAgain(t *testing.T) {
	s := newStation(t, "container=v1", "running", "records=evidence", "copy-fails")
	out, log, ok := s.backUp()
	if ok || !strings.Contains(log, "compose start station") || len(s.copies()) != 0 {
		t.Errorf("ended with %v, copies %v: %s%s", ok, s.copies(), out, log)
	}
}

// After "task down" there are records and no container to copy them from.
func TestRecordsOfARemovedStationAreCopiedToo(t *testing.T) {
	s := newStation(t, "records=evidence")
	out, log, ok := s.backUp()
	if !ok || len(s.copies()) != 1 || strings.Contains(log, "compose start") {
		t.Errorf("copies %v: %s%s", s.copies(), out, log)
	}
}

func TestAFirstStartHasNothingToCopy(t *testing.T) {
	s := newStation(t)
	out, log, ok := s.backUp()
	if !ok || len(s.copies()) != 0 || strings.Contains(log, "compose c") {
		t.Errorf("copies %v: %s%s", s.copies(), out, log)
	}
}

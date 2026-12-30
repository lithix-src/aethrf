package update

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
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

// backUp runs it for an owner who wants copies.
func (s station) backUp() (out, log string, ok bool) {
	s.t.Helper()
	write(s.t, filepath.Join(s.folder, ".env"), "AETHERRF_COPY_RECORDS=true\n")
	return s.run("back-up.sh")
}

func (s station) run(name string) (out, log string, ok bool) {
	s.t.Helper()
	cmd := exec.Command("sh", script(name))
	cmd.Dir = s.folder
	cmd.Env = append(os.Environ(), "PATH="+s.fake+":"+os.Getenv("PATH"))
	raw, err := cmd.CombinedOutput()
	return string(raw), read(s.t, filepath.Join(s.fake, "log")), err == nil
}

func (s station) copies() []string {
	found, _ := filepath.Glob(filepath.Join(s.folder, "backups", "*"))
	return found
}

// Copies take space and time, so nobody gets one without asking. What that means is said, once it matters.
func TestNothingIsCopiedUnlessItIsAskedFor(t *testing.T) {
	const says = "AETHERRF_COPY_RECORDS=true"
	for _, c := range []struct {
		env, container string
		wants          bool
	}{
		{"", "container=v1", true},
		{"# AETHERRF_COPY_RECORDS=true\n", "container=v1", true},
		{"AETHERRF_COPY_RECORDS=true\nAETHERRF_COPY_RECORDS=false\n", "container=v1", true},
		{"", "container=v2", false},
	} {
		s := newStation(t, c.container, "running", "records=evidence")
		write(t, filepath.Join(s.folder, ".env"), c.env)
		out, log, ok := s.run("back-up.sh")
		if !ok || len(s.copies()) != 0 || strings.Contains(log, "compose stop") || strings.Contains(out, says) != c.wants {
			t.Errorf("%+v: ended with %v, copies %v: %s%s", c, ok, s.copies(), out, log)
		}
		if _, err := os.Stat(filepath.Join(s.folder, "backups")); err == nil {
			t.Errorf("%+v: made the folder for copies", c)
		}
	}
	s := newStation(t, "records=evidence") // After "task down".
	if out, log, ok := s.run("back-up.sh"); !ok || len(s.copies()) != 0 || strings.Contains(log, "compose create") {
		t.Errorf("a removed station: %s%s", out, log)
	}
}

func TestOneUpdateCanAskForACopy(t *testing.T) {
	t.Setenv("AETHERRF_COPY_RECORDS", "true")
	s := newStation(t, "container=v1", "running", "records=evidence")
	if out, _, ok := s.run("back-up.sh"); !ok || len(s.copies()) != 1 {
		t.Errorf("copies %v: %s", s.copies(), out)
	}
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

// The example settings would replace those in force, and so how long records are kept.
func TestAStationWithoutItsSettingsIsNotReplaced(t *testing.T) {
	const names, own = "AETHERRF_CONFIG_FILE=config/attic.yaml\n", "config/attic.yaml"
	for _, c := range []struct {
		name   string
		exists []string
		files  map[string]string
		ok     bool
		says   string
	}{
		{"first start", nil, nil, true, ""},
		{"all there", []string{"container=v1"}, map[string]string{".env": names, own: "x"}, true, ""},
		{"runs on the example", []string{"container=v1"}, map[string]string{".env": "# nothing\n"}, true, ""},
		{"no .env", []string{"container=v1"}, map[string]string{own: "x"}, false, ".env"},
		{"no settings", []string{"container=v1"}, map[string]string{".env": names}, false, own},
		{"only records", []string{"records=evidence"}, nil, false, ".env"},
	} {
		s := newStation(t, c.exists...)
		for name, text := range c.files {
			write(t, filepath.Join(s.folder, name), text)
		}
		out, _, ok := s.run("settings.sh")
		if ok != c.ok || !strings.Contains(out, c.says) {
			t.Errorf("%s: ended with %v: %s", c.name, ok, out)
		}
	}
}

// Nothing that can fail for want of the internet may come while the station is stopped.
func TestNothingIsBuiltWhileTheStationIsStopped(t *testing.T) {
	text := read(t, filepath.Join(testkit.Root(), "taskfiles", "station.yml"))
	_, text, _ = strings.Cut(text, "\n  renew:\n")
	text, _, _ = strings.Cut(text, "\n\n")
	at := -1
	for _, step := range []string{"settings.sh", ":config:init", ":image:build", "back-up.sh", "docker compose up -d --no-build", ":image:clean"} {
		next := strings.Index(text, step)
		if next < at || next < 0 {
			t.Errorf("%s comes too early or not at all in\n%s", step, text)
		}
		at = next
	}
	if _, after, _ := strings.Cut(text, "back-up.sh"); strings.Contains(after, "build\n") || strings.Contains(after, "task: up") {
		t.Errorf("builds after the station was stopped:\n%s", after)
	}
}

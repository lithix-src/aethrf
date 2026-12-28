package logs

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func opened(t *testing.T, dir string) (*Log, *bytes.Buffer) {
	t.Helper()
	var screen bytes.Buffer
	return Open(slog.New(slog.NewTextHandler(&screen, nil)), dir, time.Now), &screen
}

func TestCleanTakesOutWhatNobodyMayRead(t *testing.T) {
	for in, want := range map[string]string{
		"login rfc_abcdefghij234567 ended":                           "login [secret] ended",
		"Authorization: Bearer abc.def-1":                            "Authorization: [secret]",
		`{"api_key": "x", "token":"abc"}`:                            `{"api_key": "x", "token":"[secret]"}`,
		"used sk-1234567890abcdef":                                   "used [secret]",
		`Post "http://u:p@model.lan:1/v1/chat?key=a#b": refused`:     `Post "http://model.lan:1/v1/chat": refused`,
		"open /home/erik/station.yaml: denied":                       "open /home/[name]/station.yaml: denied",
		"HackRF 0000000000000000a06063c82a1234ff":                    "HackRF [number]",
		"at 47.60621, -122.33207 today":                              "at [place] today",
		"98.500, 99.100 MHz and 1090 MHz":                            "98.500, 99.100 MHz and 1090 MHz",
		"one\ntime=2026 level=ERROR\ttwo":                            "one time=2026 level=ERROR two",
		"job_abcdefghijklmnopqrstuvwxyz of fm_baseline took 4.51234": "job_abcdefghijklmnopqrstuvwxyz of fm_baseline took 4.51234",
	} {
		if got := Clean(in); got != want {
			t.Errorf("%q\n got %q\nwant %q", in, got, want)
		}
	}
	if got := []rune(Clean(strings.Repeat("ö", 2000))); len(got) != mostText+1 {
		t.Errorf("%d characters are left", len(got))
	}
}

func TestAShortSerialIsTakenOut(t *testing.T) {
	for in, want := range map[string]string{
		"RTL-SDR 7 was not found.":        "RTL-SDR [number] was not found.",
		"7, 7 and 17, 7th, fm_7 and 70 7": "[number], [number] and 17, 7th, fm_7 and 70 [number]",
	} {
		if f := (Fields{Detail: in, Serials: []string{"", "7"}}).ready(); f.Detail != want || f.Serials != nil {
			t.Errorf("%q\n got %q\nwant %q", in, f.Detail, want)
		}
	}
}

func TestEveryKindIsComplete(t *testing.T) {
	for name, k := range kinds {
		if !code.MatchString(name) || !k.Part.Valid() || !k.Level.Valid() || k.Message == "" {
			t.Errorf("%+v", k)
		}
		if problem := k.Level.AtLeast(Warn); problem != (k.Means != "" && k.Advice != "") {
			t.Errorf("%s: a problem says what it means and what to do, and nothing else does", name)
		}
		if k.OverBy != "" && Find(k.OverBy) == nil {
			t.Errorf("%s is over by %s, which does not exist", name, k.OverBy)
		}
	}
}

func TestTheFilesStaySmallAndKeepTheNewest(t *testing.T) {
	defer func(n int64) { mostBytes = n }(mostBytes)
	mostBytes = 5000
	dir := t.TempDir()
	l, _ := opened(t, dir)
	for i := range 200 {
		l.Write(JobFailed, Fields{JobID: fmt.Sprint("job_", i)})
	}
	l.Close()
	for _, name := range []string{newer, older} {
		if info, err := os.Stat(filepath.Join(dir, name)); err != nil || info.Size() > mostBytes {
			t.Errorf("%s: %v %v", name, info, err)
		}
	}
	l, _ = opened(t, dir)
	all := l.Read(Query{})
	if len(all) < 20 || all[0].Fields.JobID != "job_199" || all[0].ID != 200 {
		t.Fatalf("%d entries, the newest is %+v", len(all), all[0])
	}
	l.Write(JobFailed, Fields{})
	if got := l.Read(Query{})[0].ID; got != 201 {
		t.Errorf("the next entry is %d", got)
	}
}

func TestHalfALineHarmsNoOther(t *testing.T) {
	dir := t.TempDir()
	l, _ := opened(t, dir)
	l.Write(JobFailed, Fields{JobID: "one"})
	l.Close()
	f, err := os.OpenFile(filepath.Join(dir, newer), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(`{"id":2,"at":"20`); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	for want := 2; want <= 3; want++ {
		l, _ = opened(t, dir)
		l.Write(JobFailed, Fields{JobID: fmt.Sprint(want)})
		l.Close()
		if got := len(l.Read(Query{})); got != want {
			t.Errorf("%d entries, want %d", got, want)
		}
	}
}

func TestRepetitionsAreCountedAndKept(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dir := t.TempDir()
		l, screen := opened(t, dir)
		for range 5 {
			l.Write(LoginRefused, Fields{Reason: "not_valid"})
			time.Sleep(time.Second)
		}
		l.Write(LoginRefused, Fields{Reason: "no_login"})
		time.Sleep(joinWithin)
		l.Write(LoginRefused, Fields{Reason: "not_valid"})
		l.Close()
		if n := strings.Count(screen.String(), "reason=not_valid"); n != 3 || !strings.Contains(screen.String(), "repeated=4") {
			t.Errorf("the screen shows\n%s", screen)
		}
		l, _ = opened(t, dir)
		if p := Problems(l.Read(Query{})); len(p) != 1 || p[0].Times != 7 {
			t.Errorf("%+v", p)
		}
	})
}

func TestADiskThatWorksAgainGetsEverything(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dir := t.TempDir()
		inTheWay := filepath.Join(dir, newer)
		if err := os.Mkdir(inTheWay, 0o750); err != nil {
			t.Fatal(err)
		}
		l, _ := opened(t, dir)
		l.Write(JobFailed, Fields{JobID: "one"})
		if _, onDisk := l.Kept(); onDisk {
			t.Error("it says that it is on the disk")
		}
		if err := os.Remove(inTheWay); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * retryAfter)
		l.Write(JobFailed, Fields{JobID: "two"})
		if _, onDisk := l.Kept(); !onDisk {
			t.Error("it says that it is not on the disk")
		}
		l.Close()
		l, _ = opened(t, dir)
		if got := l.Read(Query{}); len(got) != 3 || got[1].Code != "log_not_kept" {
			t.Errorf("%+v", got)
		}
	})
}

func TestManyWritersAndNone(t *testing.T) {
	var none *Log
	none.Write(JobFailed, Fields{})
	none.Close()
	if len(none.Read(Query{})) != 0 {
		t.Error("nothing has entries")
	}
	l, _ := opened(t, t.TempDir())
	var all sync.WaitGroup
	for i := range 8 {
		all.Go(func() {
			for n := range 50 {
				l.Write(ToolFailed, Fields{Tool: fmt.Sprint(i, "-", n), Err: errors.New("x")})
				l.Read(Query{Level: Error})
			}
		})
	}
	all.Wait()
	if got := l.Read(Query{}); len(got) != 400 || got[0].ID != 400 {
		t.Errorf("%d entries", len(got))
	}
}

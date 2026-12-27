package devices

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// press sends lines through a decoder into a discovery.
func press(d *Discovery, lines ...[]byte) {
	at := start
	dec := New(func() time.Time { return at }, nil, d.Hear)
	for _, l := range lines {
		dec.Line(l)
	}
	dec.Decoded()
}

func state(d *Discovery) string { s, n := d.State(); return fmt.Sprint(s, " ", n) }

func TestARemoteIsFoundAfterThreePresses(t *testing.T) {
	d := &Discovery{}
	press(d, line(1, generic), line(1.06, generic), line(1.12, generic)) // One press, held.
	if s := state(d); s != "listening 1" {
		t.Error(s)
	}
	press(d, line(4, generic))
	if _, ok := d.Candidate(); ok {
		t.Error("two presses were enough")
	}
	press(d, line(8, generic), line(9, `"model" : "Secplus-v2", "id" : 70654321, "rolling" : "1"`))
	c, ok := d.Candidate()
	if !ok || state(d) != "found 3" || c.Device.Model != "Generic-Remote" || len(c.Secret.Code) != 3 || !strings.Contains(c.Secret.Key, "50691") {
		t.Errorf("%s %+v, %d parts", state(d), c, len(c.Secret.Code))
	}
	leaks(t, c)
}

func TestSlowPressesDoNotCount(t *testing.T) {
	d := &Discovery{}
	press(d, line(0, generic), line(15, generic), line(30, generic), line(45, generic))
	if s := state(d); s != "listening 2" {
		t.Error(s)
	}
	d.End()
	if s := state(d); s != "nothing 2" {
		t.Error(s)
	}
}

// Another button is another code, so the owner is asked for the same one each time.
func TestDifferentButtonsDoNotAddUp(t *testing.T) {
	d := &Discovery{}
	press(d, line(0, generic), line(3, strings.Replace(generic, "12", "3", 1)), line(6, generic))
	if s := state(d); s != "listening 2" {
		t.Error(s)
	}
}

func TestTwoRemotesAtOnceAreAmbiguous(t *testing.T) {
	d := &Discovery{}
	press(d, line(0, generic), line(1, secplus), line(3, generic), line(4, secplus), line(6, generic))
	if s := state(d); s != "several 3" {
		t.Error(s)
	}
	if _, ok := d.Candidate(); ok {
		t.Error("it chose one")
	}
}

func TestAChangingCodeIsRecognizedAndNotKept(t *testing.T) {
	d := &Discovery{}
	for n := range 3 {
		press(d, line(float64(3*n), strings.Replace(secplus, "240124016", fmt.Sprint(240124016+n), 1)))
	}
	c, ok := d.Candidate()
	if !ok || c.Secret.Key == "" || len(c.Secret.Code) != 0 || c.Device.CodeType != "rolling" {
		t.Errorf("%+v, %d parts", c, len(c.Secret.Code))
	}
}

// Of a remote that nobody knows, only what stayed the same is taken for its code.
func TestAnUnknownRemoteCanBeFound(t *testing.T) {
	d := &Discovery{}
	for n := range 3 {
		press(d, line(float64(3*n), fmt.Sprintf(`"model" : "Akhan-100F14", "id" : 455627, "data" : "0x1 (Lock)", "changes" : %d`, n)))
	}
	if c, ok := d.Candidate(); !ok || len(c.Secret.Code) != 2 {
		t.Errorf("%v %+v, %d parts", ok, c, len(c.Secret.Code))
	}
}

func TestARemoteWithoutANumberCannotBeRegistered(t *testing.T) {
	d := &Discovery{}
	const lamp = `"model" : "Silvercrest-Remote", "button" : 1`
	press(d, line(0, lamp), line(3, lamp), line(6, lamp))
	if s := state(d); s != "no_code 3" {
		t.Error(s)
	}
}

// A sensor that nobody pressed is never offered.
func TestSensorsAreNotOffered(t *testing.T) {
	d := &Discovery{}
	press(d, line(0, acurite), line(3, acurite), line(6, acurite))
	if s := state(d); s != "listening 0" {
		t.Error(s)
	}
}

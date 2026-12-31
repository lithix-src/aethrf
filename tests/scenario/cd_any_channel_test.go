package scenario

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type detected struct {
	By, Name, State, Basis string
	ReceiverID             string     `json:"receiver_id"`
	SourceID               string     `json:"source_id"`
	FoundAt                *time.Time `json:"found_at"`
}

type anyChannel struct {
	Kinds []struct {
		Type, Summary string
		PlayedBy      []struct{ Name string } `json:"played_by"`
		Channels      []struct {
			Hz         int64 `json:"frequency_hz"`
			State      string
			Kept       bool
			DetectedBy []detected `json:"detected_by"`
		}
		More int
	}
	Asked *struct {
		Q, Action, Detail, Title, Type string
		ReadAs                         string `json:"read_as"`
		Possible                       bool
		Hz                             int64 `json:"frequency_hz"`
		Program                        int
		ProfileID                      string `json:"profile_id"`
		Channel                        *struct{ State, Name string }
	}
}

func asking(w *testkit.World, q string) anyChannel {
	return testkit.Get[anyChannel](w, "/v1/channels?q="+url.QueryEscape(q), nil)
}

// whoSaid tells who said what about a channel of a list, in short.
func (l anyChannel) whoSaid(kind int, hz int64) string {
	for _, c := range l.Kinds[kind].Channels {
		if c.Hz != hz {
			continue
		}
		out := []string{c.State}
		for _, d := range c.DetectedBy {
			out = append(out, d.Name+" "+d.State+" "+d.Basis)
		}
		return strings.Join(out, ", ")
	}
	return "not in the list"
}

// CD. Any channel can be asked for in words, also one that no list has, and what cannot be played says why.
func TestCD_AnythingCanBeAskedFor(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.Radio("listen"))
		a := &air{tv: []int{25}}
		a.over(w)
		w.Start()
		defer w.Stop()
		w.Owner().Submit("watch-0001", watch(539_000_000, 12, 0)) // It learns that this is 9.1 MADE-UP.
		w.Sleep(20 * time.Second)
		calls, jobs := len(w.Rx.Calls()), len(w.Events("job.queued"))
		for _, one := range []struct {
			q, as, action, title string
			hz                   int64
			possible             bool
			detail               string
		}{
			{"25", "channel", "watch", "Channel 25", 539_000_000, true, ""},
			{" Channel 7 ", "channel", "watch", "Channel 7", 177_000_000, true, ""},
			{"tv 36", "channel", "watch", "Channel 36", 605_000_000, true, ""},
			{"539 MHz", "frequency", "watch", "Channel 25", 539_000_000, true, ""},
			{"9.1", "television_number", "watch", "Channel 25", 539_000_000, true, "9.1"},
			{"9-1", "television_number", "watch", "Channel 25", 539_000_000, true, "9.1"},
			{"made-up", "name", "watch", "Channel 25", 539_000_000, true, ""},
			{"98.5", "frequency", "listen", "98.5 MHz", 98_500_000, true, ""},
			{"FM 98,5", "frequency", "listen", "98.5 MHz", 98_500_000, true, ""},
			{"98.46 mhz", "frequency", "listen", "98.5 MHz", 98_500_000, true, "98.5"},
			{"98500000", "frequency", "listen", "98.5 MHz", 98_500_000, true, ""},
			{"162.55", "frequency", "listen", "162.55 MHz", 162_550_000, true, ""},
			{"162550 kHz", "frequency", "listen", "162.55 MHz", 162_550_000, true, ""},
			{"channel 40", "channel", "", "", 0, false, "2 to 36"},
			{"40", "channel", "", "", 0, false, "2 to 36"},
			{"5.1", "television_number", "", "", 0, false, "on the air"},
			{"121.5", "frequency", "", "121.5 MHz", 121_500_000, false, "never plays"},
			{"1090", "frequency", "", "1090 MHz", 1_090_000_000, false, ""},
			{"7 GHz", "frequency", "", "7000 MHz", 7_000_000_000, false, "6000"},
			{"jazz", "unclear", "", "", 0, false, "162.55"},
			{"98.5.1", "unclear", "", "", 0, false, ""},
		} {
			got := asking(w, one.q).Asked
			if got == nil || got.ReadAs != one.as || got.Action != one.action || got.Title != one.title || got.Hz != one.hz || got.Possible != one.possible || !strings.Contains(got.Detail, one.detail) || got.Detail == "" {
				t.Errorf("%q: %+v", one.q, got)
				continue
			}
			if one.possible && got.ProfileID == "" {
				t.Errorf("%q names no recipe", one.q)
			}
		}
		if got := asking(w, "25").Asked; got.Channel == nil || got.Channel.State != "here" {
			t.Errorf("a known channel: %+v", got)
		}
		if got := asking(w, "26").Asked; got.Channel != nil {
			t.Errorf("nobody knows 26, and yet %+v", got.Channel)
		}
		if got := asking(w, "9.1").Asked; got.Program == 0 {
			t.Errorf("9.1 has no program: %+v", got)
		}
		if l := testkit.Get[anyChannel](w, "/v1/channels", nil); l.Asked != nil {
			t.Errorf("nobody asked: %+v", l.Asked)
		}
		if len(w.Rx.Calls()) != calls || len(w.Events("job.queued")) != jobs {
			t.Error("asking used the receiver")
		}
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/channels?q=", "", nil)
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/channels?q="+strings.Repeat("x", 61), "", nil)

		// What it says can be done as it is.
		got := asking(w, "26").Asked
		j := w.Owner().Submit("watch-0002", testkit.Scan{ProfileID: got.ProfileID, StartWithin: 60, Tune: &profile.Tune{FrequencyHz: got.Hz}})
		w.Sleep(time.Minute)
		if j = w.Owner().Job(j.ID); j.State != "succeeded" {
			t.Errorf("a channel that no list has: %+v", j)
		}
	})
}

// A station whose radio is too slow for television says so, and does not say that nothing is there.
func TestCD_WhatNoRadioCanPlay(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Start()
		defer w.Stop()
		l := asking(w, "25")
		if l.Asked.Possible || l.Asked.Action != "watch" || !strings.Contains(l.Asked.Detail, "No radio of this station") || len(l.Kinds[0].PlayedBy) != 0 {
			t.Errorf("%+v", l.Asked)
		}
		if l = asking(w, "98.5"); !l.Asked.Possible || len(l.Kinds[1].PlayedBy) != 1 {
			t.Errorf("%+v", l.Asked)
		}
	})
}

// CD. What a phone or its owner found is in the list with its name, and is not said to arrive at the station.
func TestCD_WhoDetectedIt(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Cfg.Duties = []config.Duty{}
		a := &air{tv: []int{25, 33}, lines: []int64{98_500_000}}
		a.over(w)
		w.Start()
		defer w.Stop()
		phone := phoneOf(w, "phone")
		join(phone, "whisper", "Whisper")
		sends(phone, "whisper", report(w, spot(51.48, 0), signalAt(539_000_000, "found"), signalAt(94_900_000, "found"), signalAt(162_550_000, "nothing"), towers, signalAt(121_500_000, "found")))
		l := testkit.Get[anyChannel](w, "/v1/channels", nil)
		if got := l.whoSaid(0, 539_000_000); got != "not_checked, This station not_looked , Whisper found person" {
			t.Errorf("before the station looked: %q", got)
		}
		if !strings.HasPrefix(l.Kinds[1].Summary, "Nobody has looked") || !strings.Contains(l.Kinds[1].Summary, "Another source found 1 more") {
			t.Errorf("summary %q", l.Kinds[1].Summary)
		}
		scanOnce(w, 1, "find-television-uhf")
		scanOnce(w, 2, "find-fm-radio")
		w.Sleep(time.Minute)
		sends(phone, "whisper", report(w, spot(51.49, 0), signalAt(587_000_000, "nothing"), signalAt(98_520_000, "not_looked"))) // It moved.
		l = testkit.Get[anyChannel](w, "/v1/channels", nil)
		for _, one := range []struct {
			kind int
			hz   int64
			want string
		}{
			{0, 539_000_000, "here, This station found measured, Whisper found person"},
			{0, 587_000_000, "here, This station found measured, Whisper nothing person"},
			{1, 98_500_000, "here, This station found measured, Whisper not_looked person"},
			{1, 94_900_000, "gone, This station nothing measured, Whisper found person"},
			{2, 162_550_000, "not in the list"}, // It does not come in there, and nobody else knows it.
		} {
			if got := l.whoSaid(one.kind, one.hz); got != one.want {
				t.Errorf("%d: %q, want %q", one.hz, got, one.want)
			}
		}
		if c := asking(w, "94.9").Asked; c.Channel == nil || !c.Possible {
			t.Errorf("what only the phone found can be tried here: %+v", c)
		}
		// Nothing that it said became a signal of the station, and no place is in the list.
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		_, body := reader.Call("GET", "/v1/channels", "", nil)
		for _, no := range []string{"latitude", "51.4", "cellular", "121500000"} {
			if strings.Contains(string(body), no) {
				t.Errorf("the list has %s", no)
			}
		}
		// The newest word of a source counts, wherever it was.
		w.Sleep(time.Minute)
		sends(phone, "whisper", report(w, spot(51.5, 0), signalAt(94_900_000, "nothing")))
		if got := testkit.Get[anyChannel](w, "/v1/channels", nil).whoSaid(1, 94_900_000); got != "not in the list" {
			t.Errorf("it does not come in any more, and %q", got)
		}
		agent := w.Agent(w.Enroll("scout", "standalone", []string{"observe"}, nil).Secret)
		got := testkit.Use[anyChannel](agent, "aetherrf_list_channels", map[string]any{"q": "25"})
		if got.whoSaid(0, 539_000_000) != "here, This station found measured, Whisper found person" || got.Asked == nil || got.Asked.Title != "Channel 25" {
			t.Errorf("the tool: %+v", got)
		}
		testkit.Want[struct{}](phone, 204, "DELETE", sourcePath+"whisper", "", nil)
		if got := testkit.Get[anyChannel](w, "/v1/channels", nil).whoSaid(0, 539_000_000); got != "here, This station found measured" {
			t.Errorf("after the phone left: %q", got)
		}
	})
}

package scenario

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type channelList struct {
	AsOf  time.Time `json:"as_of"`
	Kinds []struct {
		Type, Title, Summary string
		CanPlay              bool       `json:"can_play"`
		LookedAt             *time.Time `json:"looked_at"`
		Every                float64    `json:"looks_every_seconds"`
		LookWith             []string   `json:"look_with"`
		Channels             []oneChannel
		More                 int
		Unreadable           []oneChannel
	}
}

type oneChannel struct {
	Hz             int64 `json:"frequency_hz"`
	Channel        int
	Title, Name    string
	Kept, Received bool
	State          string
	ObservationID  string `json:"observation_id"`
	SentName       string `json:"sent_name"`
	Programs       []struct {
		Number        int
		Channel, Name string
	}
}

// said is what a list offers, in short.
func (l channelList) said(kind int) string {
	out := []string{}
	for _, c := range l.Kinds[kind].Channels {
		out = append(out, strings.TrimPrefix(c.Title, "Channel ")+" "+c.State)
	}
	return strings.Join(out, ", ")
}

// air is what is there: television channels, which are blocks, and lines.
type air struct {
	tv    []int
	lines []int64
}

func (a *air) over(w *testkit.World) {
	w.Rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
		return a.observe(ctx, w, req)
	})
}

func (a *air) observe(ctx context.Context, w *testkit.World, req receiver.Request) (evidence.Evidence, error) {
	e, err := w.Rx.Healthy(ctx, req)
	s := req.Profile.Sweep
	if err != nil || s == nil {
		return e, err
	}
	e.Spectrum = testkit.Band(s.StartHz, float64(s.BinWidthHz), int((s.StopHz-s.StartHz)/s.BinWidthHz), a.lines...)
	for i := range e.Spectrum.Data {
		hz := s.StartHz + int64(i)*s.BinWidthHz
		for n, number := range a.tv {
			if c, _ := bands.TelevisionChannel(number); max(hz-c.MiddleHz, c.MiddleHz-hz) < 2_700_000 {
				e.Spectrum.Data[i] = byte(50 - n) // The first is the strongest.
			}
		}
	}
	return e, nil
}

func channelsNow(w *testkit.World, query string) channelList {
	return testkit.Get[channelList](w, "/v1/channels"+query, nil)
}

func scanOnce(w *testkit.World, n int, profile string) {
	w.T.Helper()
	j := w.Owner().Submit(fmt.Sprintf("look-%05d", n), testkit.Scan{ProfileID: profile, StartWithin: 60})
	w.Sleep(30 * time.Second)
	if j = w.Owner().Job(j.ID); j.State != "succeeded" {
		w.T.Fatalf("scan %s: %+v", profile, j)
	}
}

// BP. What arrives is oneChannel, what one scan missed stays, and what three missed goes. Another
// antenna starts afresh.
func TestBP_TheListFollowsWhatArrives(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		a := &air{tv: []int{25, 33}, lines: []int64{485_000_000}} // The line is in channel 16.
		a.over(w)
		w.Start()
		defer w.Stop()
		const tv = "?type=tv_broadcast"
		l := channelsNow(w, "")
		if len(l.Kinds) != 3 || l.Kinds[0].LookedAt != nil || l.said(0) != "" || !strings.HasPrefix(l.Kinds[0].Summary, "Nobody has looked") || !l.Kinds[0].CanPlay || l.Kinds[1].CanPlay != true && !w.Rx.Deaf {
			t.Errorf("before the first scan: %+v", l)
		}
		calls := len(w.Rx.Calls())
		channelsNow(w, "")
		if n := len(w.Rx.Calls()); n != calls {
			t.Errorf("reading the list used the receiver")
		}
		step := func(n int, want string, on ...int) {
			t.Helper()
			a.tv = on
			scanOnce(w, n, "find-television-uhf")
			if l = channelsNow(w, tv); l.said(0) != want || l.Kinds[0].LookedAt == nil {
				t.Errorf("scan %d: %q, want %q (%+v)", n, l.said(0), want, l)
			}
		}
		step(1, "25 here, 33 here", 25, 33)
		step(2, "25 here, 33 missed", 25)
		step(3, "27 here, 25 here, 33 missed", 27, 25)
		scanOnce(w, 10, "reception-check") // Too coarse to say that something is gone.
		scanOnce(w, 11, "find-television-low")
		step(4, "27 here, 25 here", 27, 25)
		step(5, "33 here, 27 missed, 25 missed", 33)

		// It moved, or got another antenna.
		w.Sleep(time.Minute)
		testkit.Want[struct{}](w.Owner(), 200, "PUT", "/v1/admin/antenna", "", map[string]any{"name": "Roof", "kind": "other"})
		if l = channelsNow(w, tv); l.said(0) != "" || l.Kinds[0].LookedAt != nil {
			t.Errorf("with another antenna: %+v", l)
		}
		step(6, "31 here", 31)
		w.Sleep(25 * time.Hour)
		if l = channelsNow(w, tv); l.said(0) != "31 old" || !strings.Contains(l.Kinds[0].Summary, "may be gone") {
			t.Errorf("a day later: %+v", l)
		}
	})
}

// A channel that was watched comes first and has its name. One that is there and cannot be read is
// named apart, until some hours have passed.
func TestBP_WhatWasWatchedCounts(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		a := &air{tv: []int{26, 33, 25}} // Even numbers cannot be read.
		a.over(w)
		w.Start()
		defer w.Stop()
		scanOnce(w, 1, "find-television-uhf")
		if l := channelsNow(w, ""); l.said(0) != "26 here, 33 here, 25 here" {
			t.Fatalf("got %q", l.said(0))
		}
		for i, hz := range []int64{539_000_000, 545_000_000, 497_000_000} { // 25, 26, and 18, where nothing is.
			w.Owner().Submit(fmt.Sprintf("watch-%04d", i), watch(hz, 12, 0))
			w.Sleep(20 * time.Second)
		}
		l := channelsNow(w, "")
		if l.said(0) != "25 here, 33 here" || l.Kinds[0].Channels[0].Name != "9.1 MADE-UP" || !l.Kinds[0].Channels[0].Received {
			t.Errorf("got %+v", l.Kinds[0])
		}
		if p := l.Kinds[0].Channels[0].Programs; len(p) < 2 || p[0].Number == 0 || p[0].Channel != "9.1" || p[0].Name != "MADE-UP" || l.Kinds[0].Channels[1].Programs != nil {
			t.Errorf("programs %+v", p)
		}
		testkit.Want[struct{}](w.Owner(), 204, "PUT", "/v1/admin/channels/539000000", "", map[string]any{"name": "Evening news"})
		if c := channelsNow(w, "").Kinds[0].Channels[0]; c.Name != "Evening news" || c.SentName != "9.1 MADE-UP" {
			t.Errorf("named %+v", c)
		}
		testkit.Want[struct{}](w.Owner(), 204, "DELETE", "/v1/admin/channels/539000000", "", nil)
		if u := l.Kinds[0].Unreadable; len(u) != 1 || u[0].Channel != 26 || u[0].State != "unreadable" {
			t.Errorf("unreadable %+v", u)
		}
		w.Sleep(7 * time.Hour)
		scanOnce(w, 2, "find-television-uhf")
		if l = channelsNow(w, ""); l.said(0) != "25 here, 26 here, 33 here" {
			t.Errorf("hours later: %q", l.said(0))
		}
	})
}

// FM and weather radio follow the same rules. The list is short, and the rest is counted.
func TestBP_ShortForEveryKind(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Cfg.Duties = []config.Duty{{ID: "fm", ProfileID: "fm_baseline", Cadence: 10 * time.Minute}}
		a := &air{lines: []int64{162_550_000}}
		for i := range int64(12) {
			a.lines = append(a.lines, 88_150_000+i*1_600_000)
		}
		a.over(w)
		w.Start()
		defer w.Stop()
		w.Sleep(time.Minute)
		scanOnce(w, 1, "find-weather-radio")
		l := channelsNow(w, "")
		if len(l.Kinds[1].Channels) != 8 || l.Kinds[1].More != 4 || l.Kinds[1].Every != 600 || l.Kinds[0].Every != 0 {
			t.Errorf("FM %+v", l.Kinds[1])
		}
		if l.said(2) != "162.55 MHz here" {
			t.Errorf("weather %q", l.said(2))
		}
		if l = channelsNow(w, "?type=fm_broadcast&limit=50"); len(l.Kinds) != 1 || len(l.Kinds[0].Channels) != 12 || l.Kinds[0].More != 0 {
			t.Errorf("all %+v", l)
		}
		for _, bad := range []string{"?type=wifi", "?limit=0", "?limit=51", "?kind=x"} {
			w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/channels"+bad, "", nil)
		}
	})
}

// Someone keeps a channel. It stays with its name, and its state is honest.
func TestBP_KeptChannelsStay(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		a := &air{tv: []int{25}}
		a.over(w)
		w.Start()
		defer func() { w.Stop() }()
		manager := w.As(w.Enroll("manager", "standalone", []string{"observe", "manage"}, nil).Secret)
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe", "submit"}, []string{"finder"}).Secret)
		const path = "/v1/admin/channels/"
		reader.Refused(403, "forbidden", "PUT", path+"539000000", "", map[string]any{})
		testkit.Want[struct{}](manager, 204, "PUT", path+"576000000", "", map[string]any{"name": "Local news"}) // In channel 31.
		testkit.Want[struct{}](manager, 204, "PUT", path+"98100000", "", map[string]any{})
		testkit.Want[struct{}](manager, 204, "PUT", path+"98100000", "", map[string]any{}) // A lost reply does no harm.
		for _, bad := range []string{"1090000000", "0", "x", "73000000"} {
			manager.Refused(400, "invalid_parameter", "PUT", path+bad, "", map[string]any{})
		}
		for _, bad := range []string{"", "  ", strings.Repeat("x", 41)} {
			manager.Refused(400, "invalid_parameter", "PUT", path+"539000000", "", map[string]any{"name": bad})
		}
		if l := channelsNow(w, ""); l.said(0) != "31 not_checked" || l.Kinds[0].Channels[0].Name != "Local news" || l.said(1) != "98.1 MHz not_checked" {
			t.Errorf("before a scan %+v", l)
		}
		scanOnce(w, 1, "find-television-uhf")
		w.Stop()
		w.Start()
		if l := channelsNow(w, ""); l.said(0) != "25 here, 31 gone" || !l.Kinds[0].Channels[1].Kept {
			t.Errorf("after a scan and a restart %+v", l)
		}
		testkit.Want[struct{}](manager, 204, "DELETE", path+"575000000", "", nil)
		manager.Refused(404, "not_found", "DELETE", path+"575000000", "", nil)
		if l := channelsNow(w, ""); l.said(0) != "25 here" {
			t.Errorf("forgotten, and still %q", l.said(0))
		}
		if e := w.Events("channel.kept", "channel.forgotten"); len(e) != 3 || !strings.Contains(string(e[0].Data), "Local news") || e[0].ClientID == "" {
			t.Errorf("events %+v", e)
		}
	})
}

// An agent gets the same list as the page, and is offered a scan only where nothing is known.
func TestBP_AgentsHaveTheSameList(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		a := &air{tv: []int{25, 33}}
		a.over(w)
		w.Start()
		defer w.Stop()
		scanOnce(w, 1, "find-television-uhf")
		agent := w.Agent(w.Enroll("scout", "standalone", []string{"observe", "submit"}, []string{"finder"}).Secret)
		calls := len(w.Rx.Calls())
		got := testkit.Use[channelList](agent, "aetherrf_list_channels", map[string]any{})
		if want := channelsNow(w, ""); got.said(0) != want.said(0) || got.said(0) != "25 here, 33 here" || got.Kinds[1].Summary != want.Kinds[1].Summary {
			t.Errorf("agent %+v, page %+v", got, want)
		}
		if len(w.Rx.Calls()) != calls {
			t.Error("the tool used the receiver")
		}
	})
}

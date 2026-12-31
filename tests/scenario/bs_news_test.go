package scenario

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// planesNear has this many aircraft around, besides what is on the air.
func planesNear(w *testkit.World, a *air, planes *int) {
	w.Rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
		e, err := a.observe(ctx, w, req)
		if err == nil && e.Decoded != nil && len(e.Decoded.Aircraft) > 0 {
			one := e.Decoded.Aircraft[0]
			e.Decoded.Aircraft = nil
			for i := range *planes {
				one.Address = fmt.Sprintf("48%04x", i)
				e.Decoded.Aircraft = append(e.Decoded.Aircraft, one)
			}
		}
		return e, err
	})
}

func round(w *testkit.World) refreshed {
	w.T.Helper()
	startRefresh(w.Owner(), 202, nil)
	w.Sleep(5 * time.Minute)
	r := current(w)
	if r.Round.State != "done" {
		w.T.Fatalf("round %+v", r.Round)
	}
	return r
}

func (r refreshed) headlines() string {
	out := []string{}
	for _, n := range r.News {
		out = append(out, n.State+" "+n.Title)
	}
	return strings.Join(out, "; ")
}

// BS. What is new or suddenly busy comes first, with the numbers behind it, and nothing else does.
func TestBS_NewsAreProven(t *testing.T) {
	anything(t, func(w *testkit.World, a *air) {
		// Two voices in the air band, as usual.
		a.lines = []int64{120_150_000, 125_350_000}
		planes := 2
		planesNear(w, a, &planes)
		w.Start()
		defer w.Stop()
		for i := range 6 {
			if r := round(w); len(r.News) != 0 {
				t.Fatalf("round %d has news: %+v", i, r.News)
			}
		}
		if r := current(w); *r.Kinds[3].Now != 2 || r.Kinds[3].Usual == nil || *r.Kinds[3].Usual != 2 || !strings.Contains(r.NewsSummary, "as usual") {
			t.Errorf("as usual: %+v, %q", r.Kinds[3], r.NewsSummary)
		}
		planes = 9
		a.tv = append(a.tv, 27)
		for i := range int64(8) {
			a.lines = append(a.lines, 119_050_000+i*2_100_000)
		}
		calls := len(w.Rx.Calls())
		r := round(w)
		if len(r.News) != 3 || r.headlines() != "new Channel 27; busier Aircraft; busier Aircraft voice" {
			t.Fatalf("news %q: %+v", r.headlines(), r.News)
		}
		tv, planesNow, voices := r.News[0], r.News[1], r.News[2]
		if tv.Hz != 551_000_000 || strings.Join(tv.Actions, " ") != "watch open_record" || tv.ObservationID == "" {
			t.Errorf("television %+v", tv)
		}
		if planesNow.Now != 9 || planesNow.Usual != 2 || !strings.Contains(planesNow.Why, "9") || !strings.Contains(planesNow.Why, "2") || strings.Join(planesNow.Actions, " ") != "show_map open_record" {
			t.Errorf("aircraft %+v", planesNow)
		}
		// Activity only: nothing here can be listened to.
		if voices.SignalType != "aircraft_voice" || voices.Now != 8 || voices.Usual != 2 || strings.Contains(strings.Join(voices.Actions, " "), "listen") {
			t.Errorf("voices %+v", voices)
		}
		if n := len(w.Rx.Calls()); n != calls+9 {
			t.Errorf("reading the news used the receiver: %d", n-calls)
		}
		agent := w.Agent(w.Enroll("scout", "standalone", []string{"observe"}, nil).Secret)
		if got := testkit.Use[refreshed](agent, "aetherrf_read_refresh", map[string]any{}); got.headlines() != r.headlines() {
			t.Errorf("an agent gets %q", got.headlines())
		}
		w.Sleep(3 * time.Hour)
		if r = current(w); len(r.News) != 0 || !strings.Contains(r.NewsSummary, "old") {
			t.Errorf("hours later: %q, %q", r.headlines(), r.NewsSummary)
		}
	})
}

// Somewhere else nothing from before counts, and nothing is new, because nothing is known there.
func TestBS_AfterAMove(t *testing.T) {
	anything(t, func(w *testkit.World, a *air) {
		planes := 2
		planesNear(w, a, &planes)
		w.Start()
		defer func() { w.Stop() }()
		for range 6 {
			round(w)
		}
		w.Sleep(time.Minute)
		a.tv, planes = []int{29}, 12
		manager := w.As(w.Enroll("manager", "standalone", []string{"observe", "submit", "manage"}, []string{"finder"}).Secret)
		r := startRefresh(manager, 202, map[string]any{"moved": true})
		if r.MovedAt == nil || r.LookedAt != nil || r.Kinds[3].LookedAt != nil {
			t.Errorf("just arrived: %+v", r)
		}
		if l := channelsNow(w, ""); l.said(0) != "" || l.Kinds[0].LookedAt != nil {
			t.Errorf("channels of the old place: %q", l.said(0))
		}
		w.Sleep(4 * time.Minute)
		w.Stop()
		w.Start()
		r = current(w)
		if len(r.News) != 0 || r.Kinds[3].Usual != nil || *r.Kinds[3].Now != 12 || r.MovedAt == nil || r.Round != nil {
			t.Errorf("at the new place: %+v", r)
		}
		if l := channelsNow(w, ""); l.said(0) != "29 here" {
			t.Errorf("channels %q", l.said(0))
		}
		if e := w.Events("station.moved"); len(e) != 1 || e[0].ClientID == "" {
			t.Errorf("events %+v", e)
		}
	})
}

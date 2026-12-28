package simulated

import (
	"cmp"
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/receiver/simulated/testcard"
)

// Channel is what every invented television channel sends, but for those on even numbers, which
// are empty.
func Channel(hz int64, program int, packets int) evidence.Television {
	c, _ := bands.TelevisionAt(hz)
	t := evidence.Television{Channel: c.Number, FrequencyHz: c.MiddleHz, Programs: []evidence.TVProgram{}}
	if c.Number%2 == 0 {
		t.Explain(false, program)
		return t
	}
	t.Received, t.SNRDB, t.Packets = true, 24, packets
	t.Programs = []evidence.TVProgram{
		{Number: 3, Channel: "9.1", Name: "MADE-UP"},
		{Number: 4, Channel: "9.2", Name: "KIDS"},
		{Number: 5, Channel: "9.3", Name: "CLOSED", Encrypted: true},
	}
	for i := range t.Programs {
		p := &t.Programs[i]
		p.Shown = p.Number == cmp.Or(program, 3) && !p.Encrypted
	}
	t.Explain(true, program)
	return t
}

// Watch gives out one more second of an invented channel.
func Watch(to receiver.Stream, card *testcard.Card, tv evidence.Television, second int) {
	to.Television(tv)
	if _, ok := tv.Shown(); !ok {
		return
	}
	if second == 1 {
		to.Video(card.First, true)
	}
	to.Video(card.Next(), false)
}

func (r *Receiver) watch(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
	tv, n := *req.Profile.TV, 0
	card := testcard.New()
	e, err := r.stream(ctx, req, tv.FrequencyHz-aroundHz/2, liveBinHz, aroundHz/liveBinHz, func() {
		if n++; n%int(time.Second/frame) == 0 {
			second := n / int(time.Second/frame)
			Watch(req.Stream, card, Channel(tv.FrequencyHz, tv.Program, second*packetsPerSecond), second)
		}
	})
	e.Sweeps, e.Dropouts = 0, new(int)
	return e, err
}

// packetsPerSecond is how many a channel sends.
const packetsPerSecond = 12_894

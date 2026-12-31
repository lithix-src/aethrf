package speech

import (
	"context"
	"encoding/binary"
	"errors"
	"slices"
	"strings"
	"time"
)

const tryTime = 14 * time.Second // The server ends an answer after 30.

// Tried says how well a name was understood, in the form of the contract.
type Tried struct {
	Name       string   `json:"name"`
	Tried      int      `json:"tried"`
	Understood int      `json:"understood"`
	HeardAs    []string `json:"heard_as"`
	Problems   []string `json:"problems"`
}

// TryName says a name with several voices, clean and with hiss, and listens to it. Nobody else
// hears it. Between two voices the program is free for others.
func (s *Set) TryName(ctx context.Context, name string) (Tried, error) {
	out := Tried{Name: name, HeardAs: []string{}, Problems: []string{}}
	var voices []Voice
	err := s.work(ctx, "speaking", func(ctx context.Context) error {
		about, err := s.program.About(ctx)
		voices = about.Voices
		if err == nil && (len(voices) == 0 || about.Loading) {
			err = errors.New("it has no voice")
		}
		return err
	})
	if err != nil {
		return out, err
	}
	missed := map[string]int{}
	began := time.Now()
	for i, one := range spread(voices) {
		if out.Tried > 0 && time.Since(began) > tryTime {
			break
		}
		if one.ID == "quick" && i > 0 {
			continue // The one for slow computers speaks less clearly than a person.
		}
		err := s.work(ctx, "hearing", func(ctx context.Context) error {
			said, err := s.program.Say(ctx, name+", what is on the air?", Sound{one.ID, 100, 100})
			if err != nil {
				return err
			}
			for _, hiss := range []float64{0, 0.3} {
				text, err := s.program.Hear(ctx, asHeard(said, hiss))
				if err != nil {
					return err
				}
				out.Tried++
				if called(name, text) >= 0 {
					out.Understood++
				} else if as := start(text, len(strings.Fields(name))); as != "" {
					missed[as]++
				}
			}
			return nil
		})
		if err != nil {
			return out, err
		}
	}
	for as := range missed {
		out.HeardAs = append(out.HeardAs, as)
	}
	slices.SortFunc(out.HeardAs, func(a, b string) int {
		if missed[a] != missed[b] {
			return missed[b] - missed[a]
		}
		return strings.Compare(a, b)
	})
	out.HeardAs = out.HeardAs[:min(3, len(out.HeardAs))]
	if 10*out.Understood < 9*out.Tried { // Of 4 names that were measured, this tells the bad one from the others.
		out.Problems = append(out.Problems, "often_missed")
	}
	if everyday(strings.ToLower(strings.Fields(name)[0])) {
		out.Problems = append(out.Problems, "everyday_word")
	}
	return out, nil
}

// spread takes one voice of each group after the other, so that the first ones differ. There may be
// more than there is time for.
func spread(all []Voice) []Voice {
	groups, order := map[string][]Voice{}, []string{}
	for _, v := range all {
		if groups[v.Group] == nil {
			order = append(order, v.Group)
		}
		groups[v.Group] = append(groups[v.Group], v)
	}
	out := make([]Voice, 0, len(all))
	for i := 0; len(out) < len(all); i++ {
		for _, g := range order {
			if i < len(groups[g]) {
				out = append(out, groups[g][i])
			}
		}
	}
	return out
}

// start is the first words of a text, one more than the name has.
func start(text string, parts int) string {
	words := strings.Fields(text)
	return strings.Trim(strings.Join(words[:min(len(words), parts+1)], " "), " ,.?!")
}

// asHeard brings sound that the program made to the rate of a microphone, with hiss that is so
// much as loud as the voice.
func asHeard(wav []byte, hiss float64) []byte {
	if len(wav) < header+4 {
		return wav
	}
	rate, body := float64(binary.LittleEndian.Uint32(wav[24:])), wav[header:]
	at := func(i int) float64 { return float64(int16(binary.LittleEndian.Uint16(body[2*i:]))) } //nolint:gosec // The same bits.
	n := len(body) / 2
	var loud float64
	for i := range n {
		loud += max(at(i), -at(i)) / float64(n)
	}
	seed := uint32(1)
	out := make([]int16, int(float64(n-1)*Rate/rate))
	for i := range out {
		where := float64(i) * rate / Rate
		j := int(where)
		x := at(j) + (where-float64(j))*(at(j+1)-at(j))
		seed = seed*1664525 + 1013904223
		x += hiss * loud * 2 * (float64(seed)/(1<<31) - 1)
		out[i] = int16(max(-32768, min(32767, x)))
	}
	return Encode(out, Rate)
}

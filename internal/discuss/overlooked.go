package discuss

import (
	"context"
	"encoding/json"
	"regexp"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/visual"
)

// A small model often answers “show me the planes” in words alone. Then the station shows what fits, if the
// question names a frequency or who is near, and nothing was shown or opened.
var (
	inWords  = regexp.MustCompile(`(?i)\b(how|why|which|lists?|table|steps?|page|screen|settings|dashboard|panels?|layout)\b`)
	planes   = regexp.MustCompile(`(?i)\b(planes?|aircraft|air ?planes?|flights?|helicopters?)\b`)
	vessels  = regexp.MustCompile(`(?i)\b(ships?|boats?|vessels?)\b`)
	thePlace = regexp.MustCompile(`(?i)\bmap\b`)
)

// overlooked are the arguments for the visual that a question asks for in its own words, or nil.
func overlooked(q string, p *OnPage) json.RawMessage {
	if declined.MatchString(q) || aQuestion.MatchString(q) || inWords.MatchString(q) {
		return nil
	}
	all := sentenceIn.Split(q, -1)
	m := toShow.FindStringSubmatch(all[len(all)-1])
	if m == nil {
		return nil
	}
	a := map[string]any{}
	air, sea := planes.MatchString(m[1]), vessels.MatchString(m[1])
	switch hz := tuned(m[1]); {
	case air || sea || thePlace.MatchString(m[1]):
		a["visual"] = visual.Map
		if air != sea {
			a["kind"] = map[bool]string{true: bands.ReadAircraft, false: bands.ReadShips}[air]
		}
	case hz >= 1_000_000:
		a["frequency_hz"] = hz
	case thisOne.MatchString(m[1]) && p.at() > 0:
		a["frequency_hz"] = p.at()
	default:
		return nil
	}
	raw, _ := json.Marshal(a)
	return raw
}

// showWhatWasAsked does it, once the model has written its answer. What cannot be shown changes nothing.
func (w *writer) showWhatWasAsked(ctx context.Context) error {
	t := w.one.doc.last()
	if t.Show != nil || t.Action != nil || w.arranged {
		return nil
	}
	raw := overlooked(w.wanted(), w.one.page)
	if raw == nil {
		return nil
	}
	_, err := w.show(ctx, raw)
	return err
}

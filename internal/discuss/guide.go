package discuss

import (
	"cmp"
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/models"
)

var (
	aboutUs = regexp.MustCompile(`(?i)\bwhere (exactly )?(are|am) (we|i)\b|\b(our|my) (own )?(location|position|whereabouts|surroundings)\b|` +
		`\bhow (far|close)\b|\b(which|what) (way|direction)\b|\b(directions?|the way|distance|bearing) (to|from)\b|\bget (us |me )?(to|home)\b|\b(guide|lead|take) (us|me)\b|` +
		`\b(nearest|closest) (\w+ )?(towns?|city|cities|villages?|places?|airports?|ports?|harbou?rs?|marinas?|aircraft|(air)?planes?|flights?|ships?|vessels?|boats?)\b|` +
		`\bwhat('s| is| are)? (near|around|close to) (us|me|here)\b`)
	// The destination is what follows the last of these words.
	aDestination = regexp.MustCompile(`(?i)^.*\b(?:to|is|from|are)\s+(?:the\s+)?([\p{L}][\p{L}'’.\- ]{1,40})$`)
	fromHere     = regexp.MustCompile(`(?i)[\s?.!]*(\s+(from (here|us|me)|away))?[\s?.!]*$`)
	aboutThem    = regexp.MustCompile(`(?i)\b(where|how (far|close)|near|way|direction|directions|distance|on (his|her|their) way|arrive)\b`)
	noName       = regexp.MustCompile(`(?i)\b(we|i|us|me|here|it|nearest|closest|town|city|airport|port|harbou?r|aircraft|planes?|ships?|location|position)\b`)
)

// destination is what a question wants the way to, or nothing.
func destination(q string) string {
	m := aDestination.FindStringSubmatch(fromHere.ReplaceAllString(q, ""))
	if m == nil || noName.MatchString(m[1]) || len(strings.Fields(m[1])) > 4 {
		return ""
	}
	return strings.TrimSpace(m[1])
}

// someone is who a question asks for, if they share where they are.
func (w *writer) someone(q string) string {
	if !aboutThem.MatchString(q) {
		return ""
	}
	said := strings.FieldsFunc(strings.ToLower(q), func(r rune) bool { return !unicode.IsLetter(r) })
	for _, name := range w.station.Sharing() {
		first, _, _ := strings.Cut(strings.ToLower(name), " ")
		if slices.Contains(said, first) {
			return name
		}
	}
	return ""
}

// lost says why the model cannot know where we are for this person, or nothing.
func (w *writer) lost() string {
	switch {
	case !w.one.asker.May(authority.ReadPlace):
		return "Where the station's people are takes the permission “locate”, which the owner has not given to this login."
	case w.one.model.AllowPublic:
		return "The connection to this model may leave the private network, and the location is never given to such a model. The map on the station's page shows it."
	case w.one.doc.fromOutside():
		return "After an answer from the internet or from a tool of the owner's the location is not read in this discussion. A new discussion can."
	case !w.station.PlaceKnown():
		return "Nobody shared it. The person can press “Use my location” on the page Map, and then ask again."
	}
	return ""
}

func (w *writer) guidingTool() models.Tool {
	t := w.Engine.tools.GuidingTool()
	return models.Tool{Name: t.Name, Description: t.Description, Parameters: t.Parameters}
}

// guide reads what is around us before the model does, if the question is about that: small models
// do not take that step reliably.
func (w *writer) guide(ctx context.Context) error {
	q := w.one.doc.last().Question
	if w.did != "" || w.lost() != "" {
		return nil
	}
	who := w.someone(q)
	if who == "" && (!w.meant.none() || !aboutUs.MatchString(q)) {
		return nil
	}
	if name := cmp.Or(who, destination(q)); name != "" {
		wanted := arguments("name", name)
		if who != "" {
			wanted, _ = json.Marshal(map[string]string{"kind": "contacts", "name": who})
		}
		text, ok, err := w.Engine.tools.Surroundings(ctx, w.one.asker, wanted)
		if err != nil {
			return err
		}
		if ok && !strings.Contains(text, `"around":[]`) {
			w.addPlace(wanted, text)
			w.first()
			return nil
		}
	}
	before := len(w.one.doc.Sources)
	_, err := w.surroundings(ctx, json.RawMessage(`{}`))
	if len(w.one.doc.Sources) > before {
		w.first()
	}
	return err
}

// first gives the model the newest source together with the question.
func (w *writer) first() {
	w.change(w.one, func(d *document, _ *Turn) { d.Around, d.With = len(d.Sources), nil })
}

// surroundings reads them as the person who asks, and returns what the model is told.
func (w *writer) surroundings(ctx context.Context, raw json.RawMessage) (string, error) {
	if why := w.lost(); why != "" {
		return "It is not known where we are. " + why, nil
	}
	w.change(w.one, func(_ *document, t *Turn) { t.Doing = "Looking around" })
	text, ok, err := w.Engine.tools.Surroundings(ctx, w.one.asker, raw)
	if err != nil || !ok {
		return text, err
	}
	return w.addPlace(raw, text), nil
}

func (w *writer) addPlace(raw json.RawMessage, text string) string {
	t := w.Engine.tools.GuidingTool()
	return w.store(Source{Title: t.Title, Tool: t.Name, Arguments: raw}, local(text, w.one.zone), w.most.text)
}

// placed is true once a discussion knows where we are. From then on nothing of it leaves the station.
func (w *writer) placed() bool { return w.one.doc.placed(w.Engine.tools.GuidingTool().Name) }

func (d document) placed(tool string) bool {
	for _, s := range d.Sources {
		if s.Tool == tool {
			return true
		}
	}
	return false
}

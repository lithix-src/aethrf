package discuss

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/mesh"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/phones"
)

const (
	phoneName = "ask_phone"
	meshName  = "aetherrf_read_mesh"
	// mostAsked is how often phones are asked for one answer.
	mostAsked = 3
	// soon is how long an answer waits for a phone that listens at this moment. For any other one it does not wait.
	soon = 20 * time.Second
)

// Phones is what the model can ask of the owner's phones, and only of theirs.
type Phones interface {
	// OwnPhones are those that offer something.
	OwnPhones(ctx context.Context) ([]OwnPhone, error)
	AskPhone(ctx context.Context, p authority.Principal, clientID string, w phones.Want) (r phones.Request, fresh bool, err error)
	Phones() *phones.Store
}

// OwnPhone is one of them.
type OwnPhone struct {
	ID, Name   string
	Offers     []mesh.Offer
	Trusted    bool
	ReportedAt time.Time // Zero if it never did.
}

// callPhones finds out which phones can be asked while the model answers this person.
func (w *writer) callPhones(ctx context.Context) (err error) {
	if w.one.asker.May(authority.AskPhone) {
		w.phones, err = w.station.OwnPhones(ctx)
	}
	return err
}

// mayAskPhones is false after something from the internet was read, so that no text from there reaches for a phone.
func (w *writer) mayAskPhones() bool { return len(w.phones) > 0 && !w.one.doc.fromOutside() }

func (w *writer) phoneTool() models.Tool {
	var list, names []string
	for _, p := range w.phones {
		var can []string
		for _, o := range p.Offers {
			switch {
			case o.Offer == phones.Look && p.Trusted && o.How == mesh.Itself:
				can = append(can, "look by itself")
			case slices.Contains([]string{phones.Look, phones.Ask, phones.Show}, o.Offer):
				can = append(can, o.Offer+" after a tap there")
			case o.Offer == phones.Find:
				can = append(can, "be found by the person")
			}
		}
		one := fmt.Sprintf("%q can %s, and %s", p.Name, strings.Join(can, ", "), w.reported(p))
		if p.ID == w.one.asker.ClientID {
			one += ", and is what the person asks from"
		}
		list, names = append(list, one), append(names, p.Name)
	}
	enum, _ := json.Marshal(names)
	return models.Tool{
		Name: phoneName,
		Description: "Asks one of the person's own phones. look: it looks again at the networks, cell towers and Bluetooth devices around it. Use it if they want to know what is there now and its last report is too old for that. " +
			"ask: its person says whether they receive frequency_mhz there. show: a card on the phone opens a screen, or a record with observation_id. " +
			"The phones: " + strings.Join(list, "; ") + ". A phone that does not answer is not a phone that found nothing. " +
			"Where a phone is, only the person can find out: Settings, Devices, Find it.",
		Parameters: json.RawMessage(`{"type":"object","properties":{"phone":{"type":"string","enum":` + string(enum) + `},"kind":{"type":"string","enum":["look","ask","show"]},` +
			`"frequency_mhz":{"type":"number","description":"For ask, and for the screen signals"},"screen":{"type":"string","enum":["now","signals","map","ask","record"]},` +
			`"observation_id":{"type":"string","maxLength":100}},"required":["phone","kind"],"additionalProperties":false}`),
	}
}

func (w *writer) reported(p OwnPhone) string {
	if p.ReportedAt.IsZero() {
		return "never reported"
	}
	return "last reported at " + p.ReportedAt.In(w.one.zone).Format("15:04 on Jan 2")
}

// askPhone asks for the model, in the name of the person who waits for the answer.
func (w *writer) askPhone(ctx context.Context, raw json.RawMessage) (string, error) {
	var a struct {
		Phone, Kind, Screen string
		MHz                 float64 `json:"frequency_mhz"`
		Record              string  `json:"observation_id"`
	}
	i := -1
	if json.Unmarshal(raw, &a) == nil {
		i = slices.IndexFunc(w.phones, func(p OwnPhone) bool { return strings.EqualFold(p.Name, a.Phone) })
	}
	if i < 0 {
		return "No phone of this person has that name. Nothing was asked.", nil
	}
	if w.asked++; w.asked > mostAsked {
		return "Phones were asked often enough for this question. Answer now.", nil
	}
	p, hz := w.phones[i], int64(a.MHz*1e6+0.5)
	want := phones.Want{Kind: a.Kind}
	switch a.Kind {
	case phones.Ask:
		want.Ask = &phones.Question{Question: "receive_here", FrequencyHz: hz}
	case phones.Show:
		want.Show = &phones.Opens{Screen: a.Screen, ObservationID: a.Record, FrequencyHz: hz}
	}
	if err := want.Check(); err != nil {
		return "Nothing was asked: " + err.Error() + ". Correct it.", nil
	}
	if want.Show != nil && a.Record != "" {
		if _, ok, err := w.Engine.tools.Use(ctx, w.one.asker, "aetherrf_read_observations", arguments("observation_id", a.Record)); err != nil || !ok {
			return "Nothing was asked: there is no such record.", err
		}
	}
	w.change(w.one, func(_ *document, t *Turn) { t.Doing = "Asking " + p.Name })
	listens := w.station.Phones().Listening(p.ID)
	by := w.one.asker
	by.AgentID, by.RunID = LocalAgent, w.one.row.ID
	r, _, err := w.station.AskPhone(ctx, by, p.ID, want)
	if why := (*authority.Refusal)(nil); errors.As(err, &why) {
		return fmt.Sprintf("%s was not asked: %s. Say that. %s %s.", p.Name, why.Detail, p.Name, w.reported(p)), nil
	}
	if err != nil {
		return "", err
	}
	for until := time.Now().Add(soon); listens && !r.Tap && r.Open && time.Now().Before(until); {
		select {
		case <-ctx.Done():
			return "", context.Cause(ctx)
		case <-time.After(time.Second / 2):
			r, _ = w.station.Phones().Request(w.station.Now(), p.ID, r.ID)
		}
	}
	return w.phoneSaid(ctx, p, r)
}

// phoneSaid tells the model what became of it, and never that nothing was found because nothing was said.
func (w *writer) phoneSaid(ctx context.Context, p OwnPhone, r phones.Request) (string, error) {
	switch {
	case r.State == phones.Done && r.Kind == phones.Look:
		looked := fmt.Sprintf("%s looked at %s. ", p.Name, r.LookedAt.In(w.one.zone).Format("15:04:05"))
		if w.ahead {
			return looked, nil
		}
		text, ok, err := w.lookUp(ctx, meshName, json.RawMessage("{}"))
		if err != nil || !ok {
			return text, err
		}
		w.fresh++
		return looked + w.add(meshName, json.RawMessage("{}"), text), nil
	case r.State == phones.Cannot:
		return fmt.Sprintf("%s could not do that now: %s. That says nothing about what is there. Say that, and that it %s.", p.Name, strings.ReplaceAll(r.Reason, "_", " "), w.reported(p)), nil
	case !r.Open:
		return fmt.Sprintf("Nothing comes from %s for this. Say that it %s.", p.Name, w.reported(p)), nil
	}
	tap := ""
	if r.Tap {
		tap = " Its person has to tap on it there first."
	}
	return fmt.Sprintf("%s was asked, and did not answer yet.%s It gets the request in seconds if its app is open, and otherwise within about 15 minutes. It %s. Do not wait and do not ask again: "+
		"answer now with what is known, say that it was asked and when it last reported, and never that nothing was found. What became of it is under Settings, Devices.", p.Name, tap, w.reported(p)), nil
}

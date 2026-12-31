package api

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/whereabouts"
)

var (
	aNumber     = regexp.MustCompile(`^\+?[0-9 ().-]{3,30}$`)
	linkMinutes = []int64{15, 60, 240, 1440}
)

func (s *Server) people(r *http.Request, p authority.Principal) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	all := []object{}
	for _, one := range s.source.People() {
		all = append(all, personOf(one, p.May(authority.Administer)))
	}
	return object{"people": all, "door": s.source.Door()}, nil
}

func personOf(one whereabouts.Person, whole bool) object {
	o := object{"id": one.ID, "name": one.Name, "state": "not_asked"}
	if whole && one.Number != "" {
		o["number"] = one.Number
	}
	if l := one.Link; l != nil {
		o["state"], o["ends_at"] = "asked", journal.Stamp(l.EndsAt.UnixMilli())
		if l.Agreed {
			o["state"] = "sharing"
		}
		if at := l.Place; at != nil {
			o["place"] = object{"latitude": at.Latitude, "longitude": at.Longitude, "accuracy_m": at.AccuracyM, "shared_at": journal.Stamp(at.SharedAt.UnixMilli())}
		}
	}
	return o
}

// line reads a text of one line that a person typed.
func (f *fields) line(name string, v *string) string {
	text := strings.TrimSpace(given(f, name, v))
	f.check(text != "" && len(text) <= 60 && !strings.ContainsFunc(text, func(r rune) bool { return r < ' ' }), "%s must be 1 to 60 bytes in one line", name)
	return text
}

func (o operations) addPerson(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Name   *string `json:"name"`
		Number string  `json:"number"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	name := f.line("name", b.Name)
	f.check(b.Number == "" || aNumber.MatchString(b.Number), "number must be a phone number")
	if f.err != nil {
		return nil, f.err
	}
	one, err := o.control.AddPerson(r.Context(), p, name, b.Number)
	if err != nil {
		return nil, err
	}
	return &reply{http.StatusCreated, personOf(one, true)}, nil
}

func (o operations) removePerson(r *http.Request, p authority.Principal) (any, error) {
	return &reply{status: http.StatusNoContent}, o.control.RemovePerson(r.Context(), p, r.PathValue("person_id"))
}

func (o operations) askPerson(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		From    *string `json:"from"`
		Minutes *int64  `json:"minutes"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	from, minutes := f.line("from", b.From), given(f, "minutes", b.Minutes)
	f.check(slices.Contains(linkMinutes, minutes), "minutes must be 15, 60, 240 or 1440")
	if f.err != nil {
		return nil, f.err
	}
	url, stale, err := o.control.AskPerson(r.Context(), p, r.PathValue("person_id"), from, time.Duration(minutes)*time.Minute)
	if err != nil {
		return nil, err
	}
	return &reply{http.StatusCreated, object{"url": url, "stale_at": journal.Stamp(stale.UnixMilli())}}, nil
}

func (o operations) endLink(r *http.Request, p authority.Principal) (any, error) {
	return &reply{status: http.StatusNoContent}, o.control.EndLink(r.Context(), p, r.PathValue("person_id"))
}

// peopleNear are those who share where they are, the nearest first.
func (s *Server) peopleNear(us whereabouts.Place, part string) (out []object) {
	for _, one := range s.source.People() {
		if one.Link == nil || one.Link.Place == nil || !strings.Contains(strings.ToLower(one.Name), part) {
			continue
		}
		at := one.Link.Place
		o := from(us, contacts, one.Name, at.Point, at.AccuracyM)
		o["seen_at"] = journal.Stamp(at.SharedAt.UnixMilli())
		out = append(out, o)
	}
	return nearestFirst(out)
}

func nearestFirst(all []object) []object {
	slices.SortStableFunc(all, func(a, b object) int { return a["distance_m"].(int) - b["distance_m"].(int) })
	return all
}

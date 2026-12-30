package whereabouts

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
)

const (
	peopleFile = "people.json"
	// MostPeople protects others, so it is no limit that can be raised.
	MostPeople = 50
	// LinkLifetime is how long a link waits for a yes, for the same reason.
	LinkLifetime = 24 * time.Hour
)

var (
	// ErrNobody means that there is no such person.
	ErrNobody = errors.New("no such person")
	// ErrNoLink is the one answer for a link that is wrong, used by another phone, stale or over.
	ErrNoLink = errors.New("no such link")
	// ErrTooMany means that there are MostPeople already.
	ErrTooMany = errors.New("too many people")
)

// Person is someone whom an owner may ask. The number only fills in a message, and finds nobody.
type Person struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Number string `json:"number,omitempty"`
	Link   *Link  `json:"link,omitempty"`
}

// Link is what someone can share with. Before they agreed, Hash is that of the link's secret, and then
// that of the key that only their phone has.
type Link struct {
	Hash   []byte        `json:"hash"`
	From   string        `json:"from"`
	For    time.Duration `json:"for"`
	Agreed bool          `json:"agreed"`
	EndsAt time.Time     `json:"ends_at"`
	Place  *Place        `json:"place,omitempty"`
}

// People keeps them in a file of its own, which only the station can read.
type People struct {
	file string
	mu   sync.Mutex
	all  []Person
}

// OpenPeople reads what is in the directory.
func OpenPeople(dir string) (*People, error) {
	p := &People{file: filepath.Join(dir, peopleFile)}
	raw, err := os.ReadFile(p.file)
	if errors.Is(err, fs.ErrNotExist) {
		return p, nil
	}
	if err == nil {
		err = json.Unmarshal(raw, &p.all)
	}
	return p, err
}

// over reports whether a link ended by itself. A clock that went back does not make it last longer
// than it could from now.
func (l *Link) over(now time.Time) bool {
	most := LinkLifetime
	if l.Agreed {
		most = l.For
	}
	return !now.Before(l.EndsAt) || l.EndsAt.Sub(now) > most
}

// List returns the people by name. A link that is over is left out.
func (p *People) List(now time.Time) []Person {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := slices.Clone(p.all)
	for i := range out {
		if l := out[i].Link; l != nil && l.over(now) {
			out[i].Link = nil
		}
	}
	slices.SortFunc(out, func(a, b Person) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

// change replaces the list, on the disk first. f gets a copy that it may change.
func (p *People) change(f func(all []Person) ([]Person, error)) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	next, err := f(slices.Clone(p.all))
	if err != nil {
		return err
	}
	raw, err := json.Marshal(next)
	if err == nil {
		err = replace(p.file, raw)
	}
	if err == nil {
		p.all = next
	}
	return err
}

func (p *People) one(id string, f func(one *Person)) error {
	return p.change(func(all []Person) ([]Person, error) {
		i := slices.IndexFunc(all, func(one Person) bool { return one.ID == id })
		if i < 0 {
			return nil, ErrNobody
		}
		f(&all[i])
		return all, nil
	})
}

// Add adds someone.
func (p *People) Add(one Person) error {
	return p.change(func(all []Person) ([]Person, error) {
		if len(all) >= MostPeople {
			return nil, ErrTooMany
		}
		return append(all, one), nil
	})
}

// Remove removes someone, with everything about them.
func (p *People) Remove(id string) error {
	return p.change(func(all []Person) ([]Person, error) {
		left := slices.DeleteFunc(slices.Clone(all), func(one Person) bool { return one.ID == id })
		if len(left) == len(all) {
			return nil, ErrNobody
		}
		return left, nil
	})
}

// Ask makes a new link for someone, instead of the one before.
func (p *People) Ask(id, from string, long time.Duration, now time.Time) (secret string, ends time.Time, err error) {
	secret, hash := authority.NewSecret("atl")
	ends = now.Add(LinkLifetime)
	err = p.one(id, func(one *Person) { one.Link = &Link{Hash: hash, From: from, For: long, EndsAt: ends} })
	return secret, ends, err
}

// End ends the link of someone, and reports whether there was one.
func (p *People) End(id string) (was bool, err error) {
	err = p.one(id, func(one *Person) { was, one.Link = one.Link != nil, nil })
	return was, err
}

// AnyOver reports whether a link that ended by itself is still in the file.
func (p *People) AnyOver(now time.Time) bool {
	return slices.ContainsFunc(p.snapshot(), func(one Person) bool { return one.Link != nil && one.Link.over(now) })
}

// Expire removes every link that is over, and returns whose they were.
func (p *People) Expire(now time.Time) (ended []string, err error) {
	if !p.AnyOver(now) {
		return nil, nil
	}
	err = p.change(func(all []Person) ([]Person, error) {
		for i := range all {
			if all[i].Link != nil && all[i].Link.over(now) {
				ended, all[i].Link = append(ended, all[i].ID), nil
			}
		}
		return all, nil
	})
	return ended, err
}

func (p *People) snapshot() []Person {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.all)
}

// held finds whose secret or key it is.
func held(all []Person, secret string, now time.Time) (int, error) {
	hash := authority.Hash(secret)
	i := slices.IndexFunc(all, func(one Person) bool {
		return one.Link != nil && !one.Link.over(now) && bytes.Equal(one.Link.Hash, hash)
	})
	if i < 0 {
		return 0, ErrNoLink
	}
	return i, nil
}

// Held returns the link of a secret or key.
func (p *People) Held(secret string, now time.Time) (Link, error) {
	all := p.snapshot()
	i, err := held(all, secret, now)
	if err != nil {
		return Link{}, err
	}
	return *all[i].Link, nil
}

// Agree gives the phone that agreed first a key. From then on the secret in the link is worth nothing.
func (p *People) Agree(secret string, now time.Time) (id, key string, ends time.Time, err error) {
	key, hash := authority.NewSecret("atk")
	err = p.change(func(all []Person) ([]Person, error) {
		i, err := held(all, secret, now)
		if err != nil || all[i].Link.Agreed {
			return nil, ErrNoLink
		}
		l := *all[i].Link
		ends = now.Add(l.For)
		l.Hash, l.Agreed, l.EndsAt = hash, true, ends
		id, all[i].Link = all[i].ID, &l
		return all, nil
	})
	return id, key, ends, err
}

// Tell replaces the place of whoever has the key.
func (p *People) Tell(key string, at Place, now time.Time) error {
	return p.change(func(all []Person) ([]Person, error) {
		i, err := held(all, key, now)
		if err != nil || !all[i].Link.Agreed {
			return nil, ErrNoLink
		}
		l := *all[i].Link
		at.SharedAt, at.Source = now, FromDevice
		l.Place, all[i].Link = &at, &l
		return all, nil
	})
}

// Stop ends the link of whoever has its secret or key.
func (p *People) Stop(secret string, now time.Time) (id string, err error) {
	err = p.change(func(all []Person) ([]Person, error) {
		i, err := held(all, secret, now)
		if err != nil {
			return nil, err
		}
		id, all[i].Link = all[i].ID, nil
		return all, nil
	})
	return id, err
}

// Package root knows whether an owner's rights have to be unlocked over the network, and who has unlocked them.
//
// Keys and recovery codes come from the journal. Sessions, questions and codes of the station are only in memory, so a
// restart ends them. Their time is the one that passed, and not the wall clock's, which somebody can set back. The rules
// are in docs/ROOT.md.
package root

import (
	"crypto/rand"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// Way is how somebody proved that the owner holds a login.
type Way string

// The ways. A code is a recovery code, or one that was made at the station.
const (
	Passkey   Way = "passkey"
	DeviceKey Way = "device_key"
	Code      Way = "code"
)

// How long things last.
const (
	Usual     = 15 * time.Minute
	Day       = 12 * time.Hour
	SetupFor  = 15 * time.Minute
	AnswerFor = time.Minute

	freeAttempts = 5
	longestWait  = 15 * time.Minute
	// Nobody needs more than this at once, and memory must not grow with every request.
	perLogin = 8
	setups   = 16
)

// Key is what the station keeps of a key: never its secret half.
type Key struct {
	ID, ClientID, Name string
	Kind               Way
	Address            string // Of a passkey: the only name of the station where it works.
	Data               []byte // Of a device key SubjectPublicKeyInfo, and of a passkey the record of the library.
	AddedMS            int64
}

// Session is one unlocked login.
type Session struct {
	ID, ClientID string
	Way          Way
	SinceMS      int64
	Until        time.Time // With the time that passed.
	hash         string
}

// Set is everything about root on one station.
type Set struct {
	mu       sync.Mutex
	on       bool
	keys     []Key
	recovery map[string]bool // By hash.
	setup    []setupCode
	sessions []Session
	asked    []question
	wrong    map[string]int // In a row, by login.
	codes    attempts       // Of codes, for everyone together. A signature cannot be guessed, so keys never wait.
}

type setupCode struct {
	hash         string
	until        time.Time
	sessionLasts time.Duration
}

type attempts struct {
	wrong int
	next  time.Time
}

// Open starts with what the journal has.
func Open(on bool, keys []Key, recovery [][]byte) *Set {
	s := &Set{on: on, keys: keys, wrong: map[string]int{}}
	s.setRecovery(recovery)
	return s
}

func (s *Set) setRecovery(hashes [][]byte) {
	s.recovery = map[string]bool{}
	for _, h := range hashes {
		s.recovery[string(h)] = true
	}
}

// On reports whether owners have to unlock their rights.
func (s *Set) On() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.on }

// Judge turns the owner of a credential into who they are with a token for root, or without one.
func (s *Set) Judge(p authority.Principal, token string) authority.Principal {
	if p.Local || !p.May(authority.Unlock) {
		return p
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.forgetOld()
	if token != "" {
		hash := string(authority.Hash(token))
		for _, one := range s.sessions {
			if one.hash == hash && one.ClientID == p.ClientID {
				p.Kind, p.Scopes, p.Profiles, p.Root = authority.Owner, nil, nil, one.ID
				return p
			}
		}
	}
	p.Locked = s.on && (p.Kind == authority.Owner || slices.ContainsFunc(s.keys, func(k Key) bool { return k.ClientID == p.ClientID }))
	return p
}

// Session returns the one with this ID, if it still lasts.
func (s *Set) Session(id string) (Session, bool) {
	for _, one := range s.Sessions() {
		if one.ID == id {
			return one, true
		}
	}
	return Session{}, false
}

// Sessions are those that last, oldest first.
func (s *Set) Sessions() []Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.forgetOld()
	return slices.Clone(s.sessions)
}

// Keys are all of them, oldest first.
func (s *Set) Keys() []Key { s.mu.Lock(); defer s.mu.Unlock(); return slices.Clone(s.keys) }

// CodesLeft is how many recovery codes still work.
func (s *Set) CodesLeft() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.recovery) }

// Ways are those that a login has at a site.
func (s *Set) Ways(clientID string, at Site) []Way {
	out := []Way{}
	for _, k := range s.Keys() {
		if k.ClientID == clientID && (k.Kind == DeviceKey || k.Address == at.Name) && !slices.Contains(out, k.Kind) {
			out = append(out, k.Kind)
		}
	}
	return append(out, Code)
}

func (s *Set) forgetOld() {
	now := time.Now()
	s.sessions = slices.DeleteFunc(s.sessions, func(one Session) bool { return !now.Before(one.Until) })
	s.asked = slices.DeleteFunc(s.asked, func(q question) bool { return !now.Before(q.until) })
	s.setup = slices.DeleteFunc(s.setup, func(c setupCode) bool { return !now.Before(c.until) })
}

// keepFew drops the oldest of a login before one more comes.
func keepFew[T any](all []T, most int, same func(T) bool) []T {
	n := 0
	for _, one := range all {
		if same(one) {
			n++
		}
	}
	return slices.DeleteFunc(all, func(one T) bool {
		drop := same(one) && n >= most
		if drop {
			n--
		}
		return drop
	})
}

// Begin opens a session after the proof was checked and written down. It returns the token, which is nowhere else.
func (s *Set) Begin(clientID string, proven Proven, nowMS int64) (Session, string) {
	token, hash := authority.NewSecret("rfr")
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.wrong, clientID)
	if proven.Way == Code {
		s.codes = attempts{}
		delete(s.recovery, string(proven.Recovery))
	}
	one := Session{
		ID: "rse_" + strings.ToLower(rand.Text()), ClientID: clientID, Way: proven.Way, SinceMS: nowMS,
		Until: time.Now().Add(proven.Lasts), hash: string(hash),
	}
	s.sessions = append(keepFew(s.sessions, perLogin, func(o Session) bool { return o.ClientID == clientID }), one)
	return one, token
}

// EndSession ends one session. EndOf ends all of a login, and says whether there were any.
func (s *Set) EndSession(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions = slices.DeleteFunc(s.sessions, func(one Session) bool { return one.ID == id })
}

// EndOf ends the sessions of a login.
func (s *Set) EndOf(clientID string) (ended bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.forgetOld()
	n := len(s.sessions)
	s.sessions = slices.DeleteFunc(s.sessions, func(one Session) bool { return one.ClientID == clientID })
	return len(s.sessions) < n
}

// Forget drops everything of a login that ended.
func (s *Set) Forget(clientID string) {
	s.EndOf(clientID)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys = slices.DeleteFunc(s.keys, func(k Key) bool { return k.ClientID == clientID })
	s.asked = slices.DeleteFunc(s.asked, func(q question) bool { return q.clientID == clientID })
	delete(s.wrong, clientID)
}

// TurnOn makes owners unlock their rights from now on.
func (s *Set) TurnOn() { s.mu.Lock(); defer s.mu.Unlock(); s.on = true }

// Reset forgets everything.
func (s *Set) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.on, s.keys, s.recovery, s.setup, s.sessions, s.asked = false, nil, map[string]bool{}, nil, nil, nil
	s.wrong, s.codes = map[string]int{}, attempts{}
}

// AddKey and RemoveKey follow the journal.
func (s *Set) AddKey(k Key) { s.mu.Lock(); defer s.mu.Unlock(); s.keys = append(s.keys, k) }

// RemoveKey drops one key, and ends what keys like it have unlocked for its login.
func (s *Set) RemoveKey(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, k := range s.keys {
		if k.ID == id {
			s.sessions = slices.DeleteFunc(s.sessions, func(one Session) bool { return one.ClientID == k.ClientID && one.Way == k.Kind })
		}
	}
	s.keys = slices.DeleteFunc(s.keys, func(k Key) bool { return k.ID == id })
}

// SetRecovery replaces the recovery codes by these, of which it gets the hashes.
func (s *Set) SetRecovery(hashes [][]byte) { s.mu.Lock(); defer s.mu.Unlock(); s.setRecovery(hashes) }

// NewSetupCode makes a code that opens a session of this length once.
func (s *Set) NewSetupCode(lasts time.Duration) (code string) {
	code = newCode(8)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.forgetOld()
	s.setup = append(keepFew(s.setup, setups, func(setupCode) bool { return true }), setupCode{string(hashCode(code)), time.Now().Add(SetupFor), lasts})
	return code
}

// NewRecoveryCodes makes ten codes, and the hashes that the station keeps instead of them.
func NewRecoveryCodes() (codes []string, hashes [][]byte) {
	for range 10 {
		code := newCode(4)
		codes, hashes = append(codes, code), append(hashes, hashCode(code))
	}
	return codes, hashes
}

// newCode has 20 bits in each group of four, in letters and digits that nobody confuses.
func newCode(groups int) string {
	text := strings.ToLower(rand.Text() + rand.Text())
	var out []string
	for i := range groups {
		out = append(out, text[4*i:4*i+4])
	}
	return strings.Join(out, "-")
}

// hashCode takes a code however somebody typed it.
func hashCode(code string) []byte {
	return authority.Hash(strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, strings.ToLower(code)))
}

func tooMany(wait time.Duration) error {
	return &authority.Refusal{Code: "too_many_attempts", Detail: fmt.Sprintf("too many wrong codes. Try again in %d seconds, or use the fingerprint", int64(wait/time.Second)+1)}
}

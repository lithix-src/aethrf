package root

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// Purpose is what a signature is for. One for the other purpose is worth nothing.
type Purpose string

// The purposes.
const (
	Unlock Purpose = "unlock"
	Enroll Purpose = "enroll"
)

// Question is what a key has to sign, once and soon.
type Question struct {
	ID, Sign string
	Passkey  any // For the browser. Nil if it has none to ask for here.
}

type question struct {
	Question
	clientID string
	purpose  Purpose
	site     Site
	browser  *webauthn.SessionData
	until    time.Time
}

// Proof is what somebody sent to prove that the owner holds a login.
type Proof struct {
	Way                Way
	Code, ChallengeID  string
	KeyID              string
	Signature          string
	Credential         json.RawMessage
	PublicKey, KeyName string // Only for a new key.
}

// Proven says how it was proven, and what follows.
type Proven struct {
	Way      Way
	Lasts    time.Duration
	Recovery []byte // The hash of the recovery code that is used up now, or nil.
}

// Ask makes a question for a login. name is what the browser shows for it.
func (s *Set) Ask(clientID, name string, purpose Purpose, at Site) (Question, error) {
	q := question{
		Question: Question{ID: "rch_" + strings.ToLower(rand.Text()), Sign: strings.Join([]string{"aetherrf-root", string(purpose), clientID, rand.Text()}, ":")},
		clientID: clientID, purpose: purpose, site: at, until: time.Now().Add(AnswerFor),
	}
	if at.Name != "" {
		var err error
		if q.Passkey, q.browser, err = at.ask(person{clientID, name, s.passkeys(clientID, at)}, purpose); err != nil {
			return q.Question, err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.forgetOld()
	s.asked = append(keepFew(s.asked, perLogin, func(o question) bool { return o.clientID == clientID }), q)
	return q.Question, nil
}

// take gives out a question once.
func (s *Set) take(clientID, id string, purpose Purpose) (question, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.forgetOld()
	i := slices.IndexFunc(s.asked, func(q question) bool { return q.ID == id && q.clientID == clientID })
	if i < 0 {
		return question{}, authority.WrongState("this challenge was used, or is over. Ask for a new one")
	}
	q := s.asked[i]
	s.asked = slices.Delete(s.asked, i, i+1)
	if q.purpose != purpose {
		return q, authority.WrongState("this challenge was for something else. Ask for a new one")
	}
	return q, nil
}

var errWrong = authority.Forbidden("this does not prove that the owner holds this login")

// Check judges a proof of a login. wrong is how many wrong ones came in a row, if this is one of them.
func (s *Set) Check(clientID string, p Proof) (proven Proven, wrong int, err error) {
	if p.Way == Code {
		proven, err = s.checkCode(p.Code)
	} else {
		proven, err = Proven{Way: p.Way, Lasts: Usual}, s.checkKey(clientID, p)
	}
	if errors.Is(err, errWrong) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.wrong[clientID]++
		wrong = s.wrong[clientID]
	}
	return proven, wrong, err
}

func (s *Set) checkCode(code string) (Proven, error) {
	now, hash := time.Now(), string(hashCode(code))
	s.mu.Lock()
	defer s.mu.Unlock()
	s.forgetOld()
	// One from the station never waits, so that nobody with a copied login can keep its owner out.
	if i := slices.IndexFunc(s.setup, func(c setupCode) bool { return c.hash == hash }); i >= 0 {
		lasts := s.setup[i].sessionLasts
		s.setup = slices.Delete(s.setup, i, i+1)
		return Proven{Way: Code, Lasts: lasts}, nil
	}
	if wait := s.codes.next.Sub(now); wait > 0 {
		return Proven{}, tooMany(wait)
	}
	if s.recovery[hash] {
		return Proven{Way: Code, Lasts: Usual, Recovery: []byte(hash)}, nil
	}
	s.codes.wrong++
	if over := s.codes.wrong - freeAttempts; over >= 0 {
		s.codes.next = now.Add(min(time.Second<<min(over, 10), longestWait))
	}
	return Proven{}, errWrong
}

func (s *Set) checkKey(clientID string, p Proof) error {
	q, err := s.take(clientID, p.ChallengeID, Unlock)
	if err != nil {
		return err
	}
	if p.Way == Passkey {
		if q.browser == nil || !q.site.used(person{clientID, "", s.passkeys(clientID, q.site)}, *q.browser, p.Credential) {
			return errWrong
		}
		return nil
	}
	for _, k := range s.Keys() {
		if k.ID == p.KeyID && k.ClientID == clientID && k.Kind == DeviceKey {
			public, err := devicePublic(k.Data)
			if err == nil && signed(public, q.Sign, p.Signature) {
				return nil
			}
		}
	}
	return errWrong
}

// NewKey checks a key that a login wants to keep. Its ID, name and time are the caller's to fill in.
func (s *Set) NewKey(clientID string, p Proof) (Key, error) {
	q, err := s.take(clientID, p.ChallengeID, Enroll)
	if err != nil {
		return Key{}, err
	}
	k := Key{ClientID: clientID, Kind: p.Way}
	if p.Way == Passkey {
		if q.browser == nil {
			return k, authority.WrongState("a browser can make no passkey at this address")
		}
		k.Address = q.site.Name
		k.Data, err = q.site.made(person{clientID, "", nil}, *q.browser, p.Credential)
		return k, err
	}
	if k.Data, err = base64.StdEncoding.DecodeString(p.PublicKey); err != nil {
		return k, authority.Invalid("public_key must be standard base64")
	}
	public, err := devicePublic(k.Data)
	if err != nil {
		return k, err
	}
	if !signed(public, q.Sign, p.Signature) {
		return k, authority.Invalid("the signature does not belong to this key and challenge")
	}
	return k, nil
}

func devicePublic(der []byte) (*ecdsa.PublicKey, error) {
	parsed, err := x509.ParsePKIXPublicKey(der)
	public, ok := parsed.(*ecdsa.PublicKey)
	if err != nil || !ok || public.Curve != elliptic.P256() {
		return nil, authority.Invalid("public_key must be a P-256 key as SubjectPublicKeyInfo")
	}
	return public, nil
}

func signed(public *ecdsa.PublicKey, text, signature string) bool {
	raw, err := base64.StdEncoding.DecodeString(signature)
	sum := sha256.Sum256([]byte(text))
	return err == nil && ecdsa.VerifyASN1(public, sum[:], raw)
}

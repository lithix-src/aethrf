// Package authority decides who may do what. It is pure: it knows the matrix in
// docs/specs/AUTH_MATRIX.md, and nothing about HTTP, storage or schedules.
package authority

import (
	"crypto/rand"
	"crypto/sha256"
	"slices"
	"strings"
)

// Kind is a kind of caller.
type Kind string

// The kinds of caller. Every kind but Agent is also a kind of enrolled client.
const (
	Owner      Kind = "owner"
	Broker     Kind = "broker"
	Standalone Kind = "standalone"
	Agent      Kind = "agent"
)

// Scope is a right that an enrollment or a grant can carry. No scope is administrative.
type Scope string

// Every scope there is.
const (
	Observe          Scope = "observe"
	Submit           Scope = "submit"
	Cancel           Scope = "cancel"
	OverrideRFParams Scope = "override_rf_params"
)

// Scopes lists every scope in the contract.
var Scopes = []Scope{Observe, Submit, Cancel, OverrideRFParams}

// Action is what an operation needs. Each operation in the contract has exactly one.
type Action int

// Actions, by tier.
const (
	Public     Action = iota // Anyone, without a credential.
	Read                     // observe
	SubmitJob                // operate
	CancelJob                // operate
	Delegate                 // operate: mint, read and revoke grants
	Administer               // admin
)

// SocketClientID stands for the owner's local socket where a client ID is needed.
const SocketClientID = "owner"

// Attribution says on whose behalf work is done. It always comes from a credential.
type Attribution struct {
	ClientID, GrantID, AgentID, TeamID, RunID string
}

// Principal is an authenticated caller.
type Principal struct {
	Kind Kind
	Attribution
	Scopes   []Scope
	Profiles []string
	// Local is true only for the station's own socket.
	Local bool
}

// SocketOwner is whoever can open the station's socket.
func SocketOwner() Principal {
	return Principal{Kind: Owner, Attribution: Attribution{ClientID: SocketClientID}, Local: true}
}

// Has reports whether p holds a scope. An owner holds all of them.
func (p Principal) Has(s Scope) bool { return p.Kind == Owner || slices.Contains(p.Scopes, s) }

// MayUse reports whether p may use a profile, or delegate it.
func (p Principal) MayUse(profile string) bool {
	return p.Kind == Owner || slices.Contains(p.Profiles, profile)
}

// May reports whether p may attempt an action. Which resources it applies to, and with
// which settings, is decided per request.
func (p Principal) May(a Action) bool {
	switch a {
	case Public:
		return true
	case Read:
		return p.Has(Observe)
	case SubmitJob:
		return p.Kind != Broker && p.Has(Submit)
	case CancelJob:
		return p.Kind == Broker || p.Has(Cancel)
	case Delegate:
		return p.Kind == Owner || p.Kind == Broker
	default:
		return p.Kind == Owner
	}
}

// Sees reports whether p may know about work done on behalf of a: everything for an
// owner, its own run for an agent, and its own clients' work for the others.
func (p Principal) Sees(a Attribution) bool {
	switch p.Kind {
	case Owner:
		return true
	case Agent:
		return a.ClientID == p.ClientID && a.RunID == p.RunID
	default:
		return a.ClientID == p.ClientID
	}
}

// Owns reports whether p may stop work done on behalf of a. A broker owns what its
// grants do, but one agent does not own the work of another in the same run.
func (p Principal) Owns(a Attribution) bool {
	return p.Sees(a) && (p.Kind != Agent || a.GrantID == p.GrantID)
}

// ID separates one principal's idempotency keys from another's.
func (p Principal) ID() string {
	if p.GrantID != "" {
		return p.GrantID
	}
	return p.ClientID
}

// NewSecret returns a random credential with at least 128 bits of entropy, and the hash
// that the station keeps instead of it.
func NewSecret(prefix string) (secret string, hash []byte) {
	secret = prefix + "_" + strings.ToLower(rand.Text())
	return secret, Hash(secret)
}

// Hash is what the station stores of a credential. A plain hash is enough because the
// credential is random, not a password that someone could guess.
func Hash(secret string) []byte {
	h := sha256.Sum256([]byte(secret))
	return h[:]
}

// Refusal is a decision not to do something. Code is one of the contract's codes.
type Refusal struct{ Code, Detail string }

func (r *Refusal) Error() string { return r.Code + ": " + r.Detail }

// Forbidden refuses something the caller has no right to.
func Forbidden(detail string) error { return &Refusal{Code: "forbidden", Detail: detail} }

// Invalid refuses a request that makes no sense on this station.
func Invalid(detail string) error { return &Refusal{Code: "invalid_parameter", Detail: detail} }

// WrongState refuses something the resource's state does not allow.
func WrongState(detail string) error { return &Refusal{Code: "invalid_state", Detail: detail} }

// Package authority decides who may do what. It is pure: it knows the matrix in
// docs/specs/AUTH_MATRIX.md, and nothing about HTTP, storage or schedules.
package authority

import (
	"crypto/rand"
	"crypto/sha256"
	"slices"
	"strings"

	"github.com/lithix-src/aetherrf/internal/finder"
)

// Kind is a kind of caller.
type Kind string

// The kinds of caller. Every kind but Agent and Code is also a kind of enrolled client. A Code is a one-time code,
// which can do nothing but give its login a secret.
const (
	Owner      Kind = "owner"
	Broker     Kind = "broker"
	Standalone Kind = "standalone"
	Agent      Kind = "agent"
	Code       Kind = "code"
)

// Scope is a right that an enrollment can carry, and in most cases a grant too.
type Scope string

// Every scope there is. Audit and Manage cannot be delegated in a grant.
const (
	Observe          Scope = "observe"
	Submit           Scope = "submit"
	Cancel           Scope = "cancel"
	OverrideRFParams Scope = "override_rf_params"
	// Live allows holding the receiver until told otherwise. No level includes it.
	Live   Scope = "live"
	Audit  Scope = "audit"
	Manage Scope = "manage"
	// Discuss allows asking the owner's model. No level includes it, and no grant carries it.
	Discuss Scope = "discuss"
	// Arrange allows changing what the first page shows. No level includes it.
	Arrange Scope = "arrange"
	// Locate allows knowing where the people who use the station are. No level includes it.
	Locate Scope = "locate"
	// Report allows saying what another source than the station's radios found. No level includes it.
	Report Scope = "report"
)

// GrantScopes are the scopes a grant can carry, and ClientScopes those an enrolled
// client can.
var (
	GrantScopes  = []Scope{Observe, Submit, Cancel, OverrideRFParams, Live, Arrange, Locate, Report}
	ClientScopes = append([]Scope{Audit, Manage, Discuss}, GrantScopes...)
)

// Action is what an operation needs. Each operation in the contract has exactly one.
type Action int

// Actions, by tier.
const (
	Public         Action = iota // Anyone, without a credential.
	Read                         // observe
	SubmitJob                    // operate
	CancelJob                    // operate
	SteerLive                    // operate: finish a live session, or record in it
	Delegate                     // operate: mint, read and revoke grants
	Converse                     // operate: ask the owner's model
	Entrust                      // operate: let the owner's model scan while it answers
	Interpret                    // operate: keep a text, or an answer of the owner's model, with a record
	ArrangePage                  // operate: change what the first page shows
	ReadPlace                    // operate: know where we are
	SharePlace                   // operate: say where we are, or have it forgotten
	ReportMesh                   // operate: take part as a source of the mesh
	DescribeDevice               // operate: say what device the login is on
	AskPhone                     // operate: ask one of the owner's phones for something
	EndOwnLogin                  // operate: end the login that asks
	UseCode                      // operate: swap a one-time code for a secret of one's own
	Unlock                       // operate: prove that the owner holds this login
	Inspect                      // admin, with audit
	ManageStation                // admin, with manage
	StopAll                      // admin: the emergency stop, which waits for no proof
	Administer                   // admin, owners only
)

// SocketClientID stands for the owner's local socket where a client ID is needed.
const SocketClientID = "owner"

// Attribution says on whose behalf work is done. It always comes from a credential.
type Attribution struct {
	ClientID, GrantID, AgentID, TeamID, RunID string
}

// Caller reports whether a and b were asked for by the same one: the same client and, for agents,
// the same grant.
func (a Attribution) Caller(b Attribution) bool {
	return a.ClientID == b.ClientID && a.GrantID == b.GrantID
}

// Principal is an authenticated caller.
type Principal struct {
	Kind Kind
	Attribution
	Scopes   []Scope
	Profiles []string
	// Local is true only for the station's own socket.
	Local bool
	// Locked is true if this login has an owner's rights only after somebody proved who they are. Root is then the ID of
	// the session that unlocked it. See internal/root.
	Locked bool
	Root   string
}

// Rooted reports whether p may change how root is proven: somebody at the station, or who has proven it.
func (p Principal) Rooted() bool { return p.Local || p.Root != "" }

// SocketOwner is whoever can open the station's socket.
func SocketOwner() Principal {
	return Principal{Kind: Owner, Attribution: Attribution{ClientID: SocketClientID}, Local: true}
}

// Has reports whether p holds a scope. An owner holds all of them.
func (p Principal) Has(s Scope) bool { return p.Kind == Owner || slices.Contains(p.Scopes, s) }

// MayUse reports whether p may use a profile, or delegate it. "finder" in its list stands
// for every built-in recipe.
func (p Principal) MayUse(profile string) bool {
	return p.Kind == Owner || slices.Contains(p.Profiles, profile) ||
		finder.Reserved(profile) && slices.Contains(p.Profiles, finder.All)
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
	case SteerLive:
		return p.Has(Live)
	case Delegate:
		return p.Kind == Owner || p.Kind == Broker
	case Converse:
		return p.Has(Observe) && p.Has(Discuss)
	case Entrust:
		// Also a broker, which never scans itself: it may give such a grant to any agent.
		return p.Kind != Agent && p.Has(Submit)
	case Interpret:
		return p.May(SubmitJob) || p.May(Converse)
	case ArrangePage:
		return p.Has(Arrange)
	case ReadPlace:
		return p.Has(Locate)
	case SharePlace:
		return p.Kind != Agent && p.Kind != Broker && p.Has(Locate)
	case ReportMesh:
		return p.Kind != Broker && p.Has(Report)
	case DescribeDevice:
		return p.Kind != Broker && p.Kind != Agent && !p.Local && p.Has(Report)
	case AskPhone:
		return p.Kind == Owner // A phone is personal. It needs no root, so that somebody who is away can ask it.
	case EndOwnLogin:
		return p.Kind != Agent && p.Kind != Code && !p.Local
	case UseCode:
		return p.Kind == Code
	case Unlock:
		return p.Kind == Owner || p.Kind == Standalone
	case StopAll:
		return p.Kind == Owner || p.Locked
	case Inspect:
		return p.Has(Audit)
	case ManageStation:
		return p.Has(Manage)
	default:
		return p.Kind == Owner && !p.Locked
	}
}

// Reading is p with nothing but the right to read, for a model that answers p. It sees what
// p sees, and no more.
func (p Principal) Reading() Principal {
	scopes := []Scope{Observe}
	if p.SeesAll() {
		scopes = append(scopes, Audit)
	}
	return Principal{Kind: Standalone, Attribution: p.Attribution, Scopes: scopes, Profiles: p.Profiles, Local: p.Local}
}

// Arranging is p with the right to change the first page, which the caller has checked, and no other
// that changes anything. It is for the owner's model while it answers p.
func (p Principal) Arranging(agent, run string) Principal {
	out := p.Reading()
	out.Scopes = append(out.Scopes, Arrange)
	out.AgentID, out.RunID = agent, run
	return out
}

// Locating is p with the right to know where we are, which the caller has checked, for the owner's
// model while it answers p.
func (p Principal) Locating() Principal {
	out := p.Reading()
	out.Scopes = append(out.Scopes, Locate)
	return out
}

// SeesAll reports whether p may know about everyone's work.
func (p Principal) SeesAll() bool { return p.Has(Audit) }

// Sees reports whether p may know about work done on behalf of a: everything for an
// owner or an auditor, its own run for an agent, and its own work for the others.
func (p Principal) Sees(a Attribution) bool {
	return p.SeesAll() || a.ClientID == p.ClientID && (p.Kind != Agent || a.RunID == p.RunID)
}

// Owns reports whether p may stop work done on behalf of a. A broker owns what its
// grants do, but one agent does not own the work of another in the same run. Seeing
// everything does not make it one's own.
func (p Principal) Owns(a Attribution) bool {
	return p.Kind == Owner || a.ClientID == p.ClientID && (p.Kind != Agent || a.GrantID == p.GrantID)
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

// Refusal is a decision not to do something. Code is one of the contract's codes, and Reason
// is empty if the code says enough.
type Refusal struct{ Code, Reason, Detail string }

func (r *Refusal) Error() string { return r.Code + ": " + r.Detail }

// Forbidden refuses something the caller has no right to.
func Forbidden(detail string) error { return &Refusal{Code: "forbidden", Detail: detail} }

// NotYet refuses what p could do with root, or else what it has no right to.
func NotYet(p Principal, detail string) error {
	if p.Locked {
		return RootNeeded()
	}
	return Forbidden(detail)
}

// RootNeeded refuses something until somebody proves that the owner holds this login.
func RootNeeded() error {
	return &Refusal{Code: "root_needed", Detail: "this needs root. Unlock it with your fingerprint or a code, and ask again"}
}

// Invalid refuses a request that makes no sense on this station.
func Invalid(detail string) error { return &Refusal{Code: "invalid_parameter", Detail: detail} }

// WrongState refuses something the resource's state does not allow.
func WrongState(detail string) error { return &Refusal{Code: "invalid_state", Detail: detail} }

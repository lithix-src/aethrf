package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/channels"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/dashboard"
	"github.com/lithix-src/aetherrf/internal/discuss"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/mesh"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/refresh"
	"github.com/lithix-src/aetherrf/internal/root"
	"github.com/lithix-src/aetherrf/internal/toolservers"
	"github.com/lithix-src/aetherrf/internal/whereabouts"
)

// Control changes what the station does. Every method checks again that the caller's
// credential is still valid, and applies the rules that depend on the request.
type Control interface {
	// Submit commissions a job. replayed is true if the key had already done so.
	Submit(ctx context.Context, p authority.Principal, key string, r JobRequest) (j journal.Job, replayed bool, err error)
	Cancel(ctx context.Context, p authority.Principal, jobID string) (journal.Job, error)
	// Finish ends a live session and keeps what it measured.
	Finish(ctx context.Context, p authority.Principal, jobID string) (journal.Job, error)
	// SetRecording starts or stops keeping the sound of a live session.
	SetRecording(ctx context.Context, p authority.Principal, jobID string, on bool) error
	// Mint creates a grant. The token is empty if the key had already done so.
	Mint(ctx context.Context, p authority.Principal, key string, r GrantRequest) (g journal.Grant, token string, err error)
	RevokeGrant(ctx context.Context, p authority.Principal, grantID string) (journal.Grant, error)
	Enroll(ctx context.Context, p authority.Principal, c journal.Client, oneTime bool) (enrolled journal.Client, secret string, err error)
	// UseCode gives the client of a one-time code the secret with this hash.
	UseCode(ctx context.Context, p authority.Principal, hash []byte) (journal.Client, error)
	// AskRoot makes the question that a key signs to prove root, or to become a key.
	AskRoot(ctx context.Context, p authority.Principal, purpose root.Purpose, at root.Site) (root.Question, error)
	// UnlockRoot returns the token, which is nowhere else.
	UnlockRoot(ctx context.Context, p authority.Principal, proof root.Proof) (one root.Session, token string, err error)
	LockRoot(ctx context.Context, p authority.Principal) error
	// These change how root is proven, which takes root itself.
	TurnOnRoot(ctx context.Context, p authority.Principal) error
	ResetRoot(ctx context.Context, p authority.Principal) error
	MakeSetupCode(ctx context.Context, p authority.Principal, day bool) (code string, until time.Time, err error)
	MakeRecoveryCodes(ctx context.Context, p authority.Principal, replace bool) ([]string, error)
	AddRootKey(ctx context.Context, p authority.Principal, proof root.Proof) (root.Key, error)
	RemoveRootKey(ctx context.Context, p authority.Principal, id string) error
	EndRootSession(ctx context.Context, p authority.Principal, id string) error
	RevokeClient(ctx context.Context, p authority.Principal, clientID string) (journal.Client, error)
	PutDuty(ctx context.Context, p authority.Principal, d config.Duty) error
	RetireDuty(ctx context.Context, p authority.Principal, dutyID string) error
	// SetRetention changes how long records are kept, but not how often that is checked. A
	// zero limit for sound leaves it as it is.
	SetRetention(ctx context.Context, p authority.Principal, keep config.Retention) error
	// PutProfile saves a custom recipe, unless something that must not change uses it.
	PutProfile(ctx context.Context, p authority.Principal, recipe profile.Profile) error
	RemoveProfile(ctx context.Context, p authority.Principal, profileID string) error
	SetUI(ctx context.Context, p authority.Principal, ui config.UI) error
	// SetVoice turns speech on or off, and forget deletes its voices.
	SetVoice(ctx context.Context, p authority.Principal, on, forget bool) error
	// SetAgentAccess turns the MCP endpoint on or off.
	SetAgentAccess(ctx context.Context, p authority.Principal, on bool) error
	// SetLimits replaces the size and the limits that differ from it. What runs keeps its own.
	SetLimits(ctx context.Context, p authority.Principal, to limits.Settings) error
	// SetResearch chooses where on the internet the local agent may search.
	SetResearch(ctx context.Context, p authority.Principal, on []string) error
	// ExpectReceiver names the only HackRF that is accepted from now on.
	ExpectReceiver(ctx context.Context, p authority.Principal, serial string) error
	// PutReceiver registers one more radio, or changes its name or its antenna, which stays as it
	// is if none is given. It does not use the radio.
	PutReceiver(ctx context.Context, p authority.Principal, r journal.Radio, key radios.Key, antenna *finder.Antenna) error
	RemoveReceiver(ctx context.Context, p authority.Principal, id string) error
	// RestartReceiver restarts a HackRF and waits until it is back. left says why it is not.
	RestartReceiver(ctx context.Context, p authority.Principal, id string) (left *evidence.Fault, err error)
	SetHardwareDefaults(ctx context.Context, p authority.Principal, g profile.Gains) error
	// SetAntenna notes which antenna is connected. Reception is judged afresh from then on.
	SetAntenna(ctx context.Context, p authority.Principal, a finder.Antenna) error
	// StartDiscovery listens for a remote that the owner presses. declined says why it does not.
	StartDiscovery(ctx context.Context, p authority.Principal, frequencyHz int64) (d Discovery, declined string, err error)
	Discovery(ctx context.Context, p authority.Principal) (Discovery, error)
	StopDiscovery(ctx context.Context, p authority.Principal) (Discovery, error)
	// RegisterDevice keeps the remote that a discovery found, with its code.
	RegisterDevice(ctx context.Context, p authority.Principal, discoveryID, name string) (journal.Device, error)
	RemoveDevice(ctx context.Context, p authority.Principal, deviceID string) error
	// KeepChannel keeps a broadcast in the list of channels, and ForgetChannel no longer.
	KeepChannel(ctx context.Context, p authority.Principal, c channels.Kept) error
	ForgetChannel(ctx context.Context, p authority.Principal, hz int64) error
	// StartRefresh looks at everything of these kinds, or of all of them. started is false if a round runs
	// already, and declined says why there is none.
	StartRefresh(ctx context.Context, p authority.Principal, kinds []refresh.Kind, moved bool) (started bool, declined string, err error)
	StopRefresh(ctx context.Context, p authority.Principal) error
	// SetRefresh chooses how often the station does so by itself.
	SetRefresh(ctx context.Context, p authority.Principal, every time.Duration) error
	// PutReview keeps that someone looked at a highlight. It never changes the record.
	PutReview(ctx context.Context, p authority.Principal, v journal.Review) (journal.Review, error)
	// RemoveReviews takes back the reviews that hold for one highlight of a record.
	RemoveReviews(ctx context.Context, p authority.Principal, observationID, highlightID string, all []journal.Review) error
	// DeleteRecording and DeleteVideo delete what was recorded for good. The record stays.
	DeleteRecording(ctx context.Context, p authority.Principal, id string) error
	DeleteVideo(ctx context.Context, p authority.Principal, id string) error
	// Interpret keeps what someone made of a record, next to it. added is false if it was kept before.
	Interpret(ctx context.Context, p authority.Principal, v journal.Interpretation) (out journal.Interpretation, added bool, err error)
	RemoveInterpretation(ctx context.Context, p authority.Principal, v journal.Interpretation) error
	// Arrange changes what the first page shows. The caller has checked that every panel fits.
	Arrange(ctx context.Context, p authority.Principal, v dashboard.View) error
	// StepBack shows the view before, and ShowUsualPage none.
	StepBack(ctx context.Context, p authority.Principal) error
	ShowUsualPage(ctx context.Context, p authority.Principal) error
	// KeepNote has the local agent remember a text for p. added is false if it is there already.
	KeepNote(ctx context.Context, p authority.Principal, text string) (n journal.Note, added bool, err error)
	ChangeNote(ctx context.Context, p authority.Principal, id, text string) (journal.Note, error)
	ForgetNote(ctx context.Context, p authority.Principal, id string) error
	ForgetNotes(ctx context.Context, p authority.Principal) error
	// SharePlace says where we are, and ForgetPlace that nobody should know any more.
	SharePlace(ctx context.Context, p authority.Principal, at whereabouts.Place) error
	ForgetPlace(ctx context.Context, p authority.Principal) error
	// JoinMesh lets a source take part, ReportFindings keeps what it found, and LeaveMesh deletes all of that.
	JoinMesh(ctx context.Context, p authority.Principal, id, name, kind string, simulated bool) (mesh.Source, error)
	ReportFindings(ctx context.Context, p authority.Principal, id string, foundAt time.Time, place *whereabouts.Point, found []mesh.Finding) (mesh.Source, error)
	LeaveMesh(ctx context.Context, p authority.Principal, id string) error
	// AddPerson adds someone who may be asked where they are. It asks nobody.
	AddPerson(ctx context.Context, p authority.Principal, name, number string) (whereabouts.Person, error)
	RemovePerson(ctx context.Context, p authority.Principal, id string) error
	// AskPerson makes the link that an owner sends them, and EndLink ends it.
	AskPerson(ctx context.Context, p authority.Principal, id, from string, long time.Duration) (url string, stale time.Time, err error)
	EndLink(ctx context.Context, p authority.Principal, id string) error
	// TestConnection starts to find out whether a configured model can be used.
	TestConnection(ctx context.Context, p authority.Principal, name string) (models.State, error)
	// OfferedModels connects to the server and asks. A failure to do so is in the list.
	OfferedModels(ctx context.Context, p authority.Principal, name string) (models.List, error)
	// Discussions answers questions with the owner's model. It never uses the receiver.
	Discussions() *discuss.Engine
	// SearchModels asks one address, or the usual ones of a program, and keeps nothing.
	SearchModels(ctx context.Context, p authority.Principal, program, address string) []models.Tried
	SetConnection(ctx context.Context, p authority.Principal, name, address, model string) (models.State, error)
	ForgetConnection(ctx context.Context, p authority.Principal, name string) error
	ChooseModel(ctx context.Context, p authority.Principal, name, model string) (models.State, error)
	// PutToolServer registers a program of the owner's, or changes it. A nil token stays as it is.
	PutToolServer(ctx context.Context, p authority.Principal, s toolservers.Server, token *config.Secret) (toolservers.Server, error)
	RemoveToolServer(ctx context.Context, p authority.Principal, name string) error
	// LookAtToolServer connects to it. A failure to do so is in the answer.
	LookAtToolServer(ctx context.Context, p authority.Principal, name string) (toolservers.Server, error)
	ChooseTools(ctx context.Context, p authority.Principal, name string, uses map[string]string) (toolservers.Server, error)
	Hold(ctx context.Context, p authority.Principal) error
	Release(ctx context.Context, p authority.Principal) error
}

// JobRequest asks for one observation.
type JobRequest struct {
	ProfileID   string
	StartWithin time.Duration
	ParentJobID string
	Overrides   *profile.Overrides
	// ReceiverID is the only radio that may do it. It is left out of the fingerprint if empty, so
	// that keys from before there were several radios keep their meaning.
	ReceiverID string `json:",omitempty"`
	// InterpretationID is what recommended the scan. Naming it approves that.
	InterpretationID string `json:",omitempty"`
}

// GrantRequest asks for a grant. Scopes and profiles are sorted.
type GrantRequest struct {
	AgentID, TeamID, RunID string
	Scopes                 []authority.Scope
	Profiles               []string
	TTL                    time.Duration
	MaxJobs                int64
}

// bearer identifies the caller of the network API by its credential.
func (s *Server) bearer(r *http.Request) (authority.Principal, error) {
	scheme, secret, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	if !strings.EqualFold(scheme, "Bearer") || secret == "" {
		s.log.Write(logs.LoginRefused, logs.Fields{Path: r.Pattern, Reason: "no_login"})
		return authority.Principal{}, journal.ErrUnauthenticated
	}
	now := s.source.Live().NowMS
	p, err := s.journal.Authenticate(r.Context(), authority.Hash(secret), now)
	if err == nil && p.Kind != authority.Agent && p.Kind != authority.Code {
		s.used.note(p.ClientID, now)
	}
	if errors.Is(err, journal.ErrUnauthenticated) {
		s.log.Write(logs.LoginRefused, logs.Fields{Path: r.Pattern, Reason: "not_valid"})
	}
	return p, err
}

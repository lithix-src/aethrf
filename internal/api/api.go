// Package api serves the station's HTTP contract (api/openapi.yaml).
//
// Read operations get the journal and a snapshot of live state, and nothing else. Only
// operate and admin operations can reach Control. The package has no reference to a
// receiver and must not get one: tests/arch checks its imports.
package api

import (
	"compress/gzip"
	"encoding/json"
	"maps"
	"net/http"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/library"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/live"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/mesh"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/packed"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/refresh"
	"github.com/lithix-src/aetherrf/internal/research"
	"github.com/lithix-src/aetherrf/internal/root"
	"github.com/lithix-src/aetherrf/internal/speech"
	"github.com/lithix-src/aetherrf/internal/toolservers"
	"github.com/lithix-src/aetherrf/internal/whereabouts"
)

// Live is a snapshot of what the station is doing.
type Live struct {
	NowMS         int64
	SessionID     string
	StartedMS     int64
	HeartbeatMS   int64
	Radios        []Radio // Main first. There is always that one.
	JournalDetail string  // Empty while the journal is healthy.
	HeldSinceMS   int64   // Zero unless an emergency stop is in force.
	Retention     config.Retention
	Recipes       []profile.Profile // Custom ones only.
	UI            config.UI
	AgentAccess   bool // Whether agents can use the MCP endpoint.
	Limits        limits.Settings
	Decoding      int   // How many decoders are at work.
	MovedMS       int64 // Since when the station is at this place, or 0.
	Refresh       Refresh
	DashboardView string // The ID of the view on the first page. Empty for the usual page.
}

// Refresh is how the station keeps itself current.
type Refresh struct {
	Every  time.Duration // 0 is never.
	NextMS int64         // When it looks by itself again, or 0.
	Round  *refresh.Round
}

// Receiver is what a radio is doing.
type Receiver struct {
	State       string
	Reason      string
	Detail      string
	SinceMS     int64
	Serial      string
	ActiveJobID string
	// Expected is the only serial that is accepted, and Found the one that was refused.
	Expected, Found string
	// SweepsTotal is zero unless a job is running.
	SweepsDone, SweepsTotal int
	// StopRequested is true until a receiver that was told to stop has returned.
	StopRequested bool
	GivesWay      bool       // What runs is a step of a refresh, which stops for any request.
	Receiving     *Receiving // Nil unless others can join what it does.
}

// Source provides live state. Asking for it never touches hardware.
type Source interface {
	Live() Live
	// Session returns what can be watched of a job, or nil if there is nothing.
	Session(jobID string) *live.Session
	// Connected lists the radios that the system knows. It opens none of them.
	Connected() ([]radios.Found, error)
	// Connections lists the models that the owner configured. It connects to nothing.
	Connections() []models.State
	// Speech is how the station hears and speaks. It touches no radio.
	Speech() *speech.Set
	// Place is where we are, if someone shared it.
	Place() (whereabouts.Place, bool)
	// Sources are what takes part beside the station's own radios, with what they found.
	Sources() []mesh.Source
	// People are those who may be asked where they are. Door says whether a link of theirs leads here.
	People() []whereabouts.Person
	Door() string
	// Root knows who has unlocked an owner's rights.
	Root() *root.Set
	// Research knows where on the internet the local agent may search. The API never searches.
	Research() *research.Set
	// ToolServers are programs of the owner's, without their tokens. UsableTools are those of
	// their tools that the local agent has when p asks.
	ToolServers() []toolservers.Server
	UsableTools(p authority.Principal) []toolservers.Offer
}

// Server handles requests.
type Server struct {
	cfg     config.Config
	version string
	journal *journal.Reader
	source  Source
	log     *logs.Log
	library library.Library
	routes  map[string]map[string]route
	used    lastUse
	usual   compared
	fresh   remembered
}

// New returns a server for the whole contract.
func New(cfg config.Config, version string, r *journal.Reader, src Source, ctl Control, log *logs.Log) *Server {
	s := &Server{cfg: cfg, version: version, journal: r, source: src, log: log, library: library.With(cfg.Library)}
	o := operations{s, ctl}
	s.routes = map[string]map[string]route{
		"/v1/health":                         {"GET": {authority.Public, anyone(s.health)}},
		"/v1/station":                        {"GET": {authority.Read, anyone(s.station)}},
		"/v1/capabilities":                   {"GET": {authority.Read, anyone(s.capabilities)}},
		"/v1/outputs":                        {"GET": {authority.Read, s.outputs}},
		"/v1/profiles":                       {"GET": {authority.Read, anyone(s.profiles)}},
		"/v1/profiles/{profile_id}/estimate": {"GET": {authority.Read, anyone(s.estimate)}},
		"/v1/spectra":                        {"GET": {authority.Read, anyone(s.spectra)}},
		"/v1/positions":                      {"GET": {authority.Read, anyone(s.positions)}},
		"/v1/finder":                         {"GET": {authority.Read, anyone(s.finder)}},
		"/v1/admin/antenna":                  {"PUT": {authority.ManageStation, o.putAntenna}},
		"/v1/receivers":                      {"GET": {authority.Read, s.receivers}},
		"/v1/together":                       {"GET": {authority.Read, s.together}},
		"/v1/admin/receivers/connected":      {"GET": {authority.Inspect, anyone(s.connectedReceivers)}},
		"/v1/admin/receivers/{receiver_id}":  {"PUT": {authority.ManageStation, o.putRadio}, "DELETE": {authority.ManageStation, o.deleteRadio}},
		"/v1/admin/receivers/{receiver_id}/restart": {"POST": {authority.ManageStation, o.restartRadio}},
		"/v1/admin/receiver":                        {"PUT": {authority.ManageStation, o.putReceiver}},
		"/v1/duties":                                {"GET": {authority.Read, anyone(s.duties)}},
		"/v1/coverage":                              {"GET": {authority.Read, anyone(s.coverage)}},
		"/v1/observations":                          {"GET": {authority.Read, anyone(s.observations)}},
		"/v1/observations/{observation_id}":         {"GET": {authority.Read, anyone(s.observation)}},
		"/v1/me":                                    {"GET": {authority.Read, s.me}},
		"/v1/me/revoke":                             {"POST": {authority.EndOwnLogin, o.endOwnLogin}},
		"/v1/me/secret":                             {"POST": {authority.UseCode, o.useCode}},
		"/v1/observations/{observation_id}/spectrum":                            {"GET": {authority.Read, anyone(s.spectrum)}},
		"/v1/observations/{observation_id}/diff":                                {"GET": {authority.Read, anyone(s.diff)}},
		"/v1/observations/{observation_id}/changes":                             {"GET": {authority.Read, anyone(s.changes)}},
		"/v1/observations/{observation_id}/aircraft":                            {"GET": {authority.Read, anyone(s.readings(bands.ReadAircraft))}},
		"/v1/observations/{observation_id}/ships":                               {"GET": {authority.Read, anyone(s.readings(bands.ReadShips))}},
		"/v1/observations/{observation_id}/devices":                             {"GET": {authority.Read, anyone(s.readings(bands.ReadDevices))}},
		"/v1/observations/{observation_id}/highlights":                          {"GET": {authority.Read, anyone(s.highlights)}},
		"/v1/observations/{observation_id}/interpretations":                     {"GET": {authority.Read, s.interpretations}, "POST": {authority.Interpret, o.interpret}},
		"/v1/observations/{observation_id}/interpretations/{interpretation_id}": {"DELETE": {authority.Interpret, o.removeInterpretation}},
		"/v1/observations/{observation_id}/spectrum/outline":                    {"GET": {authority.Read, anyone(s.outline)}},
		"/v1/frequencies/{frequency_hz}":                                        {"GET": {authority.Read, anyone(s.explain)}},
		"/v1/frequencies/{frequency_hz}/levels":                                 {"GET": {authority.Read, anyone(s.levels)}},
		"/v1/refresh":                                                           {"GET": {authority.Read, s.refresh}, "POST": {authority.SubmitJob, o.startRefresh}, "DELETE": {authority.SubmitJob, o.stopRefresh}},
		"/v1/admin/refresh":                                                     {"PUT": {authority.ManageStation, o.setRefresh}},
		"/v1/channels":                                                          {"GET": {authority.Read, anyone(s.channels)}},
		"/v1/admin/channels/{frequency_hz}":                                     {"PUT": {authority.ManageStation, o.keepChannel}, "DELETE": {authority.ManageStation, o.forgetChannel}},
		"/v1/signals":                                                           {"GET": {authority.Read, anyone(s.strongest)}},
		"/v1/processing":                                                        {"GET": {authority.Read, anyone(s.processing)}},
		"/v1/page":                                                              {"GET": {authority.Read, s.page}},
		"/v1/dashboard":                                                         {"GET": {authority.Read, s.dashboard}},
		"/v1/dashboard/view":                                                    {"PUT": {authority.ArrangePage, o.arrange}, "DELETE": {authority.ArrangePage, o.usualPage}},
		"/v1/dashboard/speech":                                                  {"GET": {authority.Converse, s.speakSummary}},
		"/v1/dashboard/back":                                                    {"POST": {authority.ArrangePage, o.stepBack}},
		"/v1/dashboard/changes":                                                 {"GET": {authority.Read, s.dashboardChanges}},
		"/v1/situation":                                                         {"GET": {authority.Read, anyone(s.situation)}},
		"/v1/place":                                                             {"GET": {authority.ReadPlace, anyone(s.getPlace)}, "PUT": {authority.SharePlace, o.sharePlace}, "DELETE": {authority.SharePlace, o.forgetPlace}},
		"/v1/place/around":                                                      {"GET": {authority.ReadPlace, anyone(s.surroundings)}},
		"/v1/mesh":                                                              {"GET": {authority.Read, s.getMesh}},
		"/v1/mesh/sources/{source_id}":                                          {"PUT": {authority.ReportMesh, o.joinMesh}, "DELETE": {authority.ReportMesh, o.leaveMesh}},
		"/v1/mesh/sources/{source_id}/reports":                                  {"POST": {authority.ReportMesh, o.reportFindings}},
		"/v1/people":                                                            {"GET": {authority.ReadPlace, s.people}},
		"/v1/admin/people":                                                      {"POST": {authority.Administer, o.addPerson}},
		"/v1/admin/people/{person_id}":                                          {"DELETE": {authority.Administer, o.removePerson}},
		"/v1/admin/people/{person_id}/link":                                     {"POST": {authority.Administer, o.askPerson}, "DELETE": {authority.Administer, o.endLink}},
		"/v1/visuals":                                                           {"GET": {authority.Read, anyone(s.visuals)}},
		"/v1/library":                                                           {"GET": {authority.Read, anyone(s.methods)}},
		"/v1/library/{method_id}":                                               {"GET": {authority.Read, anyone(s.method)}},
		"/v1/kinds":                                                             {"GET": {authority.Read, anyone(s.kinds)}},
		"/v1/kinds/{kind_id}":                                                   {"GET": {authority.Read, anyone(s.kind)}},
		"/v1/observations/{observation_id}/snapshot":                            {"GET": {authority.Read, anyone(s.snapshot)}},
		"/v1/logs":                                                              {"GET": {authority.Read, s.logEntries}},
		"/v1/logs/problems":                                                     {"GET": {authority.Read, s.logProblems}},
		"/v1/highlights":                                                        {"GET": {authority.Read, anyone(s.toReview)}},
		"/v1/admin/observations/{observation_id}/highlights/{highlight_id}/review": {"PUT": {authority.ManageStation, o.putReview}, "DELETE": {authority.ManageStation, o.deleteReview}},
		"/v1/admin/devices":                                         {"GET": {authority.Administer, anyone(s.devices)}, "POST": {authority.Administer, o.registerDevice}},
		"/v1/admin/devices/discovery":                               {"GET": {authority.Administer, o.discovery}, "POST": {authority.Administer, o.startDiscovery}, "DELETE": {authority.Administer, o.stopDiscovery}},
		"/v1/admin/devices/{device_id}":                             {"DELETE": {authority.Administer, o.removeDevice}},
		"/v1/admin/devices/{device_id}/code":                        {"GET": {authority.Administer, anyone(s.deviceCode)}},
		"/v1/events":                                                {"GET": {authority.Read, s.events}},
		"/v1/jobs":                                                  {"GET": {authority.Read, s.jobs}, "POST": {authority.SubmitJob, o.submit}},
		"/v1/jobs/{job_id}":                                         {"GET": {authority.Read, s.job}},
		"/v1/jobs/{job_id}/cancel":                                  {"POST": {authority.CancelJob, o.cancel}},
		"/v1/jobs/{job_id}/live":                                    {"GET": {authority.Read, s.watch}},
		"/v1/jobs/{job_id}/finish":                                  {"POST": {authority.SteerLive, o.finish}},
		"/v1/jobs/{job_id}/recording":                               {"PUT": {authority.SteerLive, o.setRecording}},
		"/v1/videos/{video_id}/file":                                {"GET": {authority.Read, anyone(s.video)}},
		"/v1/pictures/{picture_id}/file":                            {"GET": {authority.Read, anyone(s.picture)}},
		"/v1/recordings/{recording_id}/audio":                       {"GET": {authority.Read, anyone(s.audio)}},
		"/v1/admin/recordings/{recording_id}":                       {"DELETE": {authority.Administer, o.deleteRecording}},
		"/v1/admin/videos/{video_id}":                               {"DELETE": {authority.Administer, o.deleteVideo}},
		"/v1/bands":                                                 {"GET": {authority.Read, anyone(s.bandPlan)}},
		"/v1/grants":                                                {"POST": {authority.Delegate, o.mint}},
		"/v1/grants/{grant_id}":                                     {"GET": {authority.Delegate, s.grant}},
		"/v1/grants/{grant_id}/revoke":                              {"POST": {authority.Delegate, o.revokeGrant}},
		"/v1/admin/duties/{duty_id}":                                {"PUT": {authority.ManageStation, o.putDuty}, "DELETE": {authority.ManageStation, o.deleteDuty}},
		"/v1/admin/profiles/{profile_id}":                           {"PUT": {authority.ManageStation, o.putProfile}, "DELETE": {authority.ManageStation, o.deleteProfile}},
		"/v1/admin/grants":                                          {"GET": {authority.Inspect, anyone(s.grants)}},
		"/v1/limits":                                                {"GET": {authority.Read, s.limits}},
		"/v1/admin/limits":                                          {"PUT": {authority.Administer, o.putLimits}},
		"/v1/admin/agent-access":                                    {"PUT": {authority.Administer, o.putAgentAccess}},
		"/v1/admin/voice":                                           {"PUT": {authority.Administer, o.putVoice}},
		"/v1/discussions":                                           {"GET": {authority.Converse, o.discussions}, "POST": {authority.Converse, o.startDiscussion}},
		"/v1/discussions/{discussion_id}":                           {"GET": {authority.Converse, o.discussion}, "DELETE": {authority.Converse, o.deleteDiscussion}},
		"/v1/discussions/{discussion_id}/questions":                 {"POST": {authority.Converse, o.askAgain}},
		"/v1/discussions/{discussion_id}/stop":                      {"POST": {authority.Converse, o.stopAnswer}},
		"/v1/discussions/{discussion_id}/sources/{number}":          {"GET": {authority.Converse, o.discussionSource}},
		"/v1/discussions/{discussion_id}/questions/{number}/speech": {"GET": {authority.Converse, o.speakAnswer}},
		"/v1/voice":                                                 {"GET": {authority.Read, anyone(s.voice)}},
		"/v1/voice/transcriptions":                                  {"POST": {authority.Converse, s.transcribe}},
		"/v1/voice/sample":                                          {"GET": {authority.Converse, s.sampleVoice}},
		"/v1/admin/agent-name/check":                                {"POST": {authority.ManageStation, s.checkName}},
		"/v1/admin/ui-settings":                                     {"PUT": {authority.ManageStation, o.putUI}},
		"/v1/admin/retention":                                       {"GET": {authority.Inspect, anyone(s.retention)}, "PUT": {authority.Administer, o.putRetention}},
		"/v1/admin/configuration":                                   {"GET": {authority.Inspect, anyone(s.configuration)}},
		"/v1/admin/connections":                                     {"GET": {authority.Inspect, anyone(s.connections)}},
		"/v1/admin/connections/search":                              {"POST": {authority.Administer, o.searchForModels}},
		"/v1/admin/connections/{connection_name}":                   {"PUT": {authority.Administer, o.setConnection}, "DELETE": {authority.Administer, o.forgetConnection}},
		"/v1/admin/connections/{connection_name}/model":             {"PUT": {authority.ManageStation, o.chooseModel}},
		"/v1/admin/connections/{connection_name}/models":            {"POST": {authority.ManageStation, o.askForModels}},
		"/v1/admin/connections/{connection_name}/test":              {"POST": {authority.ManageStation, o.testConnection}},
		"/v1/admin/research":                                        {"GET": {authority.Inspect, anyone(s.searchable)}, "PUT": {authority.Administer, o.putResearch}},
		"/v1/admin/clients":                                         {"GET": {authority.Inspect, anyone(s.clients)}, "POST": {authority.Administer, o.enroll}},
		"/v1/admin/clients/{client_id}/revoke":                      {"POST": {authority.Administer, o.revokeClient}},
		"/v1/admin/hardware-defaults":                               {"GET": {authority.Inspect, anyone(s.hardwareDefaults)}, "PUT": {authority.ManageStation, o.putHardwareDefaults}},
		"/v1/admin/emergency-stop":                                  {"POST": {authority.StopAll, o.hold}, "DELETE": {authority.Administer, o.release}},
		"/v1/discussions/{discussion_id}/calls/{number}":            {"POST": {authority.Converse, o.approveCall}},
		"/v1/admin/tool-servers":                                    {"GET": {authority.Inspect, anyone(s.toolServers)}},
		"/v1/admin/tool-servers/{tool_server}":                      {"PUT": {authority.Administer, o.putToolServer}, "DELETE": {authority.Administer, o.deleteToolServer}},
		"/v1/admin/tool-servers/{tool_server}/look":                 {"POST": {authority.Administer, o.lookAtToolServer}},
		"/v1/admin/tool-servers/{tool_server}/tools":                {"PUT": {authority.Administer, o.putToolServerTools}},
	}
	maps.Copy(s.routes, o.loginRoutes())
	return s
}

// identify says who sent a request.
type identify func(r *http.Request) (authority.Principal, error)

// OwnerHandler serves the station's own socket, where opening it is the login.
func (s *Server) OwnerHandler() http.Handler {
	return s.mux(func(*http.Request) (authority.Principal, error) { return authority.SocketOwner(), nil })
}

// HandlerAs serves p, whom the station has recognized already, for the local agent. It never has root, also while p does.
func (s *Server) HandlerAs(p authority.Principal) http.Handler {
	if p.Root != "" {
		p.Root, p.Locked = "", true
	}
	return s.mux(func(*http.Request) (authority.Principal, error) { return p, nil })
}

// WithLogin serves h to callers of the network port with a valid credential, and refuses
// everyone else as the API does. Nobody has root there.
func (s *Server) WithLogin(h func(w http.ResponseWriter, r *http.Request, p authority.Principal)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := s.bearer(r)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		h(w, r, s.source.Root().Judge(p, ""))
	})
}

// NetworkHandler serves everyone else. Every operation that is not public needs a
// bearer credential.
func (s *Server) NetworkHandler() http.Handler {
	return s.mux(func(r *http.Request) (authority.Principal, error) {
		p, err := s.bearer(r)
		if err != nil {
			return p, err
		}
		return s.source.Root().Judge(p, r.Header.Get(rootHeader)), nil
	})
}

func (s *Server) mux(who identify) http.Handler {
	mux := http.NewServeMux()
	for path, methods := range s.routes {
		mux.Handle(path, s.dispatch(methods, who))
	}
	mux.Handle("/", s.dispatch(nil, who))
	return mux
}

// route is one operation: what it needs, and what it does.
type route struct {
	needs  authority.Action
	handle handler
}

// handler returns the value to send, or an error. A *reply also sets the status, and a raw
// writes the whole answer.
type handler func(r *http.Request, p authority.Principal) (any, error)

type reply struct {
	status int
	body   any
}

// anyone adapts an operation whose answer does not depend on who asks.
func anyone(f func(r *http.Request) (any, error)) handler {
	return func(r *http.Request, _ authority.Principal) (any, error) { return f(r) }
}

func (s *Server) dispatch(methods map[string]route, who identify) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		method := r.Method
		if method == http.MethodHead {
			method = http.MethodGet
		}
		op, ok := methods[method]
		if !ok {
			if methods == nil {
				s.fail(w, r, &problem{Status: http.StatusNotFound, Code: "not_found", Detail: "no such path"})
				return
			}
			var allow []string
			for m := range methods {
				allow = append(allow, m)
			}
			w.Header().Set("Allow", strings.Join(allow, ", "))
			s.fail(w, r, &problem{Status: http.StatusMethodNotAllowed, Code: "method_not_allowed"})
			return
		}
		out, err := s.perform(r, op, who)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if answer, ok := out.(raw); ok {
			answer(w, r)
			return
		}
		status := http.StatusOK
		if rep, ok := out.(*reply); ok {
			status, out = rep.status, rep.body
		}
		s.send(w, r, status, "application/json", out)
	}
}

func (s *Server) perform(r *http.Request, op route, who identify) (any, error) {
	var p authority.Principal
	if op.needs != authority.Public {
		var err error
		if p, err = who(r); err != nil {
			return nil, err
		}
		if !p.May(op.needs) {
			return nil, authority.NotYet(p, "this credential does not allow this operation")
		}
	}
	return op.handle(r, p)
}

func (s *Server) send(w http.ResponseWriter, r *http.Request, status int, contentType string, v any) {
	w.Header().Set("Cache-Control", "no-store")
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}
	body, err := json.Marshal(v)
	if err != nil {
		s.log.Write(logs.RequestFailed, logs.Fields{Path: r.Pattern, Err: err})
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Vary", "Accept-Encoding")
	if len(body) >= packed.Worth && packed.Takes(r) {
		w.Header().Set("Content-Encoding", "gzip")
		body = packed.Gzip(body, gzip.DefaultCompression)
	}
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		s.log.Write(logs.ClientGone, logs.Fields{Path: r.Pattern, Err: err})
	}
}

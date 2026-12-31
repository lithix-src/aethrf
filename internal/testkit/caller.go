package testkit

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"github.com/lithix-src/aetherrf/internal/profile"
)

// Caller talks to the station as one principal and checks every answer against the
// contract.
type Caller struct {
	w       *World
	network bool
	token   string
	root    string // From unlocking root, or empty.
	origin  string // The address of the page that asks, or empty for a program.
}

// WithRoot is c with a token for root.
func (c Caller) WithRoot(token string) Caller { c.root = token; return c }

// From is c in a browser that has the page from this address.
func (c Caller) From(origin string) Caller { c.origin = origin; return c }

// Owner is whoever can open the local socket.
func (w *World) Owner() Caller { return Caller{w: w} }

// As uses the network port with a bearer credential. An empty one sends no header.
func (w *World) As(token string) Caller { return Caller{w: w, network: true, token: token} }

// Call sends a request. A nil body sends none, a string is sent as it is, and anything
// else becomes JSON.
func (c Caller) Call(method, path, key string, body any) (int, []byte) {
	c.w.T.Helper()
	raw, kind := []byte(nil), "application/json"
	switch b := body.(type) {
	case nil:
	case string:
		raw = []byte(b)
	case WAV:
		raw, kind = b, "audio/wav"
	default:
		var err error
		if raw, err = json.Marshal(b); err != nil {
			c.w.T.Fatal(err)
		}
	}
	build := func() *http.Request {
		req := httptest.NewRequest(method, "http://localhost"+path, bytes.NewReader(raw))
		if raw != nil {
			req.Header.Set("Content-Type", kind)
		}
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		if c.token != "" {
			req.Header.Set("Authorization", "Bearer "+c.token)
		}
		if c.root != "" {
			req.Header.Set("AetherRF-Root", c.root)
		}
		if c.origin != "" {
			req.Header.Set("Origin", c.origin)
		}
		return req
	}
	h := c.w.st.Handler()
	if c.network {
		h = c.w.st.NetworkHandler()
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, build())
	CheckResponse(c.w.T, build(), rec.Code, rec.Header(), rec.Body.Bytes())
	return rec.Code, rec.Body.Bytes()
}

// Want sends a request, requires a status and decodes the answer.
func Want[T any](c Caller, status int, method, path, key string, body any) T {
	c.w.T.Helper()
	code, raw := c.Call(method, path, key, body)
	if code != status {
		c.w.T.Fatalf("%s %s: got %d, want %d: %s", method, path, code, status, raw)
	}
	var out T
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &out); err != nil {
			c.w.T.Fatalf("%s %s: %v", method, path, err)
		}
	}
	return out
}

// Refused requires a status and a code, and returns the whole problem.
func (c Caller) Refused(status int, code, method, path, key string, body any) Problem {
	c.w.T.Helper()
	p := Want[Problem](c, status, method, path, key, body)
	if p.Code != code {
		c.w.T.Fatalf("%s %s: code %q, want %q", method, path, p.Code, code)
	}
	return p
}

// Scan is a job request.
type Scan struct {
	ProfileID   string         `json:"profile_id"`
	StartWithin int            `json:"start_within_seconds"`
	Parent      string         `json:"parent_job_id,omitempty"`
	Gains       *profile.Gains `json:"gain_overrides,omitempty"`
	BinWidthHz  int            `json:"bin_width_hz,omitempty"`
	Live        bool           `json:"live,omitempty"`
	Tune        *profile.Tune  `json:"tune,omitempty"`
	Range       *profile.Range `json:"range,omitempty"`
	MakeRoom    bool           `json:"make_room,omitempty"`
	ReceiverID  string         `json:"receiver_id,omitempty"`
	Approves    string         `json:"interpretation_id,omitempty"`
}

// Submit commissions a scan that must be accepted.
func (c Caller) Submit(key string, s Scan) Job {
	c.w.T.Helper()
	return Want[Job](c, http.StatusAccepted, "POST", "/v1/jobs", key, s)
}

// Job reads one job that the caller may see.
func (c Caller) Job(id string) Job {
	c.w.T.Helper()
	return Want[Job](c, http.StatusOK, "GET", "/v1/jobs/"+id, "", nil)
}

// Client is an enrolled client.
type Client struct {
	ID, Name, Kind, State, Secret string
	Level                         string
	CodeUntil                     string `json:"code_until"`
	Links                         []struct {
		URL         string
		Certificate string `json:"certificate_sha256"`
		QR          []string
	}
	Scopes, Profiles []string
}

// Enroll adds a client as the owner and returns it with its secret.
func (w *World) Enroll(name, kind string, scopes, profiles []string) Client {
	w.T.Helper()
	return Want[Client](w.Owner(), http.StatusCreated, "POST", "/v1/admin/clients", "", map[string]any{
		"name": name, "kind": kind, "scopes": list(scopes), "profiles": list(profiles),
	})
}

func list(s []string) []string { return append([]string{}, s...) }

// GrantRequest asks for a grant.
type GrantRequest struct {
	AgentID  string   `json:"agent_id"`
	TeamID   string   `json:"team_id"`
	RunID    string   `json:"run_id"`
	Scopes   []string `json:"scopes"`
	Profiles []string `json:"profiles"`
	TTL      int      `json:"ttl_seconds"`
	MaxJobs  int      `json:"max_jobs"`
}

// ForRun is a grant for one run, on the default profile, with room for ten jobs in an hour.
func ForRun(run string, scopes ...string) GrantRequest {
	return GrantRequest{
		AgentID: "agent-" + run, TeamID: "team", RunID: run, Scopes: scopes,
		Profiles: []string{"fm_baseline"}, TTL: 3600, MaxJobs: 10,
	}
}

// Grant is a grant, with its token if it was just minted.
type Grant struct {
	ID       string
	ClientID string `json:"client_id"`
	AgentID  string `json:"agent_id"`
	RunID    string `json:"run_id"`
	State    string
	JobsUsed int `json:"jobs_used"`
	Token    string
}

// Mint creates a grant.
func (c Caller) Mint(key string, r GrantRequest) Grant {
	c.w.T.Helper()
	return Want[Grant](c, http.StatusCreated, "POST", "/v1/grants", key, r)
}

// AllScopes is every scope there is.
var AllScopes = []string{"observe", "submit", "cancel", "override_rf_params", "live"}

// Broker enrolls a broker that may delegate everything on the default profile.
func (w *World) Broker(name string) (Client, Caller) {
	w.T.Helper()
	c := w.Enroll(name, "broker", AllScopes, []string{"fm_baseline"})
	return c, w.As(c.Secret)
}

// Package discuss lets the owner's model answer questions about what the station recorded.
// The model gets data only through the tools that agents have, which call the station's API
// as the person who asks. What it says is kept apart from the evidence.
package discuss

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// States of an answer.
const (
	Answering = "answering"
	Answered  = "answered"
	Stopped   = "stopped"
	Failed    = "failed"
)

// About is what the first question is about. Everything can be empty.
type About struct {
	ObservationID string `json:"observation_id,omitempty"`
	HighlightID   string `json:"highlight_id,omitempty"`
	FrequencyHz   int64  `json:"frequency_hz,omitempty"`
}

// Part is a piece of an answer.
type Part struct {
	Text   string `json:"text"`
	Kind   string `json:"kind"`
	Source int    `json:"source,omitempty"`
}

// Proposal is a scan that the model suggests. Only a person can start it.
type Proposal struct {
	ProfileID string         `json:"profile_id"`
	Title     string         `json:"title"`
	Range     *profile.Range `json:"range,omitempty"`
	Why       string         `json:"why"`
	MayStart  bool           `json:"may_start"`
}

// Scan is one that the model started, because the person allowed it for this question.
type Scan struct {
	JobID         string `json:"job_id"`
	ProfileID     string `json:"profile_id"`
	Title         string `json:"title"`
	Why           string `json:"why"`
	State         string `json:"state"`
	Reason        string `json:"reason,omitempty"`
	ObservationID string `json:"observation_id,omitempty"`
}

// Where an answer comes from.
const (
	fromLive    = "live"
	fromScan    = "scan"
	fromRecords = "records"
)

// Looked says where the station looked for an answer. Detail is why it did not.
type Looked struct {
	From   string `json:"from"`
	At     string `json:"at,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// Tokens are what the server counted for one answer.
type Tokens struct {
	In      int   `json:"in"`
	Out     int   `json:"out"`
	Used    int   `json:"used"`
	Context int64 `json:"context,omitempty"`
}

// Turn is one question with its answer, in the form of the contract.
type Turn struct {
	Question string `json:"question"`
	Depth    string `json:"depth"`
	State    string `json:"state"`
	Model    string `json:"model"`
	AskedAt  string `json:"asked_at"`
	EndedAt  string `json:"ended_at,omitempty"`
	Doing    string `json:"doing,omitempty"`
	LookedUp bool   `json:"looked_up"`
	Cut      bool   `json:"cut,omitempty"`
	// Limits are those that kept something out of the answer.
	Limits    []limits.Reached `json:"limits_reached,omitempty"`
	Parts     []Part           `json:"parts"`
	Proposals []Proposal       `json:"proposals"`
	Operate   bool             `json:"operate,omitempty"`
	// Spoken is a question that was spoken. Say is what is heard of its answer.
	Spoken    bool      `json:"spoken,omitempty"`
	ByStation bool      `json:"by_station,omitempty"`
	Say       []string  `json:"say,omitempty"`
	Looked    *Looked   `json:"looked,omitempty"`
	Scans     []Scan    `json:"scans,omitempty"`
	Searches  []Search  `json:"searches,omitempty"`
	Calls     []OwnCall `json:"calls,omitempty"`
	Tokens    *Tokens   `json:"tokens,omitempty"`
	// Action is what the page does for the person. Nil if there is nothing to do.
	Action *Action `json:"action,omitempty"`
	// Show is the visual that the model chose, as the API described it.
	Show   json.RawMessage `json:"show,omitempty"`
	Reason string          `json:"reason,omitempty"`
	Detail string          `json:"detail,omitempty"`
	Advice string          `json:"advice,omitempty"`
}

func (t Turn) text() string {
	var out strings.Builder
	for _, p := range t.Parts {
		out.WriteString(p.Text)
	}
	return out.String()
}

// Source is something that the station gave the model. Outside is nil for its own data.
type Source struct {
	Number    int             `json:"number"`
	Title     string          `json:"title"`
	Tool      string          `json:"tool"`
	Arguments json.RawMessage `json:"arguments"`
	At        string          `json:"at"`
	Shortened bool            `json:"shortened"`
	Shows     *Shows          `json:"shows,omitempty"`
	Outside   *Outside        `json:"outside,omitempty"`
	// ToolServer is nil unless it comes from a program of the owner's.
	ToolServer *ToolServer `json:"tool_server,omitempty"`
}

// View is a whole discussion, in the form of the contract.
type View struct {
	ID         string   `json:"id"`
	About      About    `json:"about"`
	Connection string   `json:"connection"`
	ClientID   string   `json:"client_id"`
	State      string   `json:"state"`
	CreatedAt  string   `json:"created_at"`
	UpdatedAt  string   `json:"updated_at"`
	ExpiresAt  string   `json:"expires_at"`
	Turns      []Turn   `json:"turns"`
	Sources    []Source `json:"sources"`
}

// document is what the journal keeps. Opening counts the sources that were given before the
// first question, and Texts are those of all sources.
type document struct {
	About   About    `json:"about"`
	Turns   []Turn   `json:"turns"`
	Sources []Source `json:"sources"`
	Texts   []string `json:"texts"`
	Opening int      `json:"opening"`
	// Looks are the numbers of the sources from the newest look at what is on the air.
	Looks []int `json:"looks,omitempty"`
	// Pressed are the numbers of calls that the person sent since the model last answered.
	Pressed []int `json:"pressed,omitempty"`
	// Around is the number of the newest source about what is around us that was read for a question.
	Around int `json:"around,omitempty"`
	// With are the numbers of the sources that belong to it.
	With []int `json:"with,omitempty"`
}

func (d document) state() string { return d.Turns[len(d.Turns)-1].State }

func (d document) copied() document {
	d.Turns = append([]Turn(nil), d.Turns...)
	for i, t := range d.Turns {
		if t.Tokens != nil { // An answer counts on while a copy is being read.
			tokens := *t.Tokens
			d.Turns[i].Tokens = &tokens
		}
	}
	d.Sources = append([]Source{}, d.Sources...)
	d.Texts = append([]string(nil), d.Texts...)
	return d
}

func stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

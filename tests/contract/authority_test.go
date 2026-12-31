package contract

import (
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// The authority matrix in docs/specs/AUTH_MATRIX.md, for every operation in the contract
// and every kind of caller. Only the answer to "may you?" is checked here.
func TestAuthorityMatrix(t *testing.T) {
	ops := operations(t)
	testkit.Validator(t)
	synctest.Test(t, func(t *testing.T) {
		w := testkit.NewWorld(t)
		w.Start()
		defer w.Stop()
		_, broker := w.Broker("broker")
		grant := func(name string, scopes ...string) testkit.Caller {
			return w.As(broker.Mint("mint-"+name, testkit.ForRun(name, scopes...)).Token)
		}
		every := []string{"fm_baseline"}
		callers := map[string]testkit.Caller{
			"anonymous":       w.As(""),
			"impostor":        w.As("not-a-credential"),
			"socket owner":    w.Owner(),
			"remote owner":    w.As(w.Enroll("remote", "owner", nil, nil).Secret),
			"broker":          broker,
			"blind broker":    w.As(w.Enroll("blind", "broker", []string{"submit"}, every).Secret),
			"observing agent": grant("observing", "observe"),
			"working agent":   grant("working", "submit"),
			"stopping agent":  grant("stopping", "cancel"),
			"standalone":      w.As(w.Enroll("alone", "standalone", testkit.AllScopes, every).Secret),
			"auditor":         w.As(w.Enroll("auditor", "standalone", []string{"audit"}, nil).Secret),
			"manager":         w.As(w.Enroll("manager", "broker", []string{"manage"}, nil).Secret),
			"discusser":       w.As(w.Enroll("discusser", "standalone", []string{"observe", "discuss"}, nil).Secret),
			"arranger":        w.As(w.Enroll("arranger", "broker", []string{"arrange"}, nil).Secret),
			"arranging agent": w.As(w.As(w.Enroll("arranging", "broker", []string{"observe", "arrange"}, every).Secret).Mint("mint-arranging", testkit.ForRun("arranging", "arrange")).Token),
			"locating agent":  w.As(w.As(w.Enroll("locating", "broker", []string{"observe", "locate"}, every).Secret).Mint("mint-locating", testkit.ForRun("locating", "locate")).Token),
			"locator":         w.As(w.Enroll("locator", "standalone", []string{"locate"}, nil).Secret),
			"locating broker": w.As(w.Enroll("places", "broker", []string{"locate"}, nil).Secret),
			"reporter":        w.As(w.Enroll("reporter", "standalone", []string{"report"}, nil).Secret),
			"reporting agent": w.As(w.As(w.Enroll("reporting", "broker", []string{"observe", "report"}, every).Secret).Mint("mint-reporting", testkit.ForRun("reporting", "report")).Token),
			"idle standalone": w.As(w.Enroll("idle", "standalone", nil, nil).Secret),
		}
		callers["one-time code"] = w.As(testkit.Want[testkit.Client](w.Owner(), 201, "POST", "/v1/admin/clients", "", map[string]any{"name": "code", "kind": "owner", "one_time": true}).Secret)
		owners := []string{"socket owner", "remote owner"}
		observers := append([]string{"broker", "observing agent", "standalone", "discusser"}, owners...)
		brokers := append([]string{"broker", "blind broker", "manager", "arranger", "locating broker"}, owners...)
		delegated := map[string]string{"audit": "auditor", "manage": "manager"}
		unlockers := append([]string{"standalone", "auditor", "discusser", "locator", "reporter", "idle standalone"}, owners...)
		operate := map[string][]string{
			"submitJob":    append([]string{"working agent", "standalone"}, owners...),
			"startRefresh": owners, // The others hold none of its recipes. Scenario BS has those who do.
			"stopRefresh":  append([]string{"working agent", "standalone"}, owners...),
			"cancelJob":    append([]string{"stopping agent", "standalone"}, brokers...),
			"mintGrant":    brokers,
			"getGrant":     brokers,
			"revokeGrant":  brokers,
			// With the scope live, which of these only broker and standalone hold.
			"listDiscussions": append([]string{"discusser"}, owners...), "startDiscussion": append([]string{"discusser"}, owners...),
			"getDiscussion": append([]string{"discusser"}, owners...), "deleteDiscussion": append([]string{"discusser"}, owners...),
			"askAgain": append([]string{"discusser"}, owners...), "stopAnswer": append([]string{"discusser"}, owners...),
			"getMemory": append([]string{"discusser"}, owners...), "addNote": append([]string{"discusser"}, owners...),
			"changeNote": append([]string{"discusser"}, owners...), "forgetNote": append([]string{"discusser"}, owners...), "forgetNotes": append([]string{"discusser"}, owners...),
			"approveCall":          append([]string{"discusser"}, owners...),
			"getDiscussionSource":  append([]string{"discusser"}, owners...),
			"transcribe":           append([]string{"discusser"}, owners...),
			"speakAnswer":          append([]string{"discusser"}, owners...),
			"sampleVoice":          append([]string{"discusser"}, owners...),
			"speakSummary":         append([]string{"discusser"}, owners...),
			"addInterpretation":    append([]string{"working agent", "standalone", "discusser"}, owners...),
			"removeInterpretation": append([]string{"working agent", "standalone", "discusser"}, owners...),
			"setDashboardView":     append([]string{"arranger", "arranging agent"}, owners...),
			"goBackOnDashboard":    append([]string{"arranger", "arranging agent"}, owners...),
			"resetDashboard":       append([]string{"arranger", "arranging agent"}, owners...),
			"getPlace":             append([]string{"locator", "locating agent", "locating broker"}, owners...),
			"getSurroundings":      append([]string{"locator", "locating agent", "locating broker"}, owners...),
			"joinMesh":             append([]string{"reporter", "reporting agent"}, owners...),
			"reportFindings":       append([]string{"reporter", "reporting agent"}, owners...),
			"useCode":              {"one-time code"},
			"endOwnLogin": {"remote owner", "broker", "blind broker", "standalone", "auditor", "manager", "discusser",
				"arranger", "locator", "locating broker", "reporter", "idle standalone"},
			// Whoever proves it gets root on their own login. The socket has it, and brokers and agents never do.
			"getRoot": unlockers, "askRootChallenge": unlockers, "unlockRoot": unlockers, "lockRoot": unlockers,
			"leaveMesh":  append([]string{"reporter", "reporting agent"}, owners...),
			"listPeople": append([]string{"locator", "locating agent", "locating broker"}, owners...),
			// Where someone is has to come from a person.
			"sharePlace":   append([]string{"locator"}, owners...),
			"forgetPlace":  append([]string{"locator"}, owners...),
			"finishJob":    append([]string{"broker", "standalone"}, owners...),
			"setRecording": append([]string{"broker", "standalone"}, owners...),
		}
		// Ending one's own login comes last, and those who may do it after those who may not.
		last := func(o operation) bool { return o.op.OperationId == "endOwnLogin" }
		slices.SortStableFunc(ops, func(a, b operation) int {
			switch {
			case last(a) == last(b):
				return 0
			case last(a):
				return 1
			}
			return -1
		})
		for _, o := range ops {
			path := o.path
			for strings.Contains(path, "{") {
				i, j := strings.Index(path, "{"), strings.Index(path, "}")
				path = path[:i] + "unknown" + path[j+1:]
			}
			names := slices.Sorted(maps.Keys(callers))
			if last(o) {
				allowed := operate[o.op.OperationId]
				names = append(slices.DeleteFunc(names, func(n string) bool { return slices.Contains(allowed, n) }), allowed...)
			}
			for _, name := range names {
				c, may := callers[name], true
				switch o.tier {
				case "observe":
					may = slices.Contains(observers, name)
				case "operate":
					allowed, known := operate[o.op.OperationId]
					if !known {
						t.Fatalf("%s is not in the authority matrix", o.op.OperationId)
					}
					may = slices.Contains(allowed, name)
				case "admin":
					may = slices.Contains(owners, name) || o.scope != "" && delegated[o.scope] == name
				}
				if o.op.OperationId == "stopRefresh" { // One that runs belongs to whoever started it, as scenario BS says.
					w.Owner().Call(o.method, path, "", nil)
				}
				code, _ := c.Call(o.method, path, "", nil)
				stranger := (name == "anonymous" || name == "impostor") && o.tier != "public"
				switch {
				case stranger && code != http.StatusUnauthorized:
					t.Errorf("%s: %s got %d, want 401", o.op.OperationId, name, code)
				case !stranger && may && (code == http.StatusUnauthorized || code == http.StatusForbidden):
					t.Errorf("%s: %s got %d, but it is allowed", o.op.OperationId, name, code)
				case !stranger && !may && code != http.StatusForbidden:
					t.Errorf("%s: %s got %d, want 403", o.op.OperationId, name, code)
				}
				if o.pkg == "WP2" && code == http.StatusNotImplemented {
					t.Errorf("%s belongs to WP2 but answers 501", o.op.OperationId)
				}
			}
		}
	})
}

// The server refuses what the contract's request schemas refuse.
func TestRequestBodiesAreStrict(t *testing.T) {
	testkit.Validator(t)
	synctest.Test(t, func(t *testing.T) {
		w := testkit.NewWorld(t)
		w.Start()
		defer w.Stop()
		const (
			jobs, grants = "/v1/jobs", "/v1/grants"
			clients      = "/v1/admin/clients"
			grant        = `{"agent_id":"a","team_id":"t","run_id":"r","profiles":["fm_baseline"],"max_jobs":1,`
		)
		for _, c := range []struct{ name, method, path, key, body string }{
			{"no key", "POST", jobs, "", `{"profile_id":"fm_baseline","start_within_seconds":1}`},
			{"short key", "POST", jobs, "seven77", `{"profile_id":"fm_baseline","start_within_seconds":1}`},
			{"long key", "POST", jobs, strings.Repeat("k", 129), `{"profile_id":"fm_baseline","start_within_seconds":1}`},
			{"no body", "POST", jobs, "key-00001", ``},
			{"not JSON", "POST", jobs, "key-00001", `profile`},
			{"two values", "POST", jobs, "key-00001", `{"profile_id":"fm_baseline","start_within_seconds":1}{}`},
			{"missing field", "POST", jobs, "key-00001", `{"profile_id":"fm_baseline"}`},
			{"unknown field", "POST", jobs, "key-00001", `{"profile_id":"fm_baseline","start_within_seconds":1,"tx":true}`},
			{"unknown profile", "POST", jobs, "key-00001", `{"profile_id":"nope","start_within_seconds":1}`},
			{"too patient", "POST", jobs, "key-00001", `{"profile_id":"fm_baseline","start_within_seconds":3601}`},
			{"half a gain tuple", "POST", jobs, "key-00001", `{"profile_id":"fm_baseline","start_within_seconds":1,"gain_overrides":{"lna_gain_db":8}}`},
			{"bin width", "POST", jobs, "key-00001", `{"profile_id":"fm_baseline","start_within_seconds":1,"bin_width_hz":5}`},
			{"enormous", "POST", jobs, "key-00001", `{"profile_id":"` + strings.Repeat("a", 1<<17) + `","start_within_seconds":1}`},
			{"no scopes", "POST", grants, "key-00002", grant + `"scopes":[],"ttl_seconds":1}`},
			{"admin scope", "POST", grants, "key-00002", grant + `"scopes":["admin"],"ttl_seconds":1}`},
			{"audit in a grant", "POST", grants, "key-00002", grant + `"scopes":["audit"],"ttl_seconds":1}`},
			{"manage in a grant", "POST", grants, "key-00002", grant + `"scopes":["manage"],"ttl_seconds":1}`},
			{"discuss in a grant", "POST", grants, "key-00002", grant + `"scopes":["discuss"],"ttl_seconds":1}`},
			{"no question", "POST", "/v1/discussions", "", `{"depth":"plain"}`},
			{"long question", "POST", "/v1/discussions", "", `{"question":"` + strings.Repeat("a", 2001) + `"}`},
			{"bad depth", "POST", "/v1/discussions", "", `{"question":"a","depth":"deep"}`},
			{"highlight of nothing", "POST", "/v1/discussions", "", `{"question":"a","about":{"highlight_id":"x"}}`},
			{"scope twice", "POST", grants, "key-00002", grant + `"scopes":["observe","observe"],"ttl_seconds":1}`},
			{"endless", "POST", grants, "key-00002", grant + `"scopes":["observe"],"ttl_seconds":86401}`},
			{"no ttl", "POST", grants, "key-00002", grant + `"scopes":["observe"]}`},
			{"bad name", "POST", clients, "", `{"name":"No Spaces","kind":"broker","scopes":[],"profiles":[]}`},
			{"bad kind", "POST", clients, "", `{"name":"x","kind":"god","scopes":[],"profiles":[]}`},
			{"level and scopes", "POST", clients, "", `{"name":"x","kind":"broker","level":"read","scopes":["observe"]}`},
			{"neither", "POST", clients, "", `{"name":"x","kind":"broker"}`},
			{"scopes alone", "POST", clients, "", `{"name":"x","kind":"broker","scopes":["observe"]}`},
			{"bad level", "POST", clients, "", `{"name":"x","kind":"broker","level":"root"}`},
			{"owner with a level", "POST", clients, "", `{"name":"x","kind":"owner","level":"full"}`},
			{"fast duty", "PUT", "/v1/admin/duties/x", "", `{"profile_id":"fm_baseline","cadence_seconds":0}`},
			{"bad duty ID", "PUT", "/v1/admin/duties/X", "", `{"profile_id":"fm_baseline","cadence_seconds":60}`},
			{"zero retention", "PUT", "/v1/admin/retention", "", `{"spectra_seconds":0,"observations_seconds":1,"events_seconds":1}`},
			{"a panel with a text", "PUT", "/v1/dashboard/view", "", `{"panels":[{"panel":"geo_map","title":"x"}]}`},
			{"a panel that nobody has", "PUT", "/v1/dashboard/view", "", `{"panels":[{"panel":"receiver"}]}`},
			{"four panels", "PUT", "/v1/dashboard/view", "", `{"panels":[{"panel":"geo_map"},{"panel":"band_context"},{"panel":"spectrum_focus"},{"panel":"situation_board"}]}`},
			{"half a place", "PUT", "/v1/place", "", `{"latitude":51.4779,"accuracy_m":10,"source":"device"}`},
			{"a source without a kind", "PUT", "/v1/mesh/sources/x", "", `{"name":"x"}`},
			{"a source of an unknown kind", "PUT", "/v1/mesh/sources/x", "", `{"name":"x","kind":"person"}`},
			{"a place off the globe", "PUT", "/v1/place", "", `{"latitude":91,"longitude":0,"accuracy_m":10,"source":"device"}`},
			{"a place from an address", "PUT", "/v1/place", "", `{"latitude":51.4779,"longitude":0,"accuracy_m":10,"source":"ip"}`},
			{"a place with a name", "PUT", "/v1/place", "", `{"latitude":51.4779,"longitude":0,"accuracy_m":10,"source":"device","name":"x"}`},
			{"a note without words", "POST", "/v1/memory/notes", "", `{"text":""}`},
			{"a note for someone else", "POST", "/v1/memory/notes", "", `{"text":"a","client_id":"x"}`},
			{"no model", "PUT", "/v1/admin/connections/x/model", "", `{"name":""}`},
			{"a model elsewhere", "PUT", "/v1/admin/connections/x/model", "", `{"name":"m","url":"http://203.0.113.9/v1"}`},
		} {
			code, body := w.Owner().Call(c.method, c.path, c.key, c.body)
			if code != http.StatusBadRequest || !strings.Contains(string(body), `"invalid_parameter"`) {
				t.Errorf("%s: got %d %s", c.name, code, body)
			}
		}
		if n := len(w.Jobs()); n != 1 { // Only the standing duty's.
			t.Errorf("%d jobs, want 1", n)
		}
	})
}

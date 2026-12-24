// Package contract checks the committed API contract and the server against it.
package contract

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"

	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

type operation struct {
	method, path, tier, pkg string
	scope                   string // Set if an owner may delegate this admin operation.
	op                      *v3.Operation
}

func operations(t *testing.T) []operation {
	t.Helper()
	doc, err := testkit.Spec()
	if err != nil {
		t.Fatal(err)
	}
	model, err := doc.BuildV3Model()
	if err != nil {
		t.Fatal(err)
	}
	var out []operation
	for path, item := range model.Model.Paths.PathItems.FromOldest() {
		for method, op := range item.GetOperations().FromOldest() {
			ext := func(name string) string {
				node, ok := op.Extensions.Get(name)
				if !ok {
					t.Errorf("%s %s has no %s", method, path, name)
					return ""
				}
				return node.Value
			}
			scope := ""
			if node, ok := op.Extensions.Get("x-aetherrf-scope"); ok {
				scope = node.Value
			}
			out = append(out, operation{
				scope: scope, method: strings.ToUpper(method), path: path, op: op,
				tier: ext("x-aetherrf-tier"), pkg: ext("x-aetherrf-package"),
			})
		}
	}
	if len(out) < 25 {
		t.Fatalf("contract has only %d operations; did a reference fail to load?", len(out))
	}
	return out
}

func TestContractIsValidOpenAPI(t *testing.T) {
	if ok, errs := testkit.Validator(t).ValidateDocument(); !ok {
		for _, e := range errs {
			t.Errorf("%s: %s", e.Message, e.Reason)
			for _, s := range e.SchemaValidationErrors {
				t.Errorf("    %s: %s", s.FieldPath, s.Reason)
			}
		}
	}
}

func TestEveryOperationHasOneTier(t *testing.T) {
	ids := map[string]bool{}
	for _, o := range operations(t) {
		if ids[o.op.OperationId] {
			t.Errorf("duplicate operationId %s", o.op.OperationId)
		}
		ids[o.op.OperationId] = true
		switch o.tier {
		case "public", "observe":
			if o.method != http.MethodGet {
				t.Errorf("%s %s is tier %s, but only GET may be", o.method, o.path, o.tier)
			}
		case "operate", "admin":
		default:
			t.Errorf("%s %s has unknown tier %q", o.method, o.path, o.tier)
		}
		if isAdmin := strings.HasPrefix(o.path, "/v1/admin/"); isAdmin != (o.tier == "admin") {
			t.Errorf("%s %s: path and tier %s disagree about being admin", o.method, o.path, o.tier)
		}
	}
}

func TestActuationRequiresIdempotencyKey(t *testing.T) {
	for _, o := range operations(t) {
		if o.op.OperationId != "submitJob" && o.op.OperationId != "mintGrant" {
			continue
		}
		found := false
		for _, p := range o.op.Parameters {
			found = found || p.Name == "Idempotency-Key" && p.In == "header" && p.Required != nil && *p.Required
		}
		if !found {
			t.Errorf("%s does not require Idempotency-Key", o.op.OperationId)
		}
	}
}

// Every contract operation is routed. A package that has not landed answers 501, and
// nothing else may.
func TestEveryOperationIsRouted(t *testing.T) {
	ops := operations(t)
	testkit.Validator(t)
	synctest.Test(t, func(t *testing.T) {
		w := testkit.NewWorld(t)
		w.Start()
		defer w.Stop()
		for _, o := range ops {
			path := o.path
			for strings.Contains(path, "{") {
				i, j := strings.Index(path, "{"), strings.Index(path, "}")
				path = path[:i] + "unknown" + path[j+1:]
			}
			code, body := w.Do(o.method, path, nil)
			if code == http.StatusMethodNotAllowed {
				t.Errorf("%s %s is not routed", o.method, o.path)
			}
			if o.pkg == "WP1" && code == http.StatusNotImplemented {
				t.Errorf("%s %s belongs to WP1 but answers 501", o.method, o.path)
			}
			if code == http.StatusNotFound && !strings.Contains(o.path, "{") {
				t.Errorf("%s %s is not routed: %s", o.method, o.path, body)
			}
		}
	})
}

func TestErrorsHaveStableCodes(t *testing.T) {
	testkit.Validator(t)
	synctest.Test(t, func(t *testing.T) {
		w := testkit.NewWorld(t)
		w.Start()
		defer w.Stop()
		good := url.Values{"from": {"2000-01-01T00:00:00Z"}, "to": {"2000-01-01T01:00:00Z"}}
		with := func(k, v string) url.Values {
			q := url.Values{k: {v}}
			for gk, gv := range good {
				if gk != k {
					q[gk] = gv
				}
			}
			return q
		}
		for _, c := range []struct {
			path   string
			query  url.Values
			status int
			code   string
		}{
			{"/v1/coverage", nil, 400, "invalid_parameter"},
			{"/v1/coverage", with("from", "yesterday"), 400, "invalid_parameter"},
			{"/v1/coverage", with("to", "2000-01-01T00:00:00Z"), 400, "invalid_parameter"},
			{"/v1/coverage", with("to", "2000-01-09T00:00:00Z"), 400, "window_too_large"},
			{"/v1/coverage", with("duty", "typo"), 400, "invalid_parameter"},
			{"/v1/observations", url.Values{"limit": {"0"}}, 400, "invalid_parameter"},
			{"/v1/observations", url.Values{"limit": {"1001"}}, 400, "invalid_parameter"},
			{"/v1/observations", url.Values{"page_token": {"garbage"}}, 400, "invalid_parameter"},
			{"/v1/events", url.Values{"after": {"garbage"}}, 400, "invalid_parameter"},
			{"/v1/jobs", url.Values{"state": {"sleeping"}}, 400, "invalid_parameter"},
			{"/v1/observations/obs_missing", nil, 404, "not_found"},
			{"/v1/observations/obs_missing/spectrum", nil, 404, "not_found"},
			{"/v1/jobs/job_missing", nil, 404, "not_found"},
		} {
			p := testkit.GetStatus[testkit.Problem](w, c.status, c.path, c.query)
			if p.Code != c.code {
				t.Errorf("GET %s?%s: code %q, want %q", c.path, c.query.Encode(), p.Code, c.code)
			}
		}
	})
}

// Paths outside the contract cannot be checked against it, so check them by hand.
func TestUnknownPathAndMethod(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := testkit.NewWorld(t)
		st, err := w.Open()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = st.Close() }()
		for _, c := range []struct {
			method, path, code string
			status             int
		}{
			{"GET", "/v2/nothing", "not_found", 404},
			{"DELETE", "/v1/observations", "method_not_allowed", 405},
		} {
			rec := httptest.NewRecorder()
			st.Handler().ServeHTTP(rec, httptest.NewRequest(c.method, c.path, nil))
			if rec.Code != c.status || !strings.Contains(rec.Body.String(), `"`+c.code+`"`) {
				t.Errorf("%s %s: got %d %s", c.method, c.path, rec.Code, rec.Body)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
				t.Errorf("%s %s: content type %q", c.method, c.path, ct)
			}
		}
	})
}

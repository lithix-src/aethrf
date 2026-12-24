// Package testkit drives a real station with a scripted receiver and checks every
// response against the committed contract. Only tests import it.
package testkit

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/pb33f/libopenapi"
	validator "github.com/pb33f/libopenapi-validator"
	"github.com/pb33f/libopenapi/bundler"
	"github.com/pb33f/libopenapi/datamodel"
)

// Root returns the repository root.
func Root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..")
}

// Spec loads the contract once per test binary.
var Spec = sync.OnceValues(func() (libopenapi.Document, error) {
	raw, err := os.ReadFile(filepath.Join(Root(), "api", "openapi.yaml"))
	if err != nil {
		return nil, err
	}
	bundled, err := bundler.BundleBytes(raw, &datamodel.DocumentConfiguration{
		BasePath: filepath.Join(Root(), "api"), SpecFilePath: "openapi.yaml", AllowFileReferences: true,
	})
	if err != nil {
		return nil, err
	}
	return libopenapi.NewDocument(bundled)
})

var (
	validatorOnce sync.Once
	validatorVal  validator.Validator
	validatorErrs []error
	validatorMu   sync.Mutex
)

// Validator returns the shared contract validator.
func Validator(t testing.TB) validator.Validator {
	t.Helper()
	doc, err := Spec()
	if err != nil {
		t.Fatalf("load contract: %v", err)
	}
	validatorOnce.Do(func() { validatorVal, validatorErrs = validator.NewValidator(doc) })
	if len(validatorErrs) > 0 {
		t.Fatalf("build contract validator: %v", validatorErrs)
	}
	return validatorVal
}

// CheckResponse fails the test unless the response matches the contract.
func CheckResponse(t testing.TB, req *http.Request, status int, header http.Header, body []byte) {
	t.Helper()
	v := Validator(t)
	validatorMu.Lock()
	defer validatorMu.Unlock()
	resp := &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(bytes.NewReader(body)), Request: req}
	if ok, errs := v.ValidateHttpResponse(req, resp); !ok {
		for _, e := range errs {
			t.Errorf("%s %s: %d breaks the contract: %s: %s", req.Method, req.URL, status, e.Message, e.Reason)
			for _, s := range e.SchemaValidationErrors {
				t.Errorf("    %s: %s", s.FieldPath, s.Reason)
			}
		}
		t.Fatalf("body: %s", body)
	}
}

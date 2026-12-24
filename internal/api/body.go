package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/profile"
)

const maxBody = 64 << 10

// decode reads exactly one JSON value into v. Unknown fields are errors: a client must
// not believe that the station did something it has never heard of.
func decode(r *http.Request, v any) error {
	d := json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxBody))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return invalid("body: %v", err)
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return invalid("body: more than one JSON value")
	}
	return nil
}

// fields checks a decoded body and keeps the first problem it meets.
type fields struct{ err error }

func (f *fields) check(ok bool, format string, args ...any) {
	if f.err == nil && !ok {
		f.err = invalid(format, args...)
	}
}

// given returns a required value.
func given[T any](f *fields, name string, v *T) T {
	var zero T
	f.check(v != nil, "%s is required", name)
	if v == nil {
		return zero
	}
	return *v
}

func (f *fields) integer(name string, v *int64, low, high int64) int64 {
	n := given(f, name, v)
	f.check(n >= low && n <= high, "%s must be %d to %d", name, low, high)
	return n
}

func (f *fields) label(name string, v *string) string {
	s := given(f, name, v)
	f.check(len(s) >= 1 && len(s) <= 200, "%s must be 1 to 200 bytes", name)
	return s
}

func (f *fields) slug(name string, v *string) string {
	s := given(f, name, v)
	f.check(profile.ValidSlug(s), "%s must be a lowercase slug", name)
	return s
}

// profiles returns a sorted copy, because a set has no order.
func (f *fields) profiles(v *[]string) []string {
	out := append([]string{}, given(f, "profiles", v)...)
	slices.Sort(out)
	for i, p := range out {
		f.check(profile.ValidSlug(p), "profiles: %q is not a profile ID", p)
		f.check(i == 0 || out[i-1] != p, "profiles: %q is given twice", p)
	}
	return out
}

// scopes returns a sorted copy, of which every member is one of the allowed.
func (f *fields) scopes(v *[]authority.Scope, allowed []authority.Scope) []authority.Scope {
	out := append([]authority.Scope{}, given(f, "scopes", v)...)
	slices.Sort(out)
	for i, s := range out {
		f.check(slices.Contains(allowed, s), "scopes: %q is not a scope that can be given here", s)
		f.check(i == 0 || out[i-1] != s, "scopes: %q is given twice", s)
	}
	return out
}

// gainsBody has pointers so that half a gain tuple is an error, not a zero.
type gainsBody struct {
	LNA     *int  `json:"lna_gain_db"`
	VGA     *int  `json:"vga_gain_db"`
	Amp     *bool `json:"amp_enabled"`
	BiasTee *bool `json:"bias_tee_enabled"`
}

func (f *fields) gains(g *gainsBody) *profile.Gains {
	if g == nil {
		return nil
	}
	return &profile.Gains{
		LNAGainDB: given(f, "lna_gain_db", g.LNA), VGAGainDB: given(f, "vga_gain_db", g.VGA),
		AmpEnabled: given(f, "amp_enabled", g.Amp), BiasTeeEnabled: given(f, "bias_tee_enabled", g.BiasTee),
	}
}

func idempotencyKey(r *http.Request) (string, error) {
	key := r.Header.Get("Idempotency-Key")
	if len(key) < 8 || len(key) > 128 {
		return "", invalid("Idempotency-Key must be 8 to 128 characters")
	}
	return key, nil
}

package api

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// params reads query parameters and keeps the first problem it meets. A parameter the
// operation does not define is an error: a silently ignored filter returns wrong data.
type params struct {
	values url.Values
	err    error
}

func query(r *http.Request, allowed ...string) *params {
	p := &params{}
	p.values, p.err = url.ParseQuery(r.URL.RawQuery)
	if p.err != nil {
		p.err = invalid("query: %v", p.err)
	}
	for name, v := range p.values {
		if !slices.Contains(allowed, name) {
			p.fail("unknown parameter %q", name)
		} else if len(v) != 1 {
			p.fail("%s is given %d times", name, len(v))
		}
	}
	return p
}

func invalid(format string, args ...any) *problem {
	return &problem{Status: http.StatusBadRequest, Code: "invalid_parameter", Detail: fmt.Sprintf(format, args...)}
}

func (p *params) fail(format string, args ...any) {
	if p.err == nil {
		p.err = invalid(format, args...)
	}
}

func (p *params) time(name string, required bool) *time.Time {
	s := p.values.Get(name)
	if s == "" {
		if required || p.values.Has(name) {
			p.fail("%s is required", name)
		}
		return nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		p.fail("%s must be an RFC 3339 time", name)
		return nil
	}
	return &t
}

func (p *params) slug(name string) string {
	s := p.values.Get(name)
	if p.values.Has(name) && !profile.ValidSlug(s) {
		p.fail("%s is not a valid ID", name)
	}
	return s
}

func (p *params) integer(name string, fallback, low, high int) int {
	if !p.values.Has(name) {
		return fallback
	}
	n, err := strconv.Atoi(p.values.Get(name))
	if err != nil || n < low || n > high {
		p.fail("%s must be %d to %d", name, low, high)
	}
	return n
}

// yes reads a choice that is false if it was not made.
func (p *params) yes(name string) bool {
	switch p.values.Get(name) {
	case "true":
		return true
	case "", "false":
		return false
	}
	p.fail("%s must be true or false", name)
	return false
}

func (p *params) limit() int { return p.integer("limit", 100, 1, 1000) }

func (p *params) page() journal.Page { return p.pageOf(p.limit()) }

func (p *params) pageOf(limit int) journal.Page {
	page := journal.Page{Limit: limit}
	if !p.values.Has("page_token") {
		return page
	}
	raw, err := base64.RawURLEncoding.DecodeString(p.values.Get("page_token"))
	at, seq, ok := strings.Cut(string(raw), ":")
	ms, err1 := strconv.ParseInt(at, 10, 64)
	n, err2 := strconv.ParseInt(seq, 10, 64)
	if err != nil || !ok || err1 != nil || err2 != nil {
		p.fail("page_token is not one this station issued")
		return page
	}
	page.Before = &journal.Position{Time: ms, Seq: n}
	return page
}

func pageToken(at journal.Position) string {
	return base64.RawURLEncoding.EncodeToString(fmt.Appendf(nil, "%d:%d", at.Time, at.Seq))
}

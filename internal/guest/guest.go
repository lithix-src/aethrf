// Package guest serves the one page that a link opens on someone else's phone, and what that page needs. It has a
// port of its own, which may lead to the internet. So it knows nothing else of the station, and its answer to
// everything that is no link in use is the same.
package guest

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/whereabouts"
)

const (
	pagePath = "/share"
	// LinkPath is where the page reads and uses its link.
	LinkPath = "/share/link"

	policy = "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

	worstAccuracyM = 100_000
	largestBody    = 1 << 10
	// All links together may ask this often. A page asks a few times in a minute.
	perSecond, atOnce = 20, 60
)

//go:embed static
var static embed.FS

var files = map[string]struct{ name, kind string }{
	pagePath:           {"share.html", "text/html; charset=utf-8"},
	"/share/share.js":  {"share.js", "text/javascript; charset=utf-8"},
	"/share/share.css": {"share.css", "text/css; charset=utf-8"},
}

// Station is all that someone with a link reaches.
type Station interface {
	ShownLink(secret string) (whereabouts.Link, error)
	Agree(ctx context.Context, secret string) (key string, ends time.Time, err error)
	TellPlace(key string, at whereabouts.Place) error
	StopSharing(ctx context.Context, secret string) error
}

// Handler serves the page and its link.
func Handler(st Station) http.Handler {
	slow := &bucket{left: atOnce}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", policy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		h.Set("X-Robots-Tag", "noindex, nofollow")
		if !slow.take(time.Now()) {
			h.Set("Retry-After", "5")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		if r.URL.Path == LinkPath {
			link(st, w, r)
			return
		}
		f, ok := files[r.URL.Path]
		if !ok || r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		body, err := static.ReadFile(path.Join("static", f.name))
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		h.Set("Content-Type", f.kind)
		_, _ = w.Write(body)
	})
}

func link(st Station, w http.ResponseWriter, r *http.Request) {
	secret, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || secret == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	var out any
	var err error
	switch r.Method {
	case http.MethodGet:
		out, err = shown(st, secret)
	case http.MethodPost:
		var key string
		var ends time.Time
		key, ends, err = st.Agree(r.Context(), secret)
		out = map[string]any{"key": key, "ends_at": stamp(ends)}
	case http.MethodPut:
		var at whereabouts.Place
		if at, ok = told(r); !ok {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		err = st.TellPlace(secret, at)
	case http.MethodDelete:
		err = st.StopSharing(r.Context(), secret)
	default:
		err = whereabouts.ErrNoLink
	}
	switch {
	case errors.Is(err, whereabouts.ErrNoLink):
		w.WriteHeader(http.StatusNotFound)
	case err != nil:
		w.WriteHeader(http.StatusServiceUnavailable)
	case out == nil:
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
	}
}

func shown(st Station, secret string) (any, error) {
	l, err := st.ShownLink(secret)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"from": l.From, "minutes": int(l.For.Minutes()), "state": "asked"}
	if l.Agreed {
		out["state"], out["ends_at"] = "sharing", stamp(l.EndsAt)
	}
	return out, nil
}

func stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

// told reads where the phone is, and refuses what makes no sense.
func told(r *http.Request) (at whereabouts.Place, ok bool) {
	var b struct {
		Latitude  *float64 `json:"latitude"`
		Longitude *float64 `json:"longitude"`
		AccuracyM *float64 `json:"accuracy_m"`
	}
	d := json.NewDecoder(http.MaxBytesReader(nil, r.Body, largestBody))
	d.DisallowUnknownFields()
	if d.Decode(&b) != nil || b.Latitude == nil || b.Longitude == nil || b.AccuracyM == nil {
		return at, false
	}
	at.Point, at.AccuracyM = whereabouts.Point{Latitude: *b.Latitude, Longitude: *b.Longitude}, *b.AccuracyM
	return at, math.Abs(at.Latitude) <= 90 && math.Abs(at.Longitude) <= 180 && at.AccuracyM >= 0 && at.AccuracyM <= worstAccuracyM
}

// bucket lets a number of requests through at once, and then so many in a second.
type bucket struct {
	mu   sync.Mutex
	left float64
	last time.Time
}

func (b *bucket) take(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.last.IsZero() {
		b.left = min(atOnce, b.left+now.Sub(b.last).Seconds()*perSecond)
	}
	b.last = now
	if b.left < 1 {
		return false
	}
	b.left--
	return true
}

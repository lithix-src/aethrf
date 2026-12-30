// Package ui serves the operator's web page. The page is a set of fixed files and an
// ordinary client of the API: it has no more access than the login it was given, and this
// package has none at all.
package ui

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"
)

//go:embed static
var static embed.FS

// policy lets the page load only its own files and talk only to its own station.
const policy = "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' blob:; " +
	"connect-src 'self'; media-src blob:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// Map has the files of the built-in map, which also know the names of towns, airports and ports.
func Map() fs.FS {
	sub, err := fs.Sub(static, "static/map")
	if err != nil {
		panic("embedded files: " + err.Error()) // They are part of the binary.
	}
	return sub
}

const prefix = "/assets/"

var types = map[string]string{
	".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8",
	".svg": "image/svg+xml", ".json": "application/json", ".woff2": "font/woff2",
}

type file struct {
	body []byte
	kind string
	tag  string
	// small returns the body for a browser that unpacks it, or nil if it is packed already. It is made
	// when someone asks first, because nobody ever looks at most of the map.
	small func() []byte
}

func pack(body []byte) []byte {
	var out bytes.Buffer
	z, _ := gzip.NewWriterLevel(&out, gzip.BestCompression) // The level is one of its own.
	_, _ = z.Write(body)                                    // Memory takes everything.
	_ = z.Close()
	return out.Bytes()
}

// unpacks reports whether whoever asks can take a packed answer. A part of a file is always sent as it is.
func unpacks(r *http.Request) bool {
	if r.Header.Get("Range") != "" {
		return false
	}
	for one := range strings.SplitSeq(r.Header.Get("Accept-Encoding"), ",") {
		if name, how, _ := strings.Cut(one, ";"); strings.TrimSpace(name) == "gzip" {
			return !strings.HasPrefix(strings.ReplaceAll(how, " ", ""), "q=0")
		}
	}
	return false
}

// Handler serves the page at / and its files under /assets/, and leaves everything else
// to next.
func Handler(next http.Handler) http.Handler {
	files := load()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := ""
		switch {
		case r.URL.Path == "/":
			name = "index.html"
		case strings.HasPrefix(r.URL.Path, prefix):
			name = strings.TrimPrefix(r.URL.Path, prefix)
		}
		f, ok := files[name]
		if !ok || r.Method != http.MethodGet && r.Method != http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		h := w.Header()
		h.Set("Content-Type", f.kind)
		h.Set("Content-Security-Policy", policy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		// Ask every time, so that an upgraded station never runs with an old page.
		h.Set("Cache-Control", "no-cache")
		h.Set("Vary", "Accept-Encoding")
		body, tag := f.body, f.tag
		if unpacks(r) {
			if small := f.small(); small != nil {
				body, tag = small, f.tag+"-gzip"
				h.Set("Content-Encoding", "gzip")
			}
		}
		h.Set("ETag", `"`+tag+`"`)
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
	})
}

// load reads the embedded files that a browser needs. Licenses stay in the binary only.
func load() map[string]file {
	out := map[string]file{}
	err := fs.WalkDir(static, "static", func(name string, d fs.DirEntry, err error) error {
		kind := types[path.Ext(name)]
		if err != nil || d.IsDir() || kind == "" {
			return err
		}
		body, err := static.ReadFile(name)
		sum := sha256.Sum256(body)
		out[strings.TrimPrefix(name, "static/")] = file{body, kind, hex.EncodeToString(sum[:8]), sync.OnceValue(func() []byte {
			if kind == types[".woff2"] {
				return nil
			}
			return pack(body)
		})}
		return err
	})
	if err != nil {
		panic("embedded files: " + err.Error()) // They are part of the binary.
	}
	return out
}

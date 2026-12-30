package ui

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func ask(t *testing.T, path string, headers map[string]string) (status int, h http.Header, body []byte) {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, path, http.NoBody)
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	page.ServeHTTP(w, r)
	return w.Code, w.Header(), w.Body.Bytes()
}

var page = Handler(http.NotFoundHandler())

func TestThePageTravelsSmall(t *testing.T) {
	for _, path := range []string{"/", "/assets/js/app.js", "/assets/css/base.css", "/assets/map/world.json"} {
		_, plain, whole := ask(t, path, nil)
		_, small, packed := ask(t, path, map[string]string{"Accept-Encoding": "gzip, br"})
		if plain.Get("Content-Encoding") != "" || small.Get("Content-Encoding") != "gzip" {
			t.Fatalf("%s: encodings %q and %q", path, plain.Get("Content-Encoding"), small.Get("Content-Encoding"))
		}
		z, err := gzip.NewReader(bytes.NewReader(packed))
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(z)
		if err != nil || !bytes.Equal(got, whole) || len(packed) >= len(whole) {
			t.Errorf("%s: %d bytes became %d, and %d again: %v", path, len(whole), len(packed), len(got), err)
		}
		// Whatever keeps a copy must not mix the two up, and asking again costs nothing.
		if plain.Get("Vary") != "Accept-Encoding" || small.Get("Vary") != "Accept-Encoding" || plain.Get("ETag") == small.Get("ETag") {
			t.Errorf("%s: %v and %v", path, plain, small)
		}
		again, _, body := ask(t, path, map[string]string{"Accept-Encoding": "gzip", "If-None-Match": small.Get("ETag")})
		if again != http.StatusNotModified || len(body) > 0 {
			t.Errorf("%s: %d with %d bytes, the second time", path, again, len(body))
		}
	}
}

func TestSomeThingsTravelAsTheyAre(t *testing.T) {
	for name, headers := range map[string]map[string]string{
		"refused": {"Accept-Encoding": "gzip;q=0"},
		"other":   {"Accept-Encoding": "br"},
		"a part":  {"Accept-Encoding": "gzip", "Range": "bytes=0-9"},
	} {
		if _, got, _ := ask(t, "/assets/js/app.js", headers); got.Get("Content-Encoding") != "" {
			t.Errorf("%s: %v", name, got)
		}
	}
	for path, f := range load() {
		if f.kind == types[".woff2"] {
			if _, got, _ := ask(t, prefix+path, map[string]string{"Accept-Encoding": "gzip"}); got.Get("Content-Encoding") != "" {
				t.Errorf("%s is packed already", path)
			}
		}
	}
}

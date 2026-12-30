package ui

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func ask(t *testing.T, path string, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, path, http.NoBody)
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	page.ServeHTTP(w, r)
	body, err := io.ReadAll(w.Result().Body)
	if err != nil {
		t.Fatal(err)
	}
	return w.Result(), body
}

var page = Handler(http.NotFoundHandler())

func TestThePageTravelsSmall(t *testing.T) {
	for _, path := range []string{"/", "/assets/js/app.js", "/assets/css/base.css", "/assets/map/world.json"} {
		plain, whole := ask(t, path, nil)
		small, packed := ask(t, path, map[string]string{"Accept-Encoding": "gzip, br"})
		if plain.Header.Get("Content-Encoding") != "" || small.Header.Get("Content-Encoding") != "gzip" {
			t.Fatalf("%s: encodings %q and %q", path, plain.Header.Get("Content-Encoding"), small.Header.Get("Content-Encoding"))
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
		if plain.Header.Get("Vary") != "Accept-Encoding" || small.Header.Get("Vary") != "Accept-Encoding" || plain.Header.Get("ETag") == small.Header.Get("ETag") {
			t.Errorf("%s: %v and %v", path, plain.Header, small.Header)
		}
		again, body := ask(t, path, map[string]string{"Accept-Encoding": "gzip", "If-None-Match": small.Header.Get("ETag")})
		if again.StatusCode != http.StatusNotModified || len(body) > 0 {
			t.Errorf("%s: %d with %d bytes, the second time", path, again.StatusCode, len(body))
		}
	}
}

func TestSomeThingsTravelAsTheyAre(t *testing.T) {
	for name, headers := range map[string]map[string]string{
		"refused": {"Accept-Encoding": "gzip;q=0"},
		"other":   {"Accept-Encoding": "br"},
		"a part":  {"Accept-Encoding": "gzip", "Range": "bytes=0-9"},
	} {
		if got, _ := ask(t, "/assets/js/app.js", headers); got.Header.Get("Content-Encoding") != "" {
			t.Errorf("%s: %v", name, got.Header)
		}
	}
	for path, f := range load() {
		if f.kind == types[".woff2"] {
			if got, _ := ask(t, prefix+path, map[string]string{"Accept-Encoding": "gzip"}); got.Header.Get("Content-Encoding") != "" {
				t.Errorf("%s is packed already", path)
			}
		}
	}
}

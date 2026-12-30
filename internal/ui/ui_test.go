package ui

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"regexp"
	"strings"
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

var named = regexp.MustCompile(`(?:href|src)="([^"]+)"`)

// The page is asked for every time and says which files are the newest. Those never change under their
// address, so a browser keeps them.
func TestFilesAreKeptAndAnUpdateShowsAtOnce(t *testing.T) {
	_, h, html := ask(t, "/", nil)
	if h.Get("Cache-Control") != "no-cache" {
		t.Errorf("the page itself: %s", h.Get("Cache-Control"))
	}
	found := named.FindAllStringSubmatch(string(html), -1)
	if len(found) < 50 {
		t.Fatalf("only %d files named", len(found))
	}
	for _, one := range found {
		if !strings.HasPrefix(one[1], prefix) {
			continue
		}
		status, h, _ := ask(t, one[1], nil)
		if status != http.StatusOK || !strings.Contains(h.Get("Cache-Control"), "immutable") {
			t.Errorf("%s: %d, %s", one[1], status, h.Get("Cache-Control"))
		}
	}
	if status, h, _ := ask(t, prefix+"js/app.js", nil); status != http.StatusOK || h.Get("Cache-Control") != "no-cache" {
		t.Errorf("without a version: %d, %s", status, h.Get("Cache-Control"))
	}
	if status, _, _ := ask(t, prefix+"v-0000000000000000/js/app.js", nil); status != http.StatusNotFound {
		t.Errorf("a version that is gone: %d", status)
	}
	if _, h, _ := ask(t, prefix+"fonts/inter.woff2?v=0000000000000000", nil); h.Get("Cache-Control") != "no-cache" {
		t.Errorf("a font of another version: %s", h.Get("Cache-Control"))
	}
}

func TestStylesNameFontsThatAreKept(t *testing.T) {
	_, _, css := ask(t, prefix+"css/base.css", nil)
	found := regexp.MustCompile(`url\(([^)]+)\)`).FindAllStringSubmatch(string(css), -1)
	if len(found) != 3 {
		t.Fatalf("%d fonts", len(found))
	}
	for _, one := range found {
		if status, h, _ := ask(t, one[1], nil); status != http.StatusOK || !strings.Contains(h.Get("Cache-Control"), "immutable") {
			t.Errorf("%s: %d, %s", one[1], status, h.Get("Cache-Control"))
		}
	}
}

// Two copies of a script would each have a state of their own, such as what plays.
func TestAScriptIsThereOnlyOnce(t *testing.T) {
	_, _, html := ask(t, "/", nil)
	_, h, body := ask(t, prefix+"js/lib/sound.js", nil)
	where := regexp.MustCompile(`^export \* from '(/assets/v-[0-9a-f]+/js/lib/sound\.js)';`).FindStringSubmatch(string(body))
	if h.Get("Cache-Control") != "no-cache" || where == nil || !bytes.Contains(html, []byte(where[1])) {
		t.Errorf("%s: %s", h.Get("Cache-Control"), body)
	}
}

// A file that names another costs one more trip to the station, unless the page has named that one already.
func TestThePageNamesAllThatTheFirstScreenNeeds(t *testing.T) {
	_, _, html := ask(t, "/", nil)
	have := map[string]bool{}
	for _, one := range named.FindAllStringSubmatch(string(html), -1) {
		_, name, _ := strings.Cut(strings.TrimPrefix(one[1], prefix), "/")
		have[name] = true
	}
	version, _, _ := strings.Cut(string(html[bytes.Index(html, []byte("/v-"))+1:]), "/")
	for name := range have {
		if path.Ext(name) != ".js" {
			continue
		}
		_, _, body := ask(t, prefix+version+"/"+name, nil)
		for _, one := range regexp.MustCompile(`(?m)^(?:import|export)\b[^;]*?from '(\.[^']+)'`).FindAllStringSubmatch(string(body), -1) {
			if other := path.Join(path.Dir(name), one[1]); !have[other] {
				t.Errorf("%s needs %s, which the page does not name", name, other)
			}
		}
	}
	if !have["js/views/station.js"] || !have["js/lib/dom.js"] || have["js/views/settings.js"] {
		t.Error("the page names other files than those of the first screen")
	}
}

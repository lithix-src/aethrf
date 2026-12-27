package scenario

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/config"
)

type answer struct {
	StatusCode int
	Header     http.Header
}

func fetch(t *testing.T, method, url string) (answer, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return answer{resp.StatusCode, resp.Header}, string(body)
}

func TestUI_IsServedOnTheNetworkPort(t *testing.T) {
	addr := freeAddress(t)
	boot(t, config.Network{Listen: addr})
	base := "http://" + addr
	eventually(t, "the port answers", func() bool { return status(&http.Client{}, base+"/v1/health", "") == 200 })

	page, html := fetch(t, "GET", base+"/")
	if page.StatusCode != 200 || !strings.HasPrefix(page.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("GET /: %d %s", page.StatusCode, page.Header.Get("Content-Type"))
	}
	// No foreign code, no inline code, no framing, and nothing leaves for another host.
	policy := page.Header.Get("Content-Security-Policy")
	for _, want := range []string{"default-src 'none'", "script-src 'self'", "connect-src 'self'", "frame-ancestors 'none'"} {
		if !strings.Contains(policy, want) {
			t.Errorf("content policy %q lacks %s", policy, want)
		}
	}
	if strings.Contains(policy, "unsafe") || page.Header.Get("Referrer-Policy") != "no-referrer" || page.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("headers %v", page.Header)
	}
	assets := regexp.MustCompile(`(?:src|href)="(/assets/[^"]+)"`).FindAllStringSubmatch(html, -1)
	if len(assets) < 2 {
		t.Fatalf("the page names %d assets", len(assets))
	}
	for _, a := range assets {
		resp, _ := fetch(t, "GET", base+a[1])
		if resp.StatusCode != 200 || strings.HasPrefix(resp.Header.Get("Content-Type"), "text/plain") {
			t.Errorf("%s: %d %s", a[1], resp.StatusCode, resp.Header.Get("Content-Type"))
		}
	}

	// The UI takes nothing away from the API, and shows no evidence by itself.
	for _, c := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/v1/station", 401}, {"GET", "/nothing", 404}, {"GET", "/assets/", 404}, {"GET", "/assets/nothing.js", 404},
		{"GET", "/assets/../../go.mod", 404}, {"POST", "/", 404},
	} {
		if resp, _ := fetch(t, c.method, base+c.path); resp.StatusCode != c.status {
			t.Errorf("%s %s: %d, want %d", c.method, c.path, resp.StatusCode, c.status)
		}
	}
}

// The map comes from the station too, so that it works without the internet and no other
// host learns which part of the world someone looks at.
func TestU_TheMapIsServedByTheStation(t *testing.T) {
	addr := freeAddress(t)
	boot(t, config.Network{Listen: addr})
	base := "http://" + addr
	eventually(t, "the port answers", func() bool { return status(&http.Client{}, base+"/v1/health", "") == 200 })
	// The whole world, and the part with Los Angeles.
	for name, want := range map[string]string{"world": `"land"`, "30_-120": "Los Angeles"} {
		resp, body := fetch(t, "GET", base+"/assets/map/"+name+".json")
		if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") || !strings.Contains(body, want) {
			t.Errorf("%s: %d %s, %d bytes", name, resp.StatusCode, resp.Header.Get("Content-Type"), len(body))
		}
	}
}

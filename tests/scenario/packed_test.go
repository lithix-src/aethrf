package scenario

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/lithix-src/aetherrf/internal/config"
)

// Large answers travel packed to whoever can unpack them, and as they always were to everyone else.
func TestAnswersTravelPacked(t *testing.T) {
	owner := boot(t, config.Network{})
	eventually(t, "the socket answers", func() bool { return status(owner, "http://station/v1/health", "") == 200 })
	ask := func(path, accept string) (encoding, vary string, body []byte) {
		req, err := http.NewRequest(http.MethodGet, "http://station"+path, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Accept-Encoding", accept) // So that Go does not unpack it by itself.
		resp, err := owner.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		if body, err = io.ReadAll(resp.Body); err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: %d %v", path, resp.StatusCode, err)
		}
		return resp.Header.Get("Content-Encoding"), resp.Header.Get("Vary"), body
	}
	how, vary, whole := ask("/v1/bands", "identity")
	if how != "" || vary != "Accept-Encoding" || !json.Valid(whole) {
		t.Fatalf("not asked for: %q %q", how, vary)
	}
	for _, refused := range []string{"br", "gzip;q=0"} {
		if how, _, body := ask("/v1/bands", refused); how != "" || !bytes.Equal(body, whole) {
			t.Errorf("%s: %q, %d bytes", refused, how, len(body))
		}
	}
	how, vary, small := ask("/v1/bands", "gzip, deflate, br")
	if how != "gzip" || vary != "Accept-Encoding" || len(small)*2 > len(whole) {
		t.Fatalf("%q %q, %d bytes of %d", how, vary, len(small), len(whole))
	}
	z, err := gzip.NewReader(bytes.NewReader(small))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(z); err != nil || !bytes.Equal(got, whole) {
		t.Errorf("unpacked it is not the same: %v", err)
	}
	// Packing a short answer makes it no shorter.
	if how, _, body := ask("/v1/health", "gzip"); how != "" || !json.Valid(body) {
		t.Errorf("a short answer: %q", how)
	}
}

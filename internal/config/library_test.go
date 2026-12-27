package config

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

const nothingElse = "station_id: roof\nmode: simulation\ndata_dir: /tmp/x\nsocket: /tmp/x/s.sock\n"

// The sample in the document is what owners copy, so it has to be accepted as it is.
func TestTheDocumentedMethodIsAccepted(t *testing.T) {
	raw, err := os.ReadFile("../../docs/LIBRARY.md")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile("(?s)```yaml\n(scan_library:.*?)```").FindSubmatch(raw)
	if m == nil {
		t.Fatal("docs/LIBRARY.md has no sample of scan_library")
	}
	c, err := Parse([]byte(nothingElse+string(m[1])), none)
	if err != nil || len(c.Library) != 1 {
		t.Fatalf("%v %+v", err, c.Library)
	}
	for old, spoiled := range map[string]string{"aetherrf_submit_scan": "aetherrf_transmit", "[find-devices-433]": "[no-such-recipe]", "use_when:": "use_wen:"} {
		if _, err := Parse([]byte(nothingElse+strings.Replace(string(m[1]), old, spoiled, 1)), none); err == nil {
			t.Errorf("%s was accepted", spoiled)
		}
	}
}

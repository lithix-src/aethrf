package contract

import (
	"slices"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/stations"
)

// What is passed on to another station is every read of the contract that observe allows, but these.
var notPassedOn = map[string]string{
	"/v1/stations":                 "two stations that know each other would ask in a circle",
	"/v1/stations/{other_id}/read": "the same",
	"/v1/stations/{other_id}/file": "the same",
	"/v1/together":                 "asks what could be started there, and nothing can",
	"/v1/jobs/{job_id}/live":       "holds a connection open, and that login has no live session",
}

func TestOnlyReadsArePassedOn(t *testing.T) {
	known := map[string]bool{}
	for _, o := range operations(t) {
		if o.method != "GET" {
			continue
		}
		known[o.path] = true
		passed := slices.Contains(stations.Paths, o.path) || slices.Contains(stations.Files, o.path)
		want := o.tier == "observe" && notPassedOn[o.path] == ""
		if passed != want {
			t.Errorf("%s, tier %s: passed on %v, want %v", o.path, o.tier, passed, want)
		}
		json := false
		for _, r := range o.op.Responses.Codes.FromOldest() {
			for media := range r.Content.KeysFromOldest() {
				json = json || media == "application/json"
			}
		}
		if want && json == slices.Contains(stations.Files, o.path) {
			t.Errorf("%s is on the wrong list", o.path)
		}
	}
	for _, path := range slices.Concat(stations.Paths, stations.Files) {
		if !known[path] || strings.HasPrefix(path, "/v1/admin/") {
			t.Errorf("%s is no read of the contract", path)
		}
	}
}

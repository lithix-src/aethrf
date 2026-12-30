package main

import (
	"context"
	"net"
	"net/netip"
	"strings"

	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// besideCabin is the made-up network of a scripted model, in which a second test station on this
// computer can still be reached.
type besideCabin struct{ *testkit.Model }

func (n besideCabin) Lookup(ctx context.Context, host string) ([]netip.Addr, error) {
	if host == "127.0.0.1" {
		return models.Real{}.Lookup(ctx, host)
	}
	return n.Model.Lookup(ctx, host)
}

func (n besideCabin) Dial(ctx context.Context, address string) (net.Conn, error) {
	if strings.HasPrefix(address, "127.0.0.1:") {
		return models.Real{}.Dial(ctx, address)
	}
	return n.Model.Dial(ctx, address)
}

// askedOfCabin reads the newest record of the station “Cabin”, first in the list and then by itself.
func askedOfCabin(last string) (testkit.ModelSay, bool) {
	use := func(arguments string) (testkit.ModelSay, bool) {
		return testkit.ModelSay{Uses: []testkit.ModelUse{{Tool: "aetherrf_read_other_station", Arguments: arguments}}}, true
	}
	if strings.Contains(last, "What did Cabin record") {
		return use(`{"other_id":"cabin","what":"observations","limit":1}`)
	}
	if !strings.Contains(last, "from the other station “Cabin”") {
		return testkit.ModelSay{}, false
	}
	if strings.Contains(last, `"what":"observation"`) {
		_, after, _ := strings.Cut(last, "Source [")
		number, _, _ := strings.Cut(after, "]")
		return testkit.ModelSay{Text: "Cabin recorded FM radio [" + number + "]."}, true
	}
	_, after, _ := strings.Cut(last, `"id":"obs_`)
	id, _, _ := strings.Cut(after, `"`)
	return use(`{"other_id":"cabin","what":"observation","observation_id":"obs_` + id + `"}`)
}

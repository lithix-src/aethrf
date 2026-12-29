package config

import (
	"strings"
	"testing"
)

func TestHowLongAChainOfFollowUpsMayBe(t *testing.T) {
	for given, want := range map[string]int{"": 3, "policy: { allow_manual_overrides: true }\n": 3, "policy: { follow_up_depth: 0 }\n": 0, "policy: { follow_up_depth: 10 }\n": 10} {
		c, err := Parse([]byte(minimal+given), none)
		if err != nil {
			t.Fatalf("%q: %v", given, err)
		}
		if got := c.Policy.FollowUpDepth(); got != want {
			t.Errorf("%q: depth %d, want %d", given, got, want)
		}
	}
	for _, bad := range []string{"-1", "11"} {
		if _, err := Parse([]byte(minimal+"policy: { follow_up_depth: "+bad+" }\n"), none); err == nil || !strings.Contains(err.Error(), "follow_up_depth") {
			t.Errorf("%s: got %v, want an error about follow_up_depth", bad, err)
		}
	}
}

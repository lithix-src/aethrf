package config

import (
	"strings"
	"testing"
	"time"
)

func TestRefreshIsOnUnlessTheOwnerTurnsItOff(t *testing.T) {
	const base = "station_id: a\nmode: simulation\n"
	for _, one := range []struct {
		name, more, env string
		want            time.Duration
		wrong           string
	}{
		{name: "nothing said", want: 30 * time.Minute},
		{name: "in the file", more: "refresh: { every: 2h }\n", want: 2 * time.Hour},
		{name: "off", more: "refresh: { every: 0s }\n", want: 0},
		{name: "the variable wins", more: "refresh: { every: 2h }\n", env: "15m", want: 15 * time.Minute},
		{name: "too often", more: "refresh: { every: 1m }\n", wrong: "refresh.every 1m0s must be"},
		{name: "no time", env: "often", wrong: `AETHERRF_REFRESH_EVERY "often" must be a time`},
	} {
		t.Run(one.name, func(t *testing.T) {
			c, err := Parse([]byte(base+one.more), func(name string) string {
				if name == "AETHERRF_REFRESH_EVERY" {
					return one.env
				}
				return ""
			})
			if one.wrong != "" {
				if err == nil || !strings.Contains(err.Error(), one.wrong) {
					t.Fatalf("error %v, want %q", err, one.wrong)
				}
				return
			}
			if err != nil || c.Refresh.Every != one.want {
				t.Errorf("every %v, %v; want %v", c.Refresh.Every, err, one.want)
			}
		})
	}
}

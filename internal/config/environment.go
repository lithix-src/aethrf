package config

import (
	"fmt"
	"strconv"
	"strings"
)

// environment puts AETHERRF_* variables in the place of settings, and returns which variable
// each of those settings came from.
func environment(f *file, getenv func(string) string) (map[string]string, error) {
	from := map[string]string{}
	set := func(setting, name string, use func(value string)) {
		if v := getenv(name); v != "" {
			use(v)
			from[setting] = name
		}
	}
	text := func(into *string) func(string) { return func(v string) { *into = v } }
	list := func(into *[]string) func(string) {
		return func(v string) {
			*into = strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' })
		}
	}
	var wrong error
	yes := func(name string, into *bool) func(string) {
		return func(v string) {
			on, err := strconv.ParseBool(v)
			if err != nil {
				wrong = fmt.Errorf("%s %q must be true or false", name, v)
			}
			*into = on
		}
	}
	set("station_id", "AETHERRF_STATION_ID", text(&f.StationID))
	set("mode", "AETHERRF_MODE", text(&f.Mode))
	set("data_dir", "AETHERRF_DATA_DIR", text(&f.DataDir))
	set("socket", "AETHERRF_SOCKET", text(&f.Socket))
	set("log_level", "AETHERRF_LOG_LEVEL", text(&f.LogLevel))
	set("limits.size", "AETHERRF_LIMITS_SIZE", text(&f.Limits.Size))
	set("speech.socket", "AETHERRF_SPEECH_SOCKET", text(&f.Speech.Socket))
	set("speech.directory", "AETHERRF_SPEECH_DIR", text(&f.Speech.Directory))
	set("speech.enabled", "AETHERRF_VOICE", yes("AETHERRF_VOICE", &f.Speech.Enabled))
	set("research.contact", "AETHERRF_RESEARCH_CONTACT", text(&f.Research.Contact))
	set("network.listen", "AETHERRF_LISTEN", text(&f.Network.Listen))
	set("network.addresses", "AETHERRF_ADDRESSES", list(&f.Network.Addresses))
	set("network.direct_listen", "AETHERRF_DIRECT_LISTEN", text(&f.Network.DirectListen))
	set("network.direct_names", "AETHERRF_DIRECT_NAMES", list(&f.Network.DirectNames))
	set("network.guest_listen", "AETHERRF_GUEST_LISTEN", text(&f.Network.GuestListen))
	set("network.guest_address", "AETHERRF_GUEST_ADDRESS", text(&f.Network.GuestAddress))
	set("network.allow_plaintext", "AETHERRF_ALLOW_PLAINTEXT", yes("AETHERRF_ALLOW_PLAINTEXT", &f.Network.AllowPlaintext))
	set("mcp.enabled", "AETHERRF_MCP", yes("AETHERRF_MCP", &f.MCP.Enabled))
	set("refresh.every", "AETHERRF_REFRESH_EVERY", func(v string) {
		f.Refresh.Every = new(duration)
		if f.Refresh.Every.UnmarshalText([]byte(v)) != nil {
			wrong = fmt.Errorf("AETHERRF_REFRESH_EVERY %q must be a time such as 30m, or 0s for never", v)
		}
	})
	return from, wrong
}

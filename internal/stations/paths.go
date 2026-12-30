package stations

import (
	"net/url"
	"regexp"
	"strings"
)

// Paths are what another station can be asked for: every operation of the contract that observe
// allows, but live streams, what could be received there, and the stations that it knows. A test
// compares them.
var Paths = []string{
	"/v1/me", "/v1/station", "/v1/receivers", "/v1/limits", "/v1/outputs", "/v1/capabilities", "/v1/duties", "/v1/coverage",
	"/v1/profiles", "/v1/profiles/{profile_id}/estimate",
	"/v1/observations", "/v1/observations/{observation_id}", "/v1/observations/{observation_id}/spectrum", "/v1/observations/{observation_id}/spectrum/outline",
	"/v1/observations/{observation_id}/diff", "/v1/observations/{observation_id}/changes", "/v1/observations/{observation_id}/highlights",
	"/v1/observations/{observation_id}/snapshot", "/v1/observations/{observation_id}/aircraft", "/v1/observations/{observation_id}/ships",
	"/v1/observations/{observation_id}/devices", "/v1/observations/{observation_id}/interpretations",
	"/v1/positions", "/v1/highlights", "/v1/spectra", "/v1/signals", "/v1/frequencies/{frequency_hz}", "/v1/frequencies/{frequency_hz}/levels",
	"/v1/visuals", "/v1/processing", "/v1/bands", "/v1/finder", "/v1/library", "/v1/library/{method_id}", "/v1/kinds", "/v1/kinds/{kind_id}",
	"/v1/logs", "/v1/logs/problems", "/v1/events", "/v1/jobs", "/v1/jobs/{job_id}",
}

// Files are what is no JSON there.
var Files = []string{"/v1/recordings/{recording_id}/audio", "/v1/videos/{video_id}/file", "/v1/pictures/{picture_id}/file"}

var name = regexp.MustCompile(`^[A-Za-z0-9_:-][A-Za-z0-9_.:-]{0,127}$`)

// allowed returns a path as it is sent, if it is on the list. It is put together anew, so that
// nothing else can be in it.
func allowed(list []string, wanted string) (string, bool) {
	path, query, _ := strings.Cut(wanted, "?")
	values, err := url.ParseQuery(query)
	if err != nil {
		return "", false
	}
	for _, one := range list {
		if !matches(one, path) {
			continue
		}
		if len(values) > 0 {
			path += "?" + values.Encode()
		}
		return path, true
	}
	return "", false
}

func matches(pattern, path string) bool {
	want, got := strings.Split(pattern, "/"), strings.Split(path, "/")
	if len(want) != len(got) {
		return false
	}
	for i, part := range want {
		if strings.HasPrefix(part, "{") {
			if !name.MatchString(got[i]) {
				return false
			}
		} else if part != got[i] {
			return false
		}
	}
	return true
}

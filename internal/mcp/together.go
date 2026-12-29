package mcp

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
)

// receiving is what others can join, for a model.
type receiving struct {
	Class      string `json:"class"`
	FromHz     int64  `json:"from_hz"`
	ToHz       int64  `json:"to_hz"`
	Broadcasts int    `json:"broadcasts"`
	EndsBy     string `json:"ends_by"`
}

// checkTogether asks which broadcasts could play at once.
func checkTogether(c *call) (object, error) {
	a, err := args[struct {
		Frequencies []int64 `json:"frequencies_hz"`
		ProfileID   string  `json:"profile_id"`
		MakeRoom    bool    `json:"make_room"`
	}](c)
	if err != nil {
		return nil, err
	}
	var list []string
	for _, hz := range a.Frequencies {
		list = append(list, strconv.FormatInt(hz, 10))
	}
	q := url.Values{"frequency_hz": {strings.Join(list, ",")}}
	if a.ProfileID != "" {
		q.Set("profile_id", a.ProfileID)
	}
	if a.MakeRoom {
		q.Set("make_room", "true")
	}
	var out struct {
		All        bool            `json:"all"`
		Broadcasts json.RawMessage `json:"broadcasts"`
		Decoders   json.RawMessage `json:"decoders"`
	}
	if err := c.get("/v1/together", q, &out); err != nil {
		return nil, err
	}
	c.suggest("aetherrf_list_profiles", nil, "Find the profile that listens or watches. Then ask for each broadcast that fits by itself, in the order that is given.")
	c.suggest("aetherrf_get_status", nil, "See what the radios do now.")
	return object{"all": out.All, "broadcasts": out.Broadcasts, "decoders": out.Decoders}, nil
}

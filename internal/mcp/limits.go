package mcp

// readLimits leaves out the ranges and the other sizes, which only matter to someone who can
// change the limits.
func readLimits(c *call) (object, error) {
	var in struct {
		Size   string `json:"size"`
		Limits []struct {
			Name    string `json:"name"`
			Group   string `json:"group"`
			Title   string `json:"title"`
			About   string `json:"about"`
			Unit    string `json:"unit"`
			Value   int64  `json:"value"`
			Default int64  `json:"default"`
		} `json:"limits"`
	}
	if err := c.get("/v1/limits", nil, &in); err != nil {
		return nil, err
	}
	c.suggest("aetherrf_get_status", nil, "See what the station is doing now.")
	return object{"size": in.Size, "limits": in.Limits}, nil
}

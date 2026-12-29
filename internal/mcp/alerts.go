package mcp

// alert is a message of weather radio, as the API has it. Of its areas an agent gets the names.
type alert struct {
	Event  string `json:"event"`
	Title  string `json:"title"`
	Kind   string `json:"kind"`
	Sender string `json:"sender"`
	Areas  []struct {
		Title string `json:"title"`
	} `json:"areas"`
	Station   string `json:"station"`
	Issued    string `json:"issued_at"`
	Until     string `json:"until"`
	Received  string `json:"received_at"`
	Ended     string `json:"ended_at"`
	Confirmed bool   `json:"confirmed"`
}

func briefly(alerts []alert) []object {
	out := make([]object, 0, len(alerts))
	for _, a := range alerts {
		areas := make([]string, 0, len(a.Areas))
		for _, one := range a.Areas {
			areas = append(areas, one.Title)
		}
		one := object{
			"event": a.Event, "title": a.Title, "kind": a.Kind, "station": a.Station, "areas": areas,
			"issued_at": a.Issued, "until": a.Until, "received_at": a.Received, "confirmed": a.Confirmed,
		}
		set(one, "sender", a.Sender)
		set(one, "ended_at", a.Ended)
		out = append(out, one)
	}
	return out
}

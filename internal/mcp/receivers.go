package mcp

import (
	"slices"

	"github.com/lithix-src/aetherrf/internal/radios"
)

// radio is one of the station's radios, as the API shows it.
type radio struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Model         string     `json:"model"`
	State         string     `json:"state"`
	Reason        string     `json:"reason"`
	ActiveJobID   string     `json:"active_job_id"`
	StopRequested bool       `json:"stop_requested"`
	GivesWay      bool       `json:"gives_way"`
	Classes       []string   `json:"classes"`
	FromHz        int64      `json:"from_hz"`
	ToHz          int64      `json:"to_hz"`
	Receiving     *receiving `json:"receiving"`
	Antenna       struct {
		Name string `json:"name"`
	} `json:"antenna"`
}

func (c *call) radios() ([]radio, error) {
	var out struct {
		Receivers []radio `json:"receivers"`
	}
	err := c.get("/v1/receivers", nil, &out)
	return out.Receivers, err
}

// showRadios lists them for a model. held says that the owner stopped the station.
func showRadios(all []radio, held bool) []object {
	out := []object{}
	for _, r := range all {
		o := object{
			"id": r.ID, "name": r.Name, "model": r.Model, "state": r.State, "classes": r.Classes, "antenna": r.Antenna.Name,
			"from_hz": r.FromHz, "to_hz": r.ToHz,
			"free": !held && (r.ActiveJobID == "" || r.GivesWay) && !r.StopRequested,
		}
		set(o, "reason", r.Reason)
		set(o, "receiving", r.Receiving)
		out = append(out, o)
	}
	return out
}

// allBroken reports whether no radio can receive now.
func allBroken(all []radio) bool {
	return !slices.ContainsFunc(all, func(r radio) bool { return r.State != "error" && r.State != "unavailable" })
}

// unlessMain leaves out the first radio, so that a station with one never talks about it.
func unlessMain(id string) string {
	if id == radios.Main {
		return ""
	}
	return id
}

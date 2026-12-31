package mcp

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// Recipe is one that the station has, without those of the finder.
type Recipe struct {
	ID    string        `json:"id"`
	Title string        `json:"title"`
	Class profile.Class `json:"class"`
	Sweep *struct {
		StartHz int64 `json:"start_hz"`
		StopHz  int64 `json:"stop_hz"`
	} `json:"spectrum_sweep"`
}

// Now is what the station can use at this moment.
type Now struct {
	Classes   map[profile.Class]bool
	Recipes   []Recipe
	Held      bool   // By the emergency stop.
	Simulated bool   // Everything it receives is made up.
	Fault     string // Why the last attempt to use the receiver failed, if it did.
}

// Line is one of those about what happened lately.
type Line struct {
	Topic string    `json:"topic"`
	Text  string    `json:"text"`
	At    time.Time `json:"at"`
}

// Lately asks the API as p what happened in the last days, newest first.
func (b *Toolbox) Lately(ctx context.Context, p authority.Principal) ([]Line, error) {
	var got struct {
		Items []Line `json:"items"`
	}
	err := b.asked(ctx, p.Reading()).get("/v1/lately", nil, &got)
	return got.Items, err
}

// Now asks the API as p, so that nothing about the station is written down twice.
func (b *Toolbox) Now(ctx context.Context, p authority.Principal) (Now, error) {
	c := b.asked(ctx, p.Reading())
	var can struct {
		Classes []struct {
			Class     profile.Class `json:"class"`
			Available bool          `json:"available"`
		} `json:"profile_classes"`
	}
	var is station
	var has struct {
		Profiles []Recipe `json:"profiles"`
	}
	for path, out := range map[string]any{"/v1/capabilities": &can, "/v1/station": &is, "/v1/profiles": &has} {
		if err := c.get(path, nil, out); err != nil {
			return Now{}, err
		}
	}
	now := Now{Classes: map[profile.Class]bool{}, Recipes: has.Profiles, Held: is.Hold != nil, Simulated: is.Mode == "simulation"}
	for _, one := range can.Classes {
		now.Classes[one.Class] = one.Available
	}
	if is.Receiver.State == "error" || is.Receiver.State == "unavailable" {
		now.Fault = is.Receiver.Reason
	}
	return now, nil
}

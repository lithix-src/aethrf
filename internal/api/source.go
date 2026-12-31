package api

import (
	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/live"
	"github.com/lithix-src/aetherrf/internal/mesh"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/research"
	"github.com/lithix-src/aetherrf/internal/root"
	"github.com/lithix-src/aetherrf/internal/speech"
	"github.com/lithix-src/aetherrf/internal/toolservers"
	"github.com/lithix-src/aetherrf/internal/whereabouts"
)

// Source provides live state. Asking for it never touches hardware.
type Source interface {
	Live() Live
	// Session returns what can be watched of a job, or nil if there is nothing.
	Session(jobID string) *live.Session
	// Connected lists the radios that the system knows. It opens none of them.
	Connected() ([]radios.Found, error)
	// Connections lists the models that the owner configured. It connects to nothing.
	Connections() []models.State
	// Speech is how the station hears and speaks. It touches no radio.
	Speech() *speech.Set
	// Place is where we are, and StationPlace where the station is, if someone said it.
	Place() (whereabouts.Place, bool)
	StationPlace() (whereabouts.Place, bool)
	// Sources are what takes part beside the station's own radios, with what they found.
	Sources() []mesh.Source
	// People are those who may be asked where they are. Door says whether a link of theirs leads here.
	People() []whereabouts.Person
	Door() string
	// Root knows who has unlocked an owner's rights.
	Root() *root.Set
	// Research knows where on the internet the local agent may search. The API never searches.
	Research() *research.Set
	// ToolServers are programs of the owner's, without their tokens. UsableTools are those of
	// their tools that the local agent has when p asks.
	ToolServers() []toolservers.Server
	UsableTools(p authority.Principal) []toolservers.Offer
}

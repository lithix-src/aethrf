// Package contract holds the tools that agents see, as they are written in this directory.
// The station serves these files, so what clients get cannot differ from the contract.
package contract

import _ "embed" // For the files below.

var (
	//go:embed shared.yaml
	shared []byte
	//go:embed read.yaml
	read []byte
	//go:embed finder.yaml
	find []byte
	//go:embed lookup.yaml
	lookup []byte
	//go:embed channels.yaml
	channels []byte
	//go:embed refresh.yaml
	refresh []byte
	//go:embed library.yaml
	library []byte
	//go:embed logs.yaml
	logs []byte
	//go:embed visuals.yaml
	visuals []byte
	//go:embed outputs.yaml
	outputs []byte
	//go:embed together.yaml
	together []byte
	//go:embed dashboard.yaml
	dashboard []byte
	//go:embed place.yaml
	place []byte
	//go:embed mesh.yaml
	mesh []byte
	//go:embed operate.yaml
	operate []byte
	//go:embed manage.yaml
	manage []byte
)

// Document returns the files as one YAML document.
func Document() []byte {
	var out []byte
	for _, part := range [][]byte{shared, read, find, lookup, channels, refresh, library, logs, visuals, outputs, together, dashboard, place, mesh, operate, manage} {
		out = append(append(out, part...), '\n')
	}
	return out
}

// Command basemap makes the map that the web page shows, from the GeoJSON files of Natural
// Earth. `task ui:basemap` fetches those and runs it. The station never runs it: the result is
// committed, and is part of the binary.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
)

const (
	tileDeg   = 15    // Width and height of a tile.
	perDegree = 1000  // Steps of a tile's coordinates: about 100 m.
	tolerance = 0.004 // How far a simplified line may be off, in degrees. The source is off by more.

	worldPerDegree = 100
	worldTolerance = 0.08
)

type point [2]float64

type feature struct {
	Properties map[string]any
	Geometry   struct {
		Type        string
		Coordinates json.RawMessage
	}
}

// tile is one file. Lines are x, y and then steps, in units from its southwest corner. Names
// have the zoom from which on they are shown, times ten.
type tile struct {
	PerDegree int      `json:"per_degree"`
	Land      [][]int  `json:"land,omitempty"`
	Lakes     [][]int  `json:"lakes,omitempty"`
	Borders   [][]int  `json:"borders,omitempty"`
	States    [][]int  `json:"states,omitempty"`
	Towns     [][]any  `json:"towns,omitempty"`
	Ports     [][]any  `json:"ports,omitempty"`
	Airports  [][]any  `json:"airports,omitempty"`
	Tiles     []string `json:"tiles,omitempty"` // Only in the world: which other files exist.
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: basemap <directory with GeoJSON> <output directory>")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "basemap:", err)
		os.Exit(1)
	}
}

func run(from, to string) error {
	src := source{dir: from}
	land := append(src.lines("ne_10m_land", most(50)), src.lines("ne_10m_minor_islands", nil)...)
	lakes := src.lines("ne_10m_lakes", nil)
	borders := src.lines("ne_10m_admin_0_boundary_lines_land", nil)
	states := src.lines("ne_10m_admin_1_states_provinces_lines", most(7))
	towns := src.names("ne_10m_populated_places_simple", func(p map[string]any) float64 { return number(p, "min_zoom") })
	ports := src.names("ne_10m_ports", func(p map[string]any) float64 { return number(p, "scalerank") + 1 })
	airports := src.names("ne_10m_airports", func(p map[string]any) float64 { return max(5, number(p, "scalerank")+1) })
	world := tile{
		PerDegree: worldPerDegree,
		Land:      cut(simplified(src.lines("ne_50m_land", nil), worldTolerance), -180, -90, 360, worldPerDegree, true),
		Lakes:     cut(simplified(src.lines("ne_50m_lakes", most(2)), worldTolerance), -180, -90, 360, worldPerDegree, true),
		Borders:   cut(simplified(borders, worldTolerance), -180, -90, 360, worldPerDegree, false),
	}
	if src.err != nil {
		return src.err
	}
	for _, set := range []*[][]point{&land, &lakes, &borders, &states} {
		*set = simplified(*set, tolerance)
	}
	for south := -90; south < 90; south += tileDeg {
		for west := -180; west < 180; west += tileDeg {
			x, y := float64(west), float64(south)
			t := tile{
				PerDegree: perDegree,
				Land:      cut(land, x, y, tileDeg, perDegree, true),
				Lakes:     cut(lakes, x, y, tileDeg, perDegree, true),
				Borders:   cut(borders, x, y, tileDeg, perDegree, false),
				States:    cut(states, x, y, tileDeg, perDegree, false),
				Towns:     within(towns, x, y), Ports: within(ports, x, y), Airports: within(airports, x, y),
			}
			if len(t.Land)+len(t.Towns)+len(t.Ports)+len(t.Airports) == 0 {
				continue // Open sea.
			}
			name := fmt.Sprintf("%d_%d", south, west)
			world.Tiles = append(world.Tiles, name)
			if err := write(to, name, t); err != nil {
				return err
			}
		}
	}
	return write(to, "world", world)
}

func write(dir, name string, t tile) error {
	raw, err := json.Marshal(t)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name+".json"), append(raw, '\n'), 0o644) //nolint:gosec // Public data.
}

type source struct {
	dir string
	err error
}

func (s *source) read(name string) []feature {
	var all struct{ Features []feature }
	raw, err := os.ReadFile(filepath.Join(s.dir, name+".geojson"))
	if err == nil {
		err = json.Unmarshal(raw, &all)
	}
	if err != nil && s.err == nil {
		s.err = fmt.Errorf("%s: %w", name, err)
	}
	return all.Features
}

func number(p map[string]any, name string) float64 {
	n, _ := p[name].(float64)
	return n
}

// most keeps what Natural Earth shows at this zoom or before.
func most(zoom float64) func(map[string]any) bool {
	return func(p map[string]any) bool { return max(number(p, "min_zoom"), number(p, "MIN_ZOOM")) <= zoom }
}

// lines returns every ring and line of a file.
func (s *source) lines(name string, keep func(map[string]any) bool) [][]point {
	var out [][]point
	for _, f := range s.read(name) {
		if keep != nil && !keep(f.Properties) {
			continue
		}
		var err error
		switch raw := f.Geometry.Coordinates; f.Geometry.Type {
		case "LineString":
			var one []point
			err = json.Unmarshal(raw, &one)
			out = append(out, one)
		case "Polygon", "MultiLineString":
			var some [][]point
			err = json.Unmarshal(raw, &some)
			out = append(out, some...)
		case "MultiPolygon":
			var many [][][]point
			err = json.Unmarshal(raw, &many)
			out = append(out, slices.Concat(many...)...)
		}
		if err != nil && s.err == nil {
			s.err = fmt.Errorf("%s: %w", name, err)
		}
	}
	return out
}

type label struct {
	name string
	at   point
	zoom float64
}

func (s *source) names(file string, zoom func(map[string]any) float64) []label {
	var out []label
	for _, f := range s.read(file) {
		var at point
		name, _ := f.Properties["name"].(string)
		if json.Unmarshal(f.Geometry.Coordinates, &at) == nil && name != "" {
			out = append(out, label{name, at, zoom(f.Properties)})
		}
	}
	// The important ones first, because the page leaves out names that would cover another.
	slices.SortStableFunc(out, func(a, b label) int { return int(math.Round(10 * (a.zoom - b.zoom))) })
	return out
}

func within(all []label, west, south float64) [][]any {
	var out [][]any
	for _, l := range all {
		x, y := l.at[0]-west, l.at[1]-south
		if x >= 0 && y >= 0 && x < tileDeg && y < tileDeg {
			out = append(out, []any{l.name, units(x, perDegree), units(y, perDegree), units(l.zoom, 10)})
		}
	}
	return out
}

func units(v float64, per int) int { return int(math.Round(v * float64(per))) }

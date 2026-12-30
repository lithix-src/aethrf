package whereabouts

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"slices"
	"strconv"
	"strings"
)

// NamesAccuracyM is how far off a name on the map may be.
const NamesAccuracyM = 1000

// Name is a town, an airport or a port.
type Name struct {
	Kind, Name string
	Point
}

// Kinds are what the map has names of.
var Kinds = []string{"towns", "airports", "ports"}

// ReadNames collects the names from the tiles of the station's map.
func ReadNames(tiles fs.FS) ([]Name, error) {
	files, err := fs.Glob(tiles, "*_*.json")
	if err != nil {
		return nil, err
	}
	var out []Name
	for _, file := range files {
		// The name of a tile is its corner in the south-west.
		lat, lon, _ := strings.Cut(strings.TrimSuffix(file, ".json"), "_")
		south, err1 := strconv.ParseFloat(lat, 64)
		west, err2 := strconv.ParseFloat(lon, 64)
		if err := errors.Join(err1, err2); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		raw, err := fs.ReadFile(tiles, file)
		if err != nil {
			return nil, err
		}
		var tile struct {
			PerDegree float64             `json:"per_degree"`
			Towns     [][]json.RawMessage `json:"towns"`
			Airports  [][]json.RawMessage `json:"airports"`
			Ports     [][]json.RawMessage `json:"ports"`
		}
		if err := json.Unmarshal(raw, &tile); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		for i, list := range [][][]json.RawMessage{tile.Towns, tile.Airports, tile.Ports} {
			for _, one := range list {
				n, x, y := Name{Kind: Kinds[i]}, 0.0, 0.0
				if len(one) < 3 || json.Unmarshal(one[0], &n.Name) != nil || json.Unmarshal(one[1], &x) != nil || json.Unmarshal(one[2], &y) != nil {
					return nil, fmt.Errorf("%s has a name that is none", file)
				}
				n.Latitude, n.Longitude = math.Round((south+y/tile.PerDegree)*1000)/1000, math.Round((west+x/tile.PerDegree)*1000)/1000
				out = append(out, n)
			}
		}
	}
	return out, nil
}

// Near is something with its distance from us in meters.
type Near struct {
	Name
	Meters float64
}

// Nearest returns up to limit names of a kind with part in them, the nearest first.
func Nearest(all []Name, from Point, kind, part string, limit int) []Near {
	part = strings.ToLower(part)
	var out []Near
	for _, n := range all {
		if n.Kind == kind && strings.Contains(strings.ToLower(n.Name), part) {
			out = append(out, Near{n, Distance(from, n.Point)})
		}
	}
	slices.SortFunc(out, func(a, b Near) int {
		if a.Meters < b.Meters {
			return -1
		}
		return 1
	})
	return out[:min(limit, len(out))]
}

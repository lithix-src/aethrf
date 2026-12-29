package same

import (
	_ "embed"
	"strings"
	"sync"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

//go:embed areas.txt
var areasFile string

// waters are the areas off the coast and on the great lakes, by their first two digits. Their
// last three digits are zones that have no short names.
var waters = map[string]string{
	"57": "the Pacific off the West Coast",
	"58": "the waters around Alaska",
	"59": "the Pacific around Hawaii",
	"61": "the Pacific around American Samoa",
	"65": "the Pacific around the Mariana Islands",
	"73": "the Atlantic off the East Coast, north of Currituck Beach",
	"75": "the Atlantic off the East Coast, south of Currituck Beach, and the Caribbean",
	"77": "the Gulf Coast",
	"91": "Lake Superior",
	"92": "Lake Michigan",
	"93": "Lake Huron",
	"94": "Lake St. Clair",
	"96": "Lake Erie",
	"97": "Lake Ontario",
	"98": "the St. Lawrence River",
}

// parts are the ninths of a county, by the first digit.
var parts = []string{"", "Northwest of ", "North of ", "Northeast of ", "West of ", "Center of ", "East of ", "Southwest of ", "South of ", "Southeast of "}

type state struct {
	name     string
	counties map[string]string
}

var states = sync.OnceValue(func() map[string]state {
	out := map[string]state{}
	for line := range strings.Lines(areasFile) {
		code, rest, ok := strings.Cut(strings.TrimSpace(line), "|")
		name, counties, more := strings.Cut(rest, "|")
		if !ok || !more {
			continue
		}
		s := state{name, map[string]string{}}
		for c := range strings.SplitSeq(counties, ";") {
			number, county, _ := strings.Cut(c, " ")
			s.counties[number] = county
		}
		out[code] = s
	}
	return out
})

// areaOf names an area by its six digits. One that is not in the tables keeps its number.
func areaOf(code string) evidence.Area {
	part, first, last := parts[code[0]-'0'], code[1:3], code[3:]
	title := "Area " + code
	if name, ok := waters[first]; ok {
		title = part + "Zone " + last + " in " + name
		if last == "000" {
			title = part + strings.ToUpper(name[:1]) + name[1:]
		}
	} else if s, ok := states()[first]; ok {
		switch county, known := s.counties[last]; {
		case last == "000":
			title = part + s.name
		case known:
			title = part + county + ", " + s.name
		default:
			title = part + "Area " + last + ", " + s.name
		}
	} else if code == "000000" {
		title = "All of the United States"
	}
	return evidence.Area{Code: code, Title: title}
}

package discuss

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// parts takes an answer apart: the numbers of sources, and figures that are in none of
// them. It finds invented measurements, and cannot tell whether a sentence is right.
func parts(text string, sources int, known []float64) []Part {
	out := []Part{}
	add := func(kind, piece string, source int) {
		if piece == "" {
			return
		}
		if n := len(out); kind == "text" && n > 0 && out[n-1].Kind == "text" {
			out[n-1].Text += piece
			return
		}
		out = append(out, Part{Text: piece, Kind: kind, Source: source})
	}
	last := 0
	for _, at := range marks.FindAllStringSubmatchIndex(text, -1) {
		add("text", text[last:at[0]], 0)
		piece := text[at[0]:at[1]]
		switch {
		case at[2] >= 0:
			n, _ := strconv.Atoi(text[at[2]:at[3]])
			if n >= 1 && n <= sources {
				add("source", piece, n)
			} else {
				add("unknown_source", piece, 0)
			}
		case found(text[at[4]:at[5]], text[at[6]:at[7]], known):
			add("text", piece, 0)
		default:
			add("not_found", piece, 0)
		}
		last = at[1]
	}
	add("text", text[last:], 0)
	return out
}

var (
	// marks are source numbers, or figures with a unit.
	marks = regexp.MustCompile(`\[(\d{1,3})\]|([-−]?\d[\d,]*(?:\.\d+)?)\s?((?:dBm|dB|GHz|MHz|kHz|Hz|km/h|km|m/s|knots|kn|ft|feet|°C|°F|hPa|V)\b|%)`)
	// several is how some models cite more than one source.
	several = regexp.MustCompile(`\[(\d{1,3}(?:\s*,\s*\d{1,3})+)\]`)
	times   = regexp.MustCompile(`\d{4}-\d\d-\d\dT[\d:.]+(?:Z|[+-]\d\d:\d\d)`)
	numbers = regexp.MustCompile(`(?:^|[^\w.])([-−]?\d[\d,]*(?:\.\d+)?(?:[eE][+-]?\d+)?)`)
	// markup is what some models write for bold text, headings and code, though they are told not to.
	markup = regexp.MustCompile("(?m)\\*\\*|`+|^(\\s*)#{1,6}\\s+")
	// tool is the name of a tool that a model leaves in its answer, such as [do_on_page], also while it is being written.
	tool    = regexp.MustCompile(`\s*[\[(][a-z]+(?:_[a-z]+)+(?:\(\))?[\])]|\s*\[[a-z_]+$`)
	thought = regexp.MustCompile(`(?s)<think>.*?(?:</think>|$)`)
)

var factors = map[string]float64{"GHz": 1e9, "MHz": 1e6, "kHz": 1e3}

// tidy leaves out what the model thought and names of tools, and writes [1, 2] as [1][2].
func tidy(text string) string {
	text = thought.ReplaceAllString(text, "")
	text = markup.ReplaceAllString(text, "$1")
	text = tool.ReplaceAllString(text, "")
	text = several.ReplaceAllStringFunc(text, func(s string) string {
		var out strings.Builder
		for _, n := range strings.Split(strings.Trim(s, "[]"), ",") {
			out.WriteString("[" + strings.TrimSpace(n) + "]")
		}
		return out.String()
	})
	return strings.TrimSpace(text)
}

func number(s string) (float64, bool) {
	n, err := strconv.ParseFloat(strings.NewReplacer(",", "", "−", "-").Replace(s), 64)
	return n, err == nil
}

// figures are all numbers in what the model was given. Times are left out, because their
// digits would make many figures look known.
func figures(texts ...string) []float64 {
	seen := map[float64]bool{}
	var out []float64
	for _, text := range texts {
		for _, m := range numbers.FindAllStringSubmatch(times.ReplaceAllString(text, " "), -1) {
			if n, ok := number(m[1]); ok && !seen[math.Abs(n)] {
				seen[math.Abs(n)] = true
				out = append(out, math.Abs(n))
			}
		}
	}
	return out
}

// found compares as exactly as the answer was written: 98.5 MHz stands for 98,512,000 Hz.
func found(figure, unit string, known []float64) bool {
	n, ok := number(figure)
	if !ok {
		return false
	}
	n = math.Abs(n)
	decimals := 0
	if at := strings.IndexByte(figure, '.'); at >= 0 {
		decimals = len(figure) - at - 1
	}
	near := 0.5001 * math.Pow(10, -float64(decimals))
	factor := factors[unit]
	// Sources give MHz. A model that copies one as GHz is a thousand times too high.
	gigahertz := unit == "GHz"
	for _, k := range known {
		if gigahertz && math.Abs(k/1e3-n) <= near {
			return true
		}
		if math.Abs(k-n) <= near && (!gigahertz || n < 300) || factor > 0 && math.Abs(k/factor-n) <= near {
			return true
		}
	}
	return false
}

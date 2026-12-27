package devices

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// unit is what a name ends with, what is shown, and how to get there.
type unit struct {
	ends, shown string
	times, plus float64
}

// units are in an order in which the longer of two endings comes first.
var units = []unit{
	{"_ug_m3", "µg/m³", 1, 0}, {"_mm_h", "mm/h", 1, 0}, {"_in_h", "mm/h", 25.4, 0}, {"_km_h", "km/h", 1, 0}, {"_mi_h", "km/h", 1.609344, 0}, {"_m_s", "km/h", 3.6, 0},
	{"_kWh", "kWh", 1, 0}, {"_hPa", "hPa", 1, 0}, {"_kPa", "kPa", 1, 0}, {"_PSI", "kPa", 6.894757, 0}, {"_ppm", "ppm", 1, 0}, {"_lux", "lx", 1, 0}, {"_gal", "m³", 0.003785412, 0},
	{"_m3", "m³", 1, 0}, {"_deg", "°", 1, 0}, {"_pct", "%", 1, 0}, {"_mm", "mm", 1, 0}, {"_cm", "cm", 1, 0}, {"_in", "mm", 25.4, 0},
	{"_C", "°C", 1, 0}, {"_F", "°C", 5.0 / 9, -160.0 / 9}, {"_W", "W", 1, 0}, {"_V", "V", 1, 0}, {"_A", "A", 1, 0},
}

// quantities says what a name without its unit means. The order is that of the answer.
var quantities = []struct{ name, means, unit string }{
	{"temperature", "temperature", ""}, {"temp", "temperature", ""}, {"setpoint", "set_temperature", ""}, {"humidity", "humidity", "%"},
	{"wind_avg", "wind_speed", ""}, {"wind_max", "wind_gust", ""}, {"wind_dir", "wind_direction", ""}, {"rain", "rain", ""}, {"rain_rate", "rain_rate", ""},
	{"pressure", "pressure", ""}, {"light", "light", ""}, {"uvi", "uv_index", ""}, {"uv", "uv_index", ""}, {"strike_count", "lightning_strikes", ""},
	{"moisture", "moisture", "%"}, {"depth", "depth", ""}, {"co2", "co2", ""}, {"pm2_5", "pm2_5", ""}, {"pm10", "pm10", ""}, {"pm10_0", "pm10", ""},
	{"power", "power", ""}, {"energy", "energy", ""}, {"total", "energy", ""}, {"current", "current", ""}, {"voltage", "voltage", ""},
	{"volume", "volume", ""}, {"consumption", "consumption", ""}, {"consumption_data", "consumption", ""}, {"Consumption", "consumption", ""}, {"LastConsumptionCount", "consumption", ""},
	{"daily_reading", "consumption", ""}, {"battery", "battery", ""},
}

// bare are quantities that make sense without a unit. Anything else without one is left out.
var bare = []string{"humidity", "moisture", "uv_index", "lightning_strikes", "consumption"}

var numbered = regexp.MustCompile(`^(temperature|temp|humidity|setpoint|power|current|moisture)_?([1-8])$`)

// kinds says which kind of sensor has a quantity. The first that fits wins.
var kinds = []struct {
	kind string
	has  []string
}{
	{"weather", []string{"wind_speed", "wind_gust", "wind_direction", "rain", "rain_rate", "lightning_strikes", "uv_index"}},
	{"air", []string{"co2", "pm2_5", "pm10"}}, {"soil", []string{"moisture"}}, {"tank", []string{"depth"}},
	{"energy", []string{"power", "energy", "current", "voltage"}}, {"meter", []string{"volume", "consumption"}},
	{"thermometer", []string{"temperature", "humidity", "set_temperature"}}, {"weather", []string{"pressure", "light"}},
}

// measure returns the values that have a known meaning, and the kind of sensor that they
// suggest. A battery alone does not make a sensor.
func measure(f fields) (out []evidence.Value, kind string) {
	for name := range f {
		v, ok := f.number(name)
		if !ok || math.IsNaN(v) || math.Abs(v) > 1e12 {
			continue
		}
		one := evidence.Value{Value: v}
		base := name
		for _, u := range units {
			if b, found := strings.CutSuffix(name, u.ends); found {
				base, one.Unit, one.Value = b, u.shown, math.Round((v*u.times+u.plus)*100)/100
				break
			}
		}
		if m := numbered.FindStringSubmatch(base); m != nil {
			base = m[1]
			one.Number, _ = strconv.Atoi(m[2])
		}
		i := slices.IndexFunc(quantities, func(q struct{ name, means, unit string }) bool { return q.name == base })
		if i < 0 {
			continue
		}
		one.Quantity = quantities[i].means
		if one.Unit == "" {
			if !slices.Contains(bare, one.Quantity) {
				continue
			}
			one.Unit = quantities[i].unit
		}
		out = append(out, one)
	}
	slices.SortFunc(out, order)
	out = slices.CompactFunc(out, func(a, b evidence.Value) bool { return a.Quantity == b.Quantity && a.Number == b.Number })
	for _, k := range kinds {
		if slices.ContainsFunc(out, func(v evidence.Value) bool { return slices.Contains(k.has, v.Quantity) }) {
			return out, k.kind
		}
	}
	return nil, ""
}

func order(a, b evidence.Value) int {
	place := func(v evidence.Value) int {
		return slices.IndexFunc(quantities, func(q struct{ name, means, unit string }) bool { return q.means == v.Quantity })
	}
	return cmp.Or(cmp.Compare(place(a), place(b)), cmp.Compare(a.Number, b.Number), cmp.Compare(a.Value, b.Value))
}

// said are fields that are 1 or 0, and what each means. An empty meaning is not worth saying.
var said = []struct{ field, yes, no string }{
	{"contact_open", "open", "closed"}, {"opened", "open", "closed"}, {"open", "open", "closed"}, {"closed", "closed", "open"},
	{"motion", "motion", ""}, {"tamper", "tampered", ""}, {"tampered", "tampered", ""}, {"Tamper", "tampered", ""},
	{"leak_detected", "leak", "dry"}, {"detect_wet", "leak", "dry"}, {"leaking", "leak", ""}, {"water", "leak", ""},
	{"smoke", "smoke", ""}, {"co", "carbon_monoxide", ""}, {"alarm", "alarm", ""}, {"test", "test", ""},
}

func states(f fields) []string {
	out := battery(f)
	for _, s := range said {
		v, ok := f.number(s.field)
		is := s.yes
		if v == 0 {
			is = s.no
		}
		if ok && is != "" && !slices.Contains(out, is) {
			out = append(out, is)
		}
	}
	state := f.text("state")
	if f.text("subtype") == "contact" {
		state = f.text("switch1") // Interlogix has several switches, and the first is the door.
	}
	for _, s := range []string{"open", "closed"} {
		if strings.EqualFold(state, s) && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

func battery(f fields) []string {
	if v, ok := f.number("battery_ok"); ok && v == 0 {
		return []string{"battery_low"}
	}
	return nil
}

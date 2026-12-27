package simulated

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/lithix-src/aetherrf/internal/devices"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// household returns what an invented house sends in one second, in the words of rtl_433. While
// an owner searches for a remote, someone presses the one that is theirs.
func household(second int, now time.Time, searching bool) []string {
	const mine = `"model" : "Generic-Remote", "id" : 11111, "cmd" : 1, "tristate" : "SIM"`
	var out []string
	add := func(first, every int, line string) {
		if second >= first && (second-first)%every == 0 {
			out = append(out, line)
		}
	}
	warm := 21 + 2*math.Sin(2*math.Pi*float64(now.Unix()%86_400)/86_400)
	add(1, 16, fmt.Sprintf(`"model" : "Thermometer", "id" : 1, "channel" : 1, "battery_ok" : 1, "temperature_C" : %.1f, "humidity" : 45, "mic" : "CRC"`, warm))
	add(2, 30, fmt.Sprintf(`"model" : "Weather", "id" : 2, "battery_ok" : 1, "temperature_C" : %.1f, "humidity" : 71, "wind_avg_km_h" : 11.5, "wind_dir_deg" : 270, "rain_mm" : 12.4, "mic" : "CRC"`, warm-9))
	add(4, 40, `"model" : "Tire", "type" : "TPMS", "id" : "00000003", "pressure_kPa" : 228, "temperature_C" : 19, "mic" : "CRC"`)
	add(5, 60, `"model" : "DSC-Security", "id" : "000004", "closed" : 1, "battery_ok" : 0, "tamper" : 0, "mic" : "CRC"`)
	if searching {
		add(3, 3, mine)
		return out
	}
	add(3, 45, mine)
	add(7, 50, `"model" : "Microchip-HCS200", "id" : "0000005", "battery_ok" : 1, "button" : 2, "encrypted" : "00000000"`)
	add(8, 20, `"model" : "Unplaced", "id" : 6`)
	return out
}

// readDevices invents a house. The lines take the same way as those of a radio, so that a
// simulated remote is treated like a real one.
func (r *Receiver) readDevices(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
	pressed := req.Pressed
	if pressed != nil {
		pressed = func(p devices.Press) {
			p.Device.Model = "SIM " + p.Device.Model
			req.Pressed(p)
		}
	}
	from := devices.New(r.now, req.Registered, pressed)
	marked := func() evidence.Decoded {
		d := from.Decoded()
		for i := range d.Devices {
			d.Devices[i].Model = "SIM " + d.Devices[i].Model
		}
		return d
	}
	frames, hz := 0, req.Profile.Reading().FrequencyHz
	e, err := r.stream(ctx, req, hz-aroundHz/2, liveBinHz, aroundHz/liveBinHz, func() {
		frames++
		if time.Duration(frames)*frame%time.Second != 0 {
			return
		}
		now := r.now()
		for _, l := range household(int(time.Duration(frames)*frame/time.Second), now, req.Pressed != nil) {
			from.Line(fmt.Appendf(nil, `{"time" : %q, %s, "rssi" : -14.5}`, now.UTC().Format("2006-01-02 15:04:05.000000"), l))
		}
		if d := marked(); req.Decoded != nil {
			req.Decoded(d)
		}
	})
	last := marked()
	e.Sweeps, e.Dropouts, e.Decoded = 0, new(int), &last
	return e, err
}

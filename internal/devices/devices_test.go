package devices

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

var start = time.Date(2026, 12, 27, 3, 0, 0, 0, time.UTC)

// line is what rtl_433 23.11 prints, some seconds after the start.
func line(at float64, rest string) []byte {
	stamp := start.Add(time.Duration(at * float64(time.Second))).Format("2006-01-02 15:04:05.000000")
	return []byte(`{"time" : "` + stamp + `", ` + rest + `, "mod" : "ASK", "freq" : 433.906, "rssi" : -0.901, "snr" : 34.507, "noise" : -35.408}`)
}

func decode(mine []Registered, lines ...[]byte) evidence.Decoded {
	d := New(func() time.Time { return start }, mine, nil)
	for _, l := range lines {
		d.Line(l)
	}
	return d.Decoded()
}

// Printed by rtl_433 for recordings of its own test collection, apart from the numbers.
const (
	acurite   = `"model" : "Acurite-Tower", "id" : 11524, "channel" : "A", "battery_ok" : 0, "temperature_C" : 25.4, "humidity" : 52, "mic" : "CHECKSUM"`
	tire      = `"model" : "Elantra2012", "type" : "TPMS", "id" : "bcdb1a2e", "pressure_kPa" : 219.8, "temperature_C" : 24.0, "mic" : "CRC"`
	contact   = `"model" : "Interlogix-Security", "subtype" : "contact", "id" : "a1b2c3", "battery_ok" : 1, "switch1" : "OPEN", "switch2" : "CLOSED", "raw_message" : "5a5a5a", "mic" : "PARITY"`
	honeywell = `"model" : "Honeywell-Security", "id" : "5d3f1", "channel" : 8, "event" : "80", "state" : "open", "contact_open" : 1, "reed_open" : 0, "alarm" : 0, "tamper" : 0, "battery_ok" : 1, "heartbeat" : 0, "mic" : "CRC"`
	meter     = `"model" : "ERT-SCM", "id" : 26544321, "physical_tamper" : 0, "ert_type" : 7, "encoder_tamper" : 0, "consumption_data" : 1234567, "mic" : "CRC"`
	generic   = `"model" : "Generic-Remote", "id" : 50691, "cmd" : 12, "tristate" : "0Z01101Z0010"`
	secplus   = `"model" : "Secplus-v2", "id" : 70654321, "button_id" : 104, "remote_id" : 70654321, "fixed" : "446677889900", "rolling" : "240124016"`
	ht680     = `"model" : "HT680-Remote", "tristate" : "11Z0Z01Z", "id" : "0x05d3f1", "button1" : "PRESSED", "button2" : "", "button3" : "", "button4" : ""`
)

func TestSensorsSayWhatTheyMeasure(t *testing.T) {
	d := decode(nil, line(0, acurite), line(30, tire), line(31, meter)).Devices
	if len(d) != 3 {
		t.Fatalf("%+v", d)
	}
	for _, one := range d {
		if one.Group != evidence.Sensor || !one.Checked || one.Withheld != "" || one.Messages != 1 {
			t.Errorf("%+v", one)
		}
	}
	got := map[string]string{}
	for _, one := range d {
		got[one.Kind] = fmt.Sprint(one.ID, one.Channel, one.Values, one.States)
	}
	want := map[string]string{
		"thermometer": "11524A[{temperature 0 25.4 °C} {humidity 0 52 %}] [battery_low]",
		"tire":        "bcdb1a2e[{temperature 0 24 °C} {pressure 0 219.8 kPa}] []",
		"meter":       "26544321[{consumption 0 1.234567e+06 }] []",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: %s, want %s", k, got[k], w)
		}
	}
}

func TestUnitsAreConverted(t *testing.T) {
	d := decode(nil, line(0, `"model" : "X-1", "id" : 1, "temperature_F" : 50.0, "wind_avg_mi_h" : 10, "wind_max_m_s" : 5, "rain_in" : 1.5, "temperature_2_C" : 3, "unknown_raw" : 77, "mic" : "CRC"`)).Devices[0]
	want := "[{temperature 0 10 °C} {temperature 2 3 °C} {wind_speed 0 16.09 km/h} {wind_gust 0 18 km/h} {rain 0 38.1 mm}]"
	if got := fmt.Sprint(d.Values); got != want || d.Kind != "weather" {
		t.Errorf("%s %s", d.Kind, got)
	}
}

// secrets are the parts of the lines above from which a code could be rebuilt.
var secrets = []string{"50691", "tristate", "0Z01101Z0010", "70654321", "446677889900", "240124016", "05d3f1", "11Z0Z01Z", "455627", "21898a", "3148", "5d3f1", "a1b2c3", "5a5a5a", "9931", "123456"}

func leaks(t *testing.T, v any) {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{string(raw), fmt.Sprintf("%v %+v %#v", v, v, v)} {
		for _, s := range secrets {
			if strings.Contains(text, s) {
				t.Errorf("%s is in %s", s, text)
			}
		}
	}
}

func TestCodesOfRemotesNeverComeOut(t *testing.T) {
	d := decode(nil, line(0, generic), line(5, secplus), line(10, ht680),
		// A cheap remote that rtl_433 takes for a car alarm, and for a smoke detector.
		line(15, `"model" : "Akhan-100F14", "id" : 455627, "data" : "0x1 (Lock)"`), line(20, `"model" : "Akhan-100F14", "id" : 455627, "data" : "0x1 (Lock)"`),
		line(25, `"model" : "Smoke-GS558", "id" : 3148, "unit" : 10, "learn" : 0, "code" : "21898a"`), line(30, `"model" : "Smoke-GS558", "id" : 3148, "unit" : 10, "learn" : 0, "code" : "21898a"`),
		line(35, honeywell), line(40, contact), line(45, contact),
		line(50, `"model" : "Interlogix-Security", "subtype" : "keyfob", "id" : "5d3f1", "switch1" : "OPEN", "raw_message" : "5a5a5a", "mic" : "PARITY"`),
		line(55, `"model" : "X10-Security", "id" : "9931", "code" : "82", "event" : "ARM AWAY", "mic" : "CRC"`),
		line(60, `"model" : "SimpliSafe-Keypad", "id" : "9931", "seq" : 1, "extradata" : "Disarm Pin: 123456"`),
		line(65, `"model" : "Some-New-Thing", "id" : 455627, "secret" : "21898a", "mic" : "CRC"`))
	leaks(t, d)
	got := map[string]string{}
	for _, one := range d.Devices {
		got[one.Group+" "+one.Model] = strings.Join([]string{one.Kind, one.CodeType, one.Button, one.Withheld, strings.Join(one.States, " ")}, "|")
	}
	want := map[string]string{
		"remote Generic-Remote": "remote|fixed||remote|", "remote Secplus-v2": "garage_remote|rolling||remote|", "remote HT680-Remote": "remote|fixed|1|remote|",
		"other Akhan-100F14": "unknown|unknown||may_be_remote|", "other Smoke-GS558": "unknown|unknown||may_be_remote|", "other Some-New-Thing": "unknown|unknown||may_be_remote|",
		"sensor Honeywell-Security": "security|||may_be_remote|open", "sensor Interlogix-Security": "security|||unchecked|open",
		"remote Interlogix-Security": "alarm_remote|fixed||remote|", "remote X10-Security": "alarm_remote|fixed||remote|", "remote SimpliSafe-Keypad": "alarm_remote|unknown||remote|",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: %q, want %q", k, got[k], w)
		}
	}
	if len(got) != len(want) {
		t.Errorf("%v", got)
	}
}

// Without a checksum a remote can be mistaken for a thermometer. Then its number stays out.
func TestUncheckedSensorsHaveNoNumber(t *testing.T) {
	const nexus = `"model" : "Nexus-TH", "id" : 9931, "channel" : 1, "battery_ok" : 1, "temperature_C" : 21.5, "humidity" : 40`
	if d := decode(nil, line(0, nexus)); len(d.Devices) != 0 || d.HeardOnce != 1 {
		t.Errorf("listed after one message: %+v", d)
	}
	d := decode(nil, line(0, nexus), line(50, nexus))
	leaks(t, d)
	if one := d.Devices[0]; one.Withheld != "unchecked" || one.Channel != "1" || len(one.Values) != 2 {
		t.Errorf("%+v", one)
	}
}

// Several decoders take one transmission for their own. The careful reading wins.
func TestOneTransmissionIsOneDevice(t *testing.T) {
	d := decode(nil, line(0, generic), line(0, generic), line(0, `"model" : "Akhan-100F14", "id" : 455627, "data" : "0x1 (Lock)"`), line(0, acurite), line(0.06, generic),
		line(3, generic), line(3.05, `"model" : "Secplus-v1", "id" : 0, "fixed" : "1"`))
	if len(d.Devices) != 1 || d.Devices[0].Model != "Generic-Remote" || d.Devices[0].Messages != 2 || d.Messages != 2 {
		t.Errorf("%+v", d)
	}
}

func TestARegisteredRemoteIsRecognized(t *testing.T) {
	var key string
	d := New(func() time.Time { return start }, nil, func(p Press) { key = p.Secret.Key; leaks(t, p) })
	d.Line(line(0, generic))
	d.Decoded()
	other := strings.Replace(generic, "50691", "50692", 1)
	pressedElse := strings.Replace(generic, `"cmd" : 12`, `"cmd" : 3`, 1)
	got := decode([]Registered{{"dev_1", "Shed", key}}, line(0, pressedElse), line(5, other))
	leaks(t, got)
	names := []string{}
	for _, one := range got.Devices {
		names = append(names, one.RegisteredID+one.Name+one.Withheld)
	}
	slices.Sort(names)
	if fmt.Sprint(names) != "[dev_1Shed remote]" {
		t.Errorf("%v", names)
	}
}

func TestASecretDoesNotPrintItself(t *testing.T) {
	s := Secret{"model\x00id=50691", []Part{{"id", "50691"}}}
	leaks(t, s)
	leaks(t, []Secret{s})
	leaks(t, slog.AnyValue(s).Resolve().String())
}

func TestGarbageIsIgnored(t *testing.T) {
	if d := decode(nil, []byte("rtl_433 version 23.11"), []byte(`{"model": 7}`), []byte(`{`), []byte(`{"time":"x"}`)); len(d.Devices) != 0 {
		t.Errorf("%+v", d)
	}
}

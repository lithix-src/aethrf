package devices

import . "github.com/lithix-src/aetherrf/internal/evidence" //nolint:revive,staticcheck // It keeps the table readable.

// remote is what is known about a model that someone presses.
type remote struct {
	kind string
	code string
	// id names the fields that stay the same whichever button is pressed. Empty means the usual ones.
	id []string
	// button names the field that says which button it was, if people can read it and the
	// code does not follow from it.
	button string
}

// remotes are the models of rtl_433 that are pressed. RollingCode means that a part of the
// message changes with every press, and FixedCode that nothing does.
var remotes = map[string]remote{
	"Alps-FWB1U545":         {"car_key", RollingCode, nil, "button_str"},
	"Astrostart-2000":       {"car_key", FixedCode, nil, "button_str"},
	"Audiovox-PROOE3B":      {"car_key", FixedCode, nil, "button_str"},
	"Chrysler-CarRemote":    {"car_key", FixedCode, nil, "button_str"},
	"CodeAlarm-FRDPC2002":   {"car_key", UnknownCode, nil, "button_str"},
	"Compustar-1WG3R":       {"car_key", FixedCode, nil, "button_str"},
	"Continental-KR5V2X":    {"car_key", RollingCode, nil, "button_str"},
	"Ford-CarRemote":        {"car_key", UnknownCode, nil, ""},
	"GM-ABO1502T":           {"car_key", RollingCode, nil, "button_str"},
	"Honda-CarRemote":       {"car_key", UnknownCode, nil, ""},
	"Honda-KR5V2X1X":        {"car_key", RollingCode, nil, "event"},
	"MIC6SC2-CarRemote":     {"car_key", RollingCode, nil, "button_str"},
	"Nidec-OUCG8D":          {"car_key", RollingCode, nil, "button_str"},
	"Opel-Mokka":            {"car_key", UnknownCode, nil, ""},
	"Renault-Keyfob":        {"car_key", RollingCode, nil, "button"},
	"Siemens-5WY72XX":       {"car_key", RollingCode, nil, "button_str"},
	"CAME-Atomo":            {"garage_remote", RollingCode, nil, "button"},
	"CAME-TWEE":             {"garage_remote", FixedCode, nil, ""},
	"Cardin-S466":           {"garage_remote", FixedCode, []string{"dipswitch"}, ""},
	"Chamberlain-Code":      {"garage_remote", FixedCode, nil, ""},
	"Dickert-MAHS433":       {"garage_remote", FixedCode, []string{"dipswitch", "facswitch"}, ""},
	"Ditec-GOL4":            {"garage_remote", RollingCode, nil, "button"},
	"Hormann-BiSecur":       {"garage_remote", RollingCode, nil, ""},
	"KingGates-Stylo4k":     {"garage_remote", RollingCode, nil, "button"},
	"Marantec-Remote":       {"garage_remote", UnknownCode, nil, ""},
	"Megacode-Remote":       {"garage_remote", FixedCode, []string{"id", "facility"}, "button"},
	"Nice-FlorS":            {"garage_remote", RollingCode, []string{"serial"}, "button"},
	"Secplus-v1":            {"garage_remote", RollingCode, nil, "button_id"},
	"Secplus-v2":            {"garage_remote", RollingCode, nil, ""},
	"Telco-Remote":          {"garage_remote", UnknownCode, nil, ""},
	"Blyss-DC5ukwh":         {"switch_remote", RollingCode, nil, ""},
	"Brennenstuhl-RCS2044":  {"switch_remote", FixedCode, nil, ""},
	"Elero":                 {"switch_remote", UnknownCode, nil, ""},
	"FS20":                  {"switch_remote", FixedCode, []string{"housecode", "address"}, ""},
	"Feron-Remote":          {"switch_remote", FixedCode, nil, ""},
	"Funkbus-Remote":        {"switch_remote", FixedCode, nil, ""},
	"GE-ColorEffects":       {"switch_remote", FixedCode, nil, ""},
	"GangQi-Remote":         {"switch_remote", FixedCode, nil, ""},
	"Hollarm-Remote":        {"switch_remote", FixedCode, nil, ""},
	"Intertechno-Remote":    {"switch_remote", FixedCode, nil, ""},
	"Jarolift-Remote":       {"switch_remote", RollingCode, nil, ""},
	"KlikAanKlikUit-Switch": {"switch_remote", FixedCode, nil, ""},
	"Lightwave-RF":          {"switch_remote", FixedCode, nil, ""},
	"Markisol":              {"switch_remote", FixedCode, nil, "control"},
	"Nexa-Security":         {"switch_remote", FixedCode, nil, ""},
	"PowerSmart-Remote":     {"switch_remote", FixedCode, nil, ""},
	"Proflame2-Remote":      {"switch_remote", FixedCode, nil, ""},
	"Proove-Security":       {"switch_remote", FixedCode, nil, ""}, //nolint:misspell // The name of a brand.
	"Quinetic":              {"switch_remote", FixedCode, nil, ""},
	"Regency-Remote":        {"switch_remote", FixedCode, []string{"channel"}, ""},
	"RojaFlex-Other":        {"switch_remote", UnknownCode, nil, ""},
	"RojaFlex-Remote":       {"switch_remote", UnknownCode, nil, ""},
	"RojaFlex-Shutter":      {"switch_remote", UnknownCode, nil, ""},
	"SRSmith-SRS2CTX":       {"switch_remote", FixedCode, nil, ""},
	"Somfy-IOHC":            {"switch_remote", RollingCode, nil, ""},
	"Somfy-RTS":             {"switch_remote", RollingCode, nil, "control"},
	"TR-502MSV":             {"switch_remote", FixedCode, nil, ""},
	"UniFan-24V":            {"switch_remote", UnknownCode, nil, ""},
	"Waveman-Switch":        {"switch_remote", FixedCode, nil, ""},
	"X10-RF":                {"switch_remote", FixedCode, []string{"channel", "id"}, ""},
	"Elro-DB286A":           {"doorbell", FixedCode, nil, ""},
	"Quhwa-Doorbell":        {"doorbell", FixedCode, nil, ""},
	"DirecTV-RC66RX":        {"tv_remote", FixedCode, nil, "button_name"},
	"SimpliSafe-Keypad":     {"alarm_remote", UnknownCode, nil, ""},
	"TwoGig-KEY2E345":       {"alarm_remote", RollingCode, nil, ""},
	"Generic-Remote":        {"remote", FixedCode, nil, ""},
	"HT680-Remote":          {"remote", FixedCode, nil, "button1"},
	"Microchip-HCS200":      {"remote", RollingCode, nil, "button"},
	"Microchip-HCS361":      {"remote", RollingCode, nil, "button"},
	"Microchip-HCS362":      {"remote", RollingCode, nil, "button"},
	"Phoenix-V2":            {"remote", RollingCode, nil, "button"},
	"iDo-Remote":            {"remote", RollingCode, nil, "button"},
	"Dish-RC63":             {"tv_remote", UnknownCode, nil, ""},
	"Malibu-SurfBand":       {"switch_remote", UnknownCode, nil, "button_name"},
	"Silvercrest-Remote":    {"switch_remote", UnknownCode, nil, ""},
}

// sensors are models that say what they are by their name, because they measure nothing or
// say it in a way of their own. They count only with a checksum.
var sensors = map[string]string{
	"Acurite-Leak": "leak", "Bresser-Leakage": "leak", "Fineoffset-WH55": "leak", "Govee-Water": "leak", "Govee-H5059": "leak",
	"Cavius-Security": "smoke", "FirstAlert-OneLink": "smoke", "Kidde-Smoke": "smoke",
	"Cavius-Door": "door", "Govee-Contact": "door", "Jasco-Security": "door",
	"DSC-Security": "security", "Honeywell-Security": "security", "Interlogix-Security": "security", "Kerui-Security": "security", "Paradox-Magellan": "security",
	"Risco-RWX95P": "security", "SimpliSafe-Gen3": "security", "SimpliSafe-Sensor": "security", "Visonic-Powercode": "security", "Vivint-Security": "security",
	"X10-Security": "security", "Yale-HSA": "security", "iSmartAlarm-Sensor": "security",
	"AradMsMeter-Dialog3G": "meter", "Badger-ORION": "meter", "Baylan-UM1": "meter", "ERT-SCM": "meter", "IDM": "meter", "LandisGyr-GS": "meter", "Mueller-HotRod": "meter",
	"NETIDM": "meter", "Neptune-R900": "meter", "Neptune-R900BCD": "meter", "Orion-Endpoint": "meter", "SCMplus": "meter",
}

// shared are security systems whose remotes use the same messages as their sensors.
var shared = []string{
	"DSC-Security", "Honeywell-Security", "Kerui-Security", "Paradox-Magellan", "SimpliSafe-Gen3", "SimpliSafe-Sensor", "Vivint-Security", "Yale-HSA", "iSmartAlarm-Sensor",
}

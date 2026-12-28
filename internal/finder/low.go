package finder

import (
	"slices"

	"github.com/lithix-src/aetherrf/internal/bands"
)

// Texts that several entries share.
const (
	longWire  = "A long wire outside. A HackRF gets weaker towards 1 MHz, so expect only strong stations."
	thinLines = "Thin lines that come and go within seconds."
	simple    = "A simple antenna. Outside or at a window is better."
	allDay    = "All the time."
	// About the pictures of the space station, which have two frequencies.
	spaceLook  = "A line about 5 to 10 kHz wide that slowly moves down, for 36 seconds to 3 minutes at a time, with a pause between pictures."
	spaceWhen  = "Only on a few days, announced on ariss.org, and only while the space station passes: up to six times a day, for up to 10 minutes."
	spaceNeeds = "A simple antenna outside, with a free view of the sky. Look up when it passes over you: the station does not know."
	spaceWords = "iss sstv ariss slow scan television image images photo photos astronauts satellite amateur"
	blocks     = "Flat, wide blocks that do not move."
)

// Entries lists everything built in, lowest frequency first.
var Entries = slices.Concat(shortwave, vhf, uhf, microwave)

var shortwave = []Entry{
	{"am-radio", "AM radio, upper half", "far", bands.ShortwaveBroadcast, 1_000 * kHz, 1_700 * kHz, 10 * kHz, 20, Hard,
		"Local talk and music stations. A HackRF starts at 1 MHz, so the lower half of the dial is missing.", "Thin lines every 10 kHz.", "All day, and from far away at night.", longWire, "medium wave broadcast"},
	{"shortwave", "All of shortwave", "far", bands.ShortwaveBroadcast, 2 * mhz, 26 * mhz, 10 * kHz, 20, Hard,
		"Distant broadcasts, radio amateurs and time signals, in one look. The narrower kinds show more detail.", "Groups of thin lines. Which groups are busy changes with the hour.", "Lower frequencies at night, higher ones by day.", longWire, "hf world band sw wwv 41m 25m 22m 16m 13m 30m 17m 15m 12m"},
	{"amateur-80m", "Amateur radio, 80 m", "far", bands.Amateur, 3_500 * kHz, 4_000 * kHz, 10 * kHz, 20, Hard,
		"Radio amateurs within a few hundred kilometers.", "Thin lines close together.", "Mostly at night.", longWire, "ham 75m shortwave"},
	{"shortwave-49m", "Shortwave radio at night, 49 m", "far", bands.ShortwaveBroadcast, 5_900 * kHz, 6_200 * kHz, 10 * kHz, 20, Hard,
		"Stations that broadcast to other countries.", "Lines about 10 kHz wide, 5 kHz apart.", "In the evening and at night.", longWire, "international broadcast world band sw"},
	{"amateur-40m", "Amateur radio, 40 m", "far", bands.Amateur, 7_000 * kHz, 7_300 * kHz, 10 * kHz, 20, Hard,
		"Radio amateurs across the continent.", "Thin lines close together.", "Day and night. Farther at night.", longWire, "ham shortwave"},
	{"shortwave-31m", "Shortwave radio, 31 m", "far", bands.ShortwaveBroadcast, 9_400 * kHz, 9_900 * kHz, 10 * kHz, 20, Hard,
		"Stations that broadcast to other countries. One of the busiest bands.", "Lines about 10 kHz wide, 5 kHz apart.", "Day and night. Best around sunset.", longWire, "international broadcast world band sw"},
	{"time-signals", "Time signals (WWV)", "far", bands.TimeSignal, 9_995 * kHz, 10_005 * kHz, 10 * kHz, 20, Hard,
		"The official time of the United States, from Colorado and Hawaii, on 10 MHz. Also on 2.5, 5, 15, 20 and 25 MHz.", "One thin line at exactly 10 MHz. Receivers can show a false one there too.", "All day. Which frequency arrives depends on the time of day.", longWire, "clock nist wwvh atomic"},
	{"amateur-20m", "Amateur radio, 20 m", "far", bands.Amateur, 14_000 * kHz, 14_350 * kHz, 10 * kHz, 20, Hard,
		"Radio amateurs all over the world.", "Thin lines close together.", "By day.", longWire, "ham shortwave ft8"},
	{"shortwave-19m", "Shortwave radio by day, 19 m", "far", bands.ShortwaveBroadcast, 15_100 * kHz, 15_800 * kHz, 10 * kHz, 20, Hard,
		"Stations that broadcast to other countries.", "Lines about 10 kHz wide, 5 kHz apart.", "By day.", longWire, "international broadcast world band sw"},
	{"cb-radio", "Citizens band (CB)", "voice", bands.TwoWayRadio, 26_965 * kHz, 27_410 * kHz, 10 * kHz, 20, Hard,
		"Short-range voice radio for anyone, common in trucks.", thinLines, "Now and then. More along highways.", "An antenna for 27 MHz, which is meters long.", "trucker 11m"},
	{"amateur-10m", "Amateur radio, 10 m", "amateur", bands.Amateur, 28 * mhz, 29_700 * kHz, 10 * kHz, 20, Hard,
		"Radio amateurs, across oceans when the sun is active.", thinLines, "By day, in years with an active sun.", "An antenna for 28 MHz, which is meters long.", "ham"},
}

var vhf = []Entry{
	{"two-way-low", "Two-way radio, low band", "voice", bands.TwoWayRadio, 30 * mhz, 50 * mhz, 20 * kHz, 10, Hard,
		"Older radios of road crews, utilities and public services. Few are left.", thinLines, "Rarely.", "An antenna for 40 MHz.", "highway snow plow"},
	{"amateur-6m", "Amateur radio, 6 m", "amateur", bands.Amateur, 50 * mhz, 54 * mhz, 10 * kHz, 10, Hard,
		"Radio amateurs. Suddenly far away on some summer days.", thinLines, "Now and then, mostly in summer.", "An antenna for 50 MHz.", "ham magic band"},
	{"television-low", "Television, channels 2 to 6", "broadcast", bands.TVBroadcast, 54 * mhz, 87_500 * kHz, 100 * kHz, 10, Possible,
		"Digital TV. Only a few stations use these channels.", "Flat blocks 6 MHz wide, like a table.", allDay, simple, "tv atsc"},
	{"fm-radio", "FM radio", "broadcast", bands.FMBroadcast, 87_500 * kHz, 108 * mhz, 50 * kHz, 10, Easy,
		"Public music and talk stations. The best first thing to try, because it works almost everywhere.", "Rounded hills about 200 kHz wide that never move.", allDay, "Any antenna, also indoors.", "music broadcast listen station"},
	{"aircraft-navigation", "Aircraft navigation beacons", "aircraft", bands.AircraftNavigation, 108 * mhz, 118 * mhz, 25 * kHz, 20, Possible,
		"Fixed beacons near airports that guide aircraft.", "Thin lines that never move.", allDay, "A simple antenna, at a window or outside, within some 50 km of a beacon.", "vor ils localizer airport"},
	{"aircraft-voice", "Aircraft voice", "aircraft", bands.AircraftVoice, 118 * mhz, 137 * mhz, 25 * kHz, 20, Possible,
		"Pilots and air traffic control.", thinLines, "Many times an hour near an airport.", simple, "airband tower atc airport"},
	{"aircraft-data", "Aircraft text messages (VDL)", "aircraft", bands.AircraftVoice, 136 * mhz, 137 * mhz, 10 * kHz, 50, Possible,
		"Short data messages between aircraft and their airlines. Older ones, ACARS, are at 131.550 MHz.", "Short dashes 25 kHz wide, most of them at 136.975 MHz.", "Every few seconds near a busy airport.", simple, "acars vdl2 datalink airline"},
	{"weather-satellites", "Weather satellites, 137 MHz", "weather", bands.Satellite, 137 * mhz, 138 * mhz, 10 * kHz, 50, Hard,
		"Russian Meteor-M satellites send pictures at 137.1 and 137.9 MHz. The American NOAA satellites were switched off in 2025.", "A block 120 kHz wide that grows and fades within 10 to 15 minutes.", "A few passes a day.", "An antenna with a free view of the sky, such as a V-dipole.", "meteor lrpt noaa apt orbcomm images space"},
	{"amateur-2m", "Amateur radio, 2 m", "amateur", bands.Amateur, 144 * mhz, 148 * mhz, 10 * kHz, 20, Possible,
		"Radio amateurs and their repeaters. Position reports (APRS) at 144.390 MHz, and at times the space station at 145.800 MHz.", thinLines, "Several times an hour near a city.", simple, "ham repeater aprs iss space station"},
	{"space-pictures-145", "Pictures from the space station, 145.8 MHz", "space", bands.Amateur, 145_785 * kHz, 145_815 * kHz, 10 * kHz, 100, Hard,
		"The International Space Station sent pictures here until 2025, on a few days a year. The events of 2026 used 437.55 MHz.", spaceLook, spaceWhen, spaceNeeds, spaceWords},
	{"two-way-vhf", "Two-way radio, VHF", "voice", bands.TwoWayRadio, 150 * mhz, 156 * mhz, 10 * kHz, 20, Possible,
		"Businesses, public services and some pagers.", thinLines, "Now and then.", simple, "police fire business murs pager"},
	{"marine-voice", "Marine voice", "sea", bands.MarineVoice, 156 * mhz, 161_950 * kHz, 10 * kHz, 20, Possible,
		"Ships, harbors and the coast guard, with calls on 156.800 MHz.", thinLines, "Now and then near the water.", "A simple antenna, close to the water or high up.", "vhf channel 16 boat ferry coast guard"},
	{"trains", "Trains", "voice", bands.MarineVoice, 160_200 * kHz, 161_600 * kHz, 10 * kHz, 20, Possible,
		"Railroads share the upper part of the marine band.", thinLines, "When a train is near.", simple, "railroad rail locomotive"},
	{"ship-positions", "Ship positions (AIS)", "sea", bands.ShipPosition, 161_950 * kHz, 162_050 * kHz, 10 * kHz, 100, Possible,
		"Ships report where they are on 161.975 and 162.025 MHz.", "Short dashes on two frequencies.", "Every few seconds near a busy harbor.", "A simple antenna, close to the water or high up.", "vessel boat ferry marine tracking"},
	{"weather-radio", "NOAA weather radio", "weather", bands.WeatherRadio, 162_375 * kHz, 162_575 * kHz, 10 * kHz, 20, Easy,
		"Public forecasts and warnings, read aloud around the clock on seven channels.", "A thin line that never moves.", allDay, simple, "nwr forecast warning alert same storm tornado listen broadcast"},
	{"television-vhf", "Television, channels 7 to 13", "broadcast", bands.TVBroadcast, 174 * mhz, 216 * mhz, 100 * kHz, 10, Easy,
		"Digital TV.", "Flat blocks 6 MHz wide, like a table.", allDay, simple, "tv atsc"},
	{"amateur-125cm", "Amateur radio, 1.25 m", "amateur", bands.Amateur, 222 * mhz, 225 * mhz, 10 * kHz, 20, Hard,
		"Radio amateurs. Few use it.", thinLines, "Rarely.", simple, "ham 220"},
	{"military-aircraft", "Military aircraft", "aircraft", bands.TwoWayRadio, 225 * mhz, 314 * mhz, 25 * kHz, 10, Possible,
		"Voice of military aircraft and their controllers.", thinLines, "Rarely, except near a base.", simple, "uhf air force navy"},
	{"remotes-315", "Car keys and garage doors, 315 MHz", "home", bands.WirelessSensor, 314 * mhz, 316 * mhz, 10 * kHz, 100, Easy,
		"Remotes and tire pressure sensors.", "Short dashes while a button is pressed.", "When someone presses a remote. Try your own.", "A simple antenna, within some 20 meters.", "remote tpms tire fob opener"},
	{"alarms-319", "Alarm sensors, 319.5 MHz", "home", bands.WirelessSensor, 319 * mhz, 320 * mhz, 10 * kHz, 100, Possible,
		"Door, window and motion sensors of some alarm systems, and their remotes.", "Short dashes near 319.5 MHz.", "When a door opens, and about every hour.", "A simple antenna, within some 50 meters.", "interlogix ge security door window motion sensor"},
	{"alarms-345", "Alarm sensors, 345 MHz", "home", bands.WirelessSensor, 344 * mhz, 346 * mhz, 10 * kHz, 100, Possible,
		"Door, window and motion sensors of some alarm systems, and their remotes.", "Short dashes near 345 MHz.", "When a door opens, and about every hour.", "A simple antenna, within some 50 meters.", "honeywell 2gig security door window motion sensor"},
	{"garage-390", "Garage doors, 390 MHz", "home", bands.WirelessSensor, 389 * mhz, 391 * mhz, 10 * kHz, 100, Possible,
		"Garage and gate remotes. Newer ones also use 310 and 315 MHz.", "Short dashes while a button is pressed.", "When someone presses a remote. Try your own.", "A simple antenna, within some 20 meters.", "gate opener remote chamberlain liftmaster"},
}

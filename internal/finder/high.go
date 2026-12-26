package finder

import "github.com/lithix-src/aetherrf/internal/bands"

const (
	skyward = "A special antenna with a free view of the sky, and an amplifier close to it."
	nearby  = "Works close by. An antenna for this range is much better than the usual one."
	secret  = " The content is encrypted and never read."
)

var uhf = []Entry{
	{"weather-balloons", "Weather balloons", "weather", bands.Satellite, 400 * mhz, 406 * mhz, 10 * kHz, 50, Possible,
		"Balloons that measure the upper air and send what they find.", "A thin line that drifts a little, for up to two hours.", "Twice a day, between 3 and 5 o’clock, morning and afternoon, Pacific standard time, if one is launched within some 200 km.", "The usual antenna outside, with a free view of the sky.", "radiosonde sonde rs41 dfm"},
	{"sensors-433", "Sensors at home, 433 MHz", "home", bands.WirelessSensor, 433_050 * kHz, 434_790 * kHz, 10 * kHz, 100, Easy,
		"Weather stations, thermometers and remotes.", "Short dashes, most of them at 433.92 MHz.", "Every minute or so if there is a sensor nearby.", "The usual antenna, within some 50 meters.", "thermometer ism rtl_433 remote temperature"},
	{"amateur-70cm", "Amateur radio, 70 cm", "amateur", bands.Amateur, 434_790 * kHz, 450 * mhz, 10 * kHz, 20, Possible,
		"Radio amateurs and their repeaters.", thinLines, "Several times an hour near a city.", simple, "ham repeater dmr"},
	{"two-way-uhf", "Two-way radio, UHF", "voice", bands.TwoWayRadio, 450 * mhz, 470 * mhz, 10 * kHz, 20, Easy,
		"Businesses, public services, and family radios at 462 and 467 MHz.", thinLines, "Many times an hour near a city.", simple, "gmrs frs walkie talkie business"},
	{"television-uhf", "Television, channels 14 to 36", "broadcast", bands.TVBroadcast, 470 * mhz, 608 * mhz, 100 * kHz, 10, Easy,
		"Digital TV. Most stations are here.", "Flat blocks 6 MHz wide, like a table.", allDay, simple, "tv atsc"},
	{"phones-600", "Mobile phones, 600 and 700 MHz", "phones", bands.MobilePhone, 617 * mhz, 806 * mhz, 100 * kHz, 10, Easy,
		"Cell towers and phones." + secret, blocks, allDay, "Any antenna, also indoors.", "lte 5g cell tower"},
	{"two-way-800", "Police, fire and city radio, 800 MHz", "voice", bands.TwoWayRadio, 851 * mhz, 869 * mhz, 12_500, 20, Easy,
		"Towers of public radio networks. Often encrypted, and never played.", "Thin lines. Some control channels are always on.", "Control channels all the time.", simple, "trunked p25 public safety"},
	{"phones-850", "Mobile phone towers, 850 MHz", "phones", bands.MobilePhone, 869 * mhz, 894 * mhz, 50 * kHz, 10, Easy,
		"Cell towers." + secret, blocks, allDay, "Any antenna, also indoors.", "lte 5g cell cellular"},
	{"meters", "Smart meters", "home", bands.WirelessSensor, 902 * mhz, 928 * mhz, 25 * kHz, 50, Possible,
		"Electricity, gas and water meters that report their readings.", "Short dashes that hop between frequencies.", "Every minute or so near houses, if the utility uses this kind.", simple, "utility electricity gas water ert itron amr"},
	{"lora", "LoRa and other gadgets, 915 MHz", "home", bands.WirelessSensor, 902 * mhz, 928 * mhz, 50 * kHz, 50, Possible,
		"Long-range gadgets such as LoRaWAN sensors and Meshtastic radios.", "Short, flat blocks 125 to 500 kHz wide.", "Now and then in a city.", simple, "lorawan meshtastic ism iot helium"},
	{"pagers", "Pagers", "voice", bands.TwoWayRadio, 929 * mhz, 932 * mhz, 10 * kHz, 20, Easy,
		"Paging towers, common near hospitals. Their messages are private and never read.", "Thin lines about 10 kHz wide, for seconds at a time.", "Every few minutes near a city.", simple, "pocsag flex hospital"},
	{"aircraft-positions-978", "Small aircraft positions, 978 MHz", "aircraft", bands.AircraftPosition, 977 * mhz, 979 * mhz, 100 * kHz, 200, Possible,
		"Small aircraft in the United States report where they are.", "A brief peak at 978 MHz.", "Every second while one is in range.", simple, "uat ads-b adsb plane general aviation"},
	{"aircraft-distance", "Aircraft distance beacons", "aircraft", bands.AircraftNavigation, 979 * mhz, 1_085 * mhz, 250 * kHz, 50, Possible,
		"Beacons and radar that tell aircraft how far they are.", "Brief peaks, highest at 1030 MHz.", "All the time near an airport.", "The usual antenna at a window or outside.", "dme tacan transponder radar airport"},
	{"aircraft-positions", "Aircraft positions, 1090 MHz", "aircraft", bands.AircraftPosition, 1_085 * mhz, 1_095 * mhz, 100 * kHz, 200, Easy,
		"Airliners report where they are, twice a second.", "A brief peak at 1090 MHz. More flicker means more aircraft.", "All day where aircraft fly.", "The usual antenna at a window. It is made for up to 1 GHz and still works here.", "ads-b adsb plane flight tracking airliner"},
	{"amateur-23cm", "Amateur radio, 23 cm", "amateur", bands.Amateur, 1_240 * mhz, 1_300 * mhz, 25 * kHz, 20, Hard,
		"Radio amateurs. Airport radar shares the band.", "Thin lines, and brief pulses of radar.", "Rarely.", "An antenna for 1.3 GHz.", "ham 1296"},
}

// The band table has no type for radar, radio astronomy and satellite broadcasts.
var microwave = []Entry{
	{"hydrogen-line", "Hydrogen in the Milky Way", "space", "", 1_419 * mhz, 1_422 * mhz, 10 * kHz, 1000, Hard,
		"Cold gas in our galaxy glows at 1420.4 MHz. Nobody may transmit here.", "A very low, broad bump that only shows after long averaging.", "Always, when the Milky Way is in view.", "A dish or horn, and a low-noise amplifier.", "radio astronomy 21 cm galaxy"},
	{"satellite-phones", "Satellite phones and messages (Inmarsat)", "space", bands.Satellite, 1_525 * mhz, 1_559 * mhz, 25 * kHz, 50, Hard,
		"Satellites over the equator for ships and aircraft.", "Many thin, weak lines that never move.", allDay, skyward, "inmarsat stdc l-band egc"},
	{"gps", "GPS", "space", bands.SatelliteNavigation, 1_565 * mhz, 1_586 * mhz, 50 * kHz, 100, Hard,
		"Navigation satellites at 1575.42 MHz.", "Nothing. The signal lies below the noise, and only a GPS receiver can pull it out.", allDay, "It never shows in a spectrum, whatever the antenna. If you see a peak here, it is something else.", "gnss navigation galileo l1"},
	{"iridium", "Iridium satellites", "space", bands.Satellite, 1_616 * mhz, 1_627 * mhz, 25 * kHz, 100, Hard,
		"Satellite phones and trackers, from satellites that pass all day.", "Very short dashes.", "All the time, in bursts.", skyward, "satellite phone pager"},
	{"weather-satellites-goes", "Weather satellites, 1.7 GHz", "weather", bands.Satellite, 1_675 * mhz, 1_710 * mhz, 25 * kHz, 100, Hard,
		"GOES satellites send pictures of the whole Earth, at 1694.1 MHz among others.", "A weak block 1 MHz wide that never moves.", allDay, "A dish of about 1 meter and a low-noise amplifier.", "goes hrit images space noaa"},
	{"phones-1900", "Mobile phone towers, 1.9 GHz", "phones", bands.MobilePhone, 1_930 * mhz, 1_995 * mhz, 100 * kHz, 10, Easy,
		"Cell towers." + secret, blocks, allDay, "Any antenna within a city.", "lte 5g pcs cell"},
	{"phones-2100", "Mobile phone towers, 2.1 GHz", "phones", bands.MobilePhone, 2_110 * mhz, 2_200 * mhz, 100 * kHz, 10, Easy,
		"Cell towers." + secret, blocks, allDay, "Any antenna within a city.", "lte 5g aws cell"},
	{"satellite-radio", "Satellite radio", "space", bands.Satellite, 2_320 * mhz, 2_345 * mhz, 100 * kHz, 20, Possible,
		"SiriusXM, from satellites and from towers in cities. Encrypted, for subscribers.", "Flat blocks about 2 to 4 MHz wide.", allDay, "An antenna for 2.3 GHz. Towers in a city are stronger than the satellites.", "siriusxm sirius xm"},
	{"wifi-24", "Wi-Fi and Bluetooth, 2.4 GHz", "phones", bands.WiFiBluetooth, 2_400 * mhz, 2_483_500 * kHz, 100 * kHz, 20, Easy,
		"Home networks, headphones and microwave ovens." + secret, "Blocks 20 MHz wide that flicker, and thin dots all over.", "All day near homes.", "Any antenna, close by.", "wlan bluetooth zigbee microwave oven wireless drone"},
	{"phones-2500", "Mobile phones, 2.5 GHz", "phones", bands.MobilePhone, 2_496 * mhz, 2_690 * mhz, 100 * kHz, 10, Easy,
		"5G towers." + secret, blocks, allDay, "Any antenna within a city.", "5g cell"},
	{"weather-radar", "Weather and airport radar, 3 GHz", "weather", bands.Radar, 2_700 * mhz, 3_000 * mhz, 250 * kHz, 50, Possible,
		"Rain radar of the weather service (NEXRAD), and radar at airports.", "A sharp peak for a moment, each time the beam sweeps past.", "Every few seconds to minutes.", nearby + " Best within some 50 km of a radar.", "nexrad doppler wsr-88d rain asr"},
	{"phones-3500", "Mobile phones, 3.5 to 4 GHz", "phones", bands.MobilePhone, 3_450 * mhz, 3_980 * mhz, 250 * kHz, 10, Possible,
		"Newer 5G towers." + secret, "Very wide, flat blocks.", allDay, nearby, "5g c-band cell"},
	{"satellite-tv", "Satellite downlinks, 4 GHz", "space", bands.Satellite, 4_000 * mhz, 4_200 * mhz, 250 * kHz, 50, Hard,
		"Satellites that feed television networks. The part below 4.16 GHz goes to phone networks by 2031.", "Nothing without a dish.", allDay, "A large dish with a receiver head. That head needs its own power supply.", "c-band television dish"},
	{"aircraft-altimeters", "Aircraft altimeters, 4.3 GHz", "aircraft", bands.AircraftNavigation, 4_200 * mhz, 4_400 * mhz, 250 * kHz, 50, Hard,
		"Aircraft measure their height above the ground.", "A weak, wide hump for a few seconds.", "While an aircraft flies low overhead.", nearby + " Only right below an approach.", "radar altimeter radio height"},
	{"wifi-5", "Wi-Fi, 5 GHz", "phones", bands.WiFiBluetooth, 5_150 * mhz, 5_895 * mhz, 250 * kHz, 20, Possible,
		"Faster home networks. Radar and video links of drones share the band." + secret, "Blocks 20 to 160 MHz wide that flicker.", "All day near homes.", "Within a few meters of a router. An antenna for 5 GHz is much better than the usual one.", "wlan wireless ac ax"},
	{"airport-weather-radar", "Airport weather radar, 5.6 GHz", "weather", "", 5_600 * mhz, 5_650 * mhz, 100 * kHz, 100, Hard,
		"Radar that warns of dangerous winds at some large airports. Wi-Fi has to make way for it.", "A sharp peak for a moment, each time the beam sweeps past.", "Every few seconds, at airports that have one.", nearby, "tdwr doppler dfs"},
	{"drone-video", "Drone video, 5.8 GHz", "home", bands.WiFiBluetooth, 5_725 * mhz, 5_850 * mhz, 100 * kHz, 50, Possible,
		"Video links of drones, among a lot of Wi-Fi.", "A steady block 10 to 40 MHz wide while one is flying.", "While someone is flying nearby.", nearby, "fpv video link uav transmitter"},
	{"cars", "Cars and traffic lights, 5.9 GHz", "home", "", 5_895 * mhz, 5_925 * mhz, 100 * kHz, 100, Hard,
		"Cars and roads that warn each other. Few use it so far.", "Very short blocks 10 or 20 MHz wide.", "Rarely.", nearby, "v2x c-v2x its traffic"},
	{"wifi-6", "Wi-Fi, 6 GHz (lower end)", "phones", "", 5_925 * mhz, 6_000 * mhz, 250 * kHz, 50, Possible,
		"Newest home networks. Most of the band lies above 6 GHz, where a HackRF ends." + secret, "Wide blocks that flicker.", "All day near a router that uses it.", "Within a few meters of a router.", "wifi 6e 7 wlan"},
}

package bands

const (
	kHz = 1_000
	mhz = 1_000_000
)

// Region is whose rules Plan follows.
const Region = "United States"

// Plan is in order and does not overlap. It is a simplified version of the United States
// table of frequency allocations: it names what a listener is most likely to receive, not
// everything that is allowed. After a change, run `task docs:bands`.
var Plan = []Band{
	{1_800 * kHz, 2_000 * kHz, Amateur, "Amateur radio, 160 m", "Licensed radio amateurs, mostly at night. Needs a long antenna.", 5 * kHz},
	{26_965 * kHz, 27_410 * kHz, TwoWayRadio, "Citizens band", "Short-range voice radio for anyone, common in trucks.", 10 * kHz},
	{28 * mhz, 29_700 * kHz, Amateur, "Amateur radio, 10 m", "Licensed radio amateurs, over long distances when the sun is active.", 10 * kHz},
	{30 * mhz, 50 * mhz, TwoWayRadio, "Two-way radio, low band", "Older radios of road crews, utilities and public services.", 20 * kHz},
	{50 * mhz, 54 * mhz, Amateur, "Amateur radio, 6 m", "Licensed radio amateurs.", 20 * kHz},
	{54 * mhz, 87_500 * kHz, TVBroadcast, "Television, channels 2 to 6", "Digital TV. Each station is a flat block 6 MHz wide, on the air all day.", 6 * mhz},
	{87_500 * kHz, 108 * mhz, FMBroadcast, "FM radio", "Public music and talk stations. Each is a steady hill about 200 kHz wide, on the air all day. The station can play them.", 300 * kHz},
	{108 * mhz, 118 * mhz, AircraftNavigation, "Aircraft navigation beacons", "Fixed beacons that guide aircraft. Steady and narrow.", 50 * kHz},
	{118 * mhz, 137 * mhz, AircraftVoice, "Aircraft voice", "Pilots and air traffic control. Short bursts of a few seconds, then silence.", 25 * kHz},
	{137 * mhz, 138 * mhz, Satellite, "Weather satellites", "Pictures from satellites in low orbit. Heard for about 10 minutes while one passes over.", 40 * kHz},
	{144 * mhz, 148 * mhz, Amateur, "Amateur radio, 2 m", "Licensed radio amateurs, directly and through repeaters.", 25 * kHz},
	{150 * mhz, 156 * mhz, TwoWayRadio, "Two-way radio, VHF", "Businesses, public services and pagers. Short bursts.", 25 * kHz},
	{156 * mhz, 161_950 * kHz, MarineVoice, "Marine voice", "Ships and harbors, with calls on 156.8 MHz. Trains and businesses share the upper part. Short bursts.", 25 * kHz},
	{161_950 * kHz, 162_050 * kHz, ShipPosition, "Ship positions (AIS)", "Ships report where they are on 161.975 and 162.025 MHz, in bursts of a fraction of a second. One sweep often misses them.", 50 * kHz},
	{162_375 * kHz, 162_575 * kHz, WeatherRadio, "NOAA weather radio", "Public forecasts and warnings around the clock, on seven channels. The station can play them.", 25 * kHz},
	{162_575 * kHz, 174 * mhz, TwoWayRadio, "Two-way radio, federal", "Federal agencies and wireless microphones. Short bursts.", 25 * kHz},
	{174 * mhz, 216 * mhz, TVBroadcast, "Television, channels 7 to 13", "Digital TV. Each station is a flat block 6 MHz wide, on the air all day.", 6 * mhz},
	{222 * mhz, 225 * mhz, Amateur, "Amateur radio, 1.25 m", "Licensed radio amateurs.", 25 * kHz},
	{225 * mhz, 314 * mhz, TwoWayRadio, "Military aircraft", "Military aircraft and their controllers. Short bursts.", 25 * kHz},
	{314 * mhz, 316 * mhz, WirelessSensor, "Remotes and sensors, 315 MHz", "Car keys, garage doors and tire pressure sensors. Bursts of a fraction of a second.", 200 * kHz},
	{400 * mhz, 406 * mhz, Satellite, "Weather balloons and satellites", "Balloons that measure the upper air, usually launched twice a day.", 50 * kHz},
	{420 * mhz, 433_050 * kHz, Amateur, "Amateur radio, 70 cm", "Licensed radio amateurs. Radar shares the band.", 25 * kHz},
	{433_050 * kHz, 434_790 * kHz, WirelessSensor, "Sensors, 433 MHz", "Weather stations, thermometers and remotes at home. Bursts of a fraction of a second, every minute or so. Amateurs share the band.", 200 * kHz},
	{434_790 * kHz, 450 * mhz, Amateur, "Amateur radio, 70 cm", "Licensed radio amateurs, mostly through repeaters.", 25 * kHz},
	{450 * mhz, 470 * mhz, TwoWayRadio, "Two-way radio, UHF", "Businesses, public services and family radios. Short bursts.", 25 * kHz},
	{470 * mhz, 608 * mhz, TVBroadcast, "Television, channels 14 to 36", "Digital TV. Each station is a flat block 6 MHz wide, on the air all day.", 6 * mhz},
	{617 * mhz, 806 * mhz, MobilePhone, "Mobile phones, 600 and 700 MHz", "Wide, steady blocks from cell towers. Public safety networks share part of it.", 5 * mhz},
	{806 * mhz, 824 * mhz, TwoWayRadio, "Two-way radio, 800 MHz", "Radios of police, fire and cities, on their way to a tower.", 25 * kHz},
	{824 * mhz, 851 * mhz, MobilePhone, "Mobile phones, 850 MHz", "Phones on their way to a tower. Strong only if one is close.", 5 * mhz},
	{851 * mhz, 869 * mhz, TwoWayRadio, "Two-way radio towers, 800 MHz", "Towers of police, fire and city radio networks. Some channels are always on.", 25 * kHz},
	{869 * mhz, 894 * mhz, MobilePhone, "Mobile phone towers, 850 MHz", "Wide, steady blocks from cell towers.", 5 * mhz},
	{902 * mhz, 928 * mhz, WirelessSensor, "Sensors and meters, 915 MHz", "Smart meters, sensors and long-range gadgets. Short bursts that hop between frequencies.", 500 * kHz},
	{929 * mhz, 932 * mhz, TwoWayRadio, "Pagers", "Paging towers, common near hospitals.", 25 * kHz},
	{977 * mhz, 979 * mhz, AircraftPosition, "Aircraft positions, 978 MHz", "Small aircraft report where they are, in very short bursts. A sweep often misses them.", 1 * mhz},
	{979 * mhz, 1_085 * mhz, AircraftNavigation, "Aircraft distance beacons", "Beacons and radar that tell aircraft how far they are. Very short pulses.", 1 * mhz},
	{1_085 * mhz, 1_095 * mhz, AircraftPosition, "Aircraft positions, 1090 MHz", "Aircraft report where they are, in very short bursts. A sweep often misses them.", 2 * mhz},
	{1_095 * mhz, 1_215 * mhz, AircraftNavigation, "Aircraft distance beacons", "Beacons and radar that tell aircraft how far they are. Very short pulses.", 1 * mhz},
	{1_240 * mhz, 1_300 * mhz, Amateur, "Amateur radio, 23 cm", "Licensed radio amateurs. Radar shares the band.", 100 * kHz},
	{1_525 * mhz, 1_660 * mhz, Satellite, "Satellites, L band", "Satellite phones and navigation such as GPS. Too weak to see without a special antenna.", 200 * kHz},
	{1_695 * mhz, 2_200 * mhz, MobilePhone, "Mobile phones, 1.7 to 2.2 GHz", "Wide, steady blocks from cell towers, and phones close by.", 5 * mhz},
	{2_400 * mhz, 2_483_500 * kHz, WiFiBluetooth, "Wi-Fi and Bluetooth, 2.4 GHz", "Wi-Fi in blocks 20 MHz wide, Bluetooth hopping across, and microwave ovens. Changes all the time.", 5 * mhz},
	{2_496 * mhz, 2_690 * mhz, MobilePhone, "Mobile phones, 2.5 GHz", "Wide, steady blocks from cell towers.", 5 * mhz},
	{3_450 * mhz, 3_980 * mhz, MobilePhone, "Mobile phones, 3.5 to 4 GHz", "Newer 5G networks, in very wide blocks.", 10 * mhz},
	{5_150 * mhz, 5_895 * mhz, WiFiBluetooth, "Wi-Fi, 5 GHz", "Wi-Fi in blocks 20 to 160 MHz wide. Radar shares part of it.", 20 * mhz},
}

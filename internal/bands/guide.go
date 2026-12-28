package bands

// Guide helps someone to read a type of signal in a spectrum, and to do something with it.
type Guide struct {
	Sound     string `json:"sound"`     // Whether the station can play it, and if not, why.
	Look      string `json:"look"`      // How it looks.
	Next      string `json:"next"`      // What to do with it.
	Technical string `json:"technical"` // For those who want the details.
}

var guides = map[Type]Guide{
	FMBroadcast: {
		"The station can play it, live and recorded.",
		"A rounded hill about 200 kHz wide that stays in place. In the waterfall it is a straight, solid stripe. The highest hills are the closest or most powerful stations.",
		"Click a hill and listen to it. A strong station that you know is also a good test of the antenna and of the frequency scale.",
		"Wideband FM, 75 kHz deviation, stereo pilot at 19 kHz. In the Americas channels are 200 kHz apart, on odd tenths of a MHz.",
	},
	WeatherRadio: {
		"The station can play it, live and recorded.",
		"A thin line on one of seven frequencies, always in the same place.",
		"Listen to the strongest one: it reads the local forecast. If none is there, the transmitter is probably too far away for this antenna.",
		"Narrowband FM, 5 kHz deviation, channels every 25 kHz from 162.400 to 162.550 MHz.",
	},
	TVBroadcast: {
		"Its sound comes with its picture: watch it. The station shows television, live and recorded, with a HackRF.",
		"A flat block 6 MHz wide with steep sides, like a table. It does not change.",
		"Watch it. If nothing comes, the station may be too weak here, or send in the newer format ATSC 3.0, which the station cannot read. Its level over time in History shows whether reception is steady.",
		"ATSC, 8VSB or OFDM. An 8VSB channel has a pilot 310 kHz above its lower edge.",
	},
	AircraftVoice: {
		"Calls between people, and not a broadcast to the public. The station never plays them.",
		"Thin lines that come and go within seconds. Many scans show nothing, although the band is in use.",
		"Go live and watch the waterfall: calls appear as short dashes. The station shows them and does not play them.",
		"AM voice, channels every 25 kHz. 121.5 MHz is the emergency frequency.",
	},
	AircraftNavigation: {
		"A beacon for instruments. There is nothing to hear but tones, and the station does not play them.",
		"Below 118 MHz a thin line that never moves. Near 1 GHz only very short pulses.",
		"Compare its level over time in History. A beacon that is suddenly gone is worth a second scan.",
		"VOR and ILS from 108 to 118 MHz. DME, TACAN and radar transponders from 960 to 1215 MHz, in pulses of a few microseconds.",
	},
	AircraftPosition: {
		"Data, with no sound in it.",
		"Pulses far shorter than a sweep. A scan catches a few of them by chance, as a peak at 978 or 1090 MHz.",
		"Open Find, choose “Aircraft positions, 1090 MHz” and read the messages: a list shows which aircraft are near.",
		"ADS-B: 1090ES with 1 Mbit/s pulse position modulation in 112-bit frames, and UAT at 978 MHz.",
	},
	ShipPosition: {
		"Data, with no sound in it.",
		"Short dashes on two frequencies, 161.975 and 162.025 MHz. Not every scan has one.",
		"Open Find, choose “Ship positions (AIS)” and read the messages: a list shows which ships are near.",
		"AIS: GMSK at 9600 bit/s in slots of 26.7 ms, on channels 87B and 88B.",
	},
	MarineVoice: {
		"Calls between people, and not a broadcast to the public. The station never plays them.",
		"Thin lines that come and go within seconds. 156.8 MHz is used most.",
		"Go live and watch the waterfall. The station shows calls and does not play them.",
		"Narrowband FM, channels every 25 kHz. Channel 16 at 156.800 MHz is for calls and distress.",
	},
	Amateur: {
		"Conversations between people, and not a broadcast to the public. The station never plays them.",
		"Thin lines that last from seconds to minutes. A repeater stays on a little longer than whoever is talking.",
		"Look in History when the band is busy. The station shows activity and does not play it.",
		"Mostly narrowband FM on VHF and UHF, single sideband and Morse below 30 MHz, and various digital modes.",
	},
	TwoWayRadio: {
		"Private calls between people. The station never plays them.",
		"Thin lines that come and go within seconds, on many frequencies. The control channel of a radio network stays on.",
		"Look at how often a frequency is used in History. The station never plays private calls.",
		"Narrowband FM, or digital such as P25 and DMR, in channels of 12.5 or 25 kHz.",
	},
	MobilePhone: {
		"Private and encrypted. The station never plays or reads it.",
		"Flat blocks 5 to 20 MHz wide that are always there. Blocks from phones are weak and flicker.",
		"Compare the blocks over time in History. A tower rarely changes. The content is encrypted and never read.",
		"LTE and 5G NR, OFDM. In most bands towers and phones use separate ranges.",
	},
	WirelessSensor: {
		"Data, with no sound in it.",
		"Short dashes in the waterfall. Many scans show nothing, because a sensor sends for a fraction of a second and then waits.",
		"Open Find, choose an entry for sensors, car keys or garage doors, and read the messages. Then press a remote, or wait a minute for a thermometer.",
		"On-off or frequency-shift keying, often 1 to 20 kbit/s. Some 915 MHz devices use LoRa or hop between channels.",
	},
	WiFiBluetooth: {
		"Private data, mostly encrypted. The station never plays or reads it.",
		"Wide blocks that flicker, and thin dots all over the 2.4 GHz band. Two scans never look the same.",
		"Look at the general level in History to see when the band is busy. The content is encrypted and never read.",
		"Wi-Fi: OFDM in channels of 20 to 160 MHz. Bluetooth: 1 or 2 MHz channels, up to 1600 hops a second.",
	},
	Satellite: {
		"Data, or private and encrypted. The station has nothing to play from it.",
		"A weak line that grows, fades and drifts a little while a satellite or balloon passes. Often nothing at all.",
		"Go live during a pass, with the antenna outside. Weak signals need a special antenna.",
		"Weather satellites at 137 MHz drift by about 3 kHz (Doppler). Balloons near 403 MHz use frequency-shift keying.",
	},
	SatelliteNavigation: {
		"Data, with no sound in it.",
		"Normally nothing. The signals are spread out so far that they lie below the noise.",
		"If something does stand out here, scan again. It is more likely interference than a satellite.",
		"GPS L1 is at 1575.42 MHz with a code of 1.023 Mchip/s, about 20 dB below the noise. Others use the same range.",
	},
	ShortwaveBroadcast: {
		"A public broadcast with sound, but the station cannot play it yet. It needs an AM decoder, and a long antenna.",
		"A line with a mirrored smear on both sides, about 10 kHz wide. It fades slowly up and down.",
		"Look again at another time of day: which stations arrive changes with the sun. The station does not play them yet.",
		"AM, channels 10 kHz apart on medium wave in the Americas and 5 kHz apart on shortwave.",
	},
	TimeSignal: {
		"A public broadcast with a voice and ticks, but the station cannot play it yet. It needs an AM decoder, and a long antenna.",
		"One thin line at exactly 2.5, 5, 10, 15, 20 or 25 MHz.",
		"Compare these frequencies. Which of them arrives depends on the time of day. Receivers can show a false line there too.",
		"WWV in Colorado and WWVH in Hawaii: an AM carrier with a tick every second.",
	},
	Radar: {
		"Pulses, with no sound in them.",
		"Very short pulses that return every few seconds, whenever the antenna turns towards you. Many scans show nothing.",
		"Go live and look for flashes at one frequency in a steady rhythm.",
		"Pulses of about a microsecond, hundreds of them a second, from an antenna that turns once in 5 to 60 seconds.",
	},
	Unknown: {
		"It is not known what this is, so the station does not play it. It could be private.",
		"Something stands out where the station’s table has no entry.",
		"Scan again. If it is still there, look at its History, then go live. Interference from electronics nearby is common.",
		"Receivers also show false signals from strong transmitters elsewhere. A true signal does not move when the gain changes.",
	},
}

# What is on each frequency

What the station expects on each band, and what it can do with it. Back to the
[README](../README.md). This page is written by `task docs:bands` from `internal/bands`, the
same table that the [web page](UI.md) and `GET /v1/bands` use. Do not edit it here.

It follows the rules of the United States, simplified. A type taken from this table is a
likely one, from the frequency alone. It is not proof of what was received.

## Types

| Type | In the API | What this version shows | Can it be played? |
| --- | --- | --- | --- |
| FM radio station | `fm_broadcast` | Sound, live and recorded | The station can play it, live and recorded. |
| Weather radio | `weather_radio` | Sound, live and recorded | The station can play it, live and recorded. |
| Television | `tv_broadcast` | Its picture with sound, live and recorded. See [Watch television](TELEVISION.md) | Its sound comes with its picture: watch it. The station shows television, live and recorded, with a HackRF. |
| Aircraft voice | `aircraft_voice` | When it is there and how strongly, and nothing of its content | Calls between people, and not a broadcast to the public. The station never plays them. |
| Aircraft navigation beacon | `aircraft_navigation` | When it is there and how strongly, and nothing of its content | A beacon for instruments. There is nothing to hear but tones, and the station does not play them. |
| Aircraft position | `aircraft_position` | Its messages: who, where and how fast. See [Read messages](DECODERS.md). On 978 MHz only how strongly | Data, with no sound in it. |
| Ship position | `ship_position` | Its messages: who, where and how fast. See [Read messages](DECODERS.md) | Data, with no sound in it. |
| Marine voice | `marine_voice` | When it is there and how strongly, and nothing of its content | Calls between people, and not a broadcast to the public. The station never plays them. |
| Amateur radio | `amateur` | When it is there and how strongly, and nothing of its content. Except the [pictures of the space station](PICTURES.md) | Conversations between people, and not a broadcast to the public. The station never plays them. |
| Two-way radio | `two_way_radio` | When it is there and how strongly, and nothing of its content | Private calls between people. The station never plays them. |
| Mobile phone network | `mobile_phone` | When it is there and how strongly, and nothing of its content | Private and encrypted. The station never plays or reads it. |
| Wireless sensor or remote | `wireless_sensor` | Its messages: who, where and how fast. See [Read messages](DECODERS.md) | Data, with no sound in it. |
| Wi-Fi or Bluetooth | `wifi_bluetooth` | When it is there and how strongly, and nothing of its content | Private data, mostly encrypted. The station never plays or reads it. |
| Satellite | `satellite` | When it is there and how strongly, and nothing of its content | Data, or private and encrypted. The station has nothing to play from it. |
| Satellite navigation | `satellite_navigation` | When it is there and how strongly, and nothing of its content | Data, with no sound in it. |
| AM or shortwave radio station | `shortwave_broadcast` | When it is there and how strongly, and nothing of its content | A public broadcast with sound, but the station cannot play it yet. It needs an AM decoder, and a long antenna. |
| Time signal | `time_signal` | When it is there and how strongly, and nothing of its content | A public broadcast with a voice and ticks, but the station cannot play it yet. It needs an AM decoder, and a long antenna. |
| Radar | `radar` | When it is there and how strongly, and nothing of its content | Pulses, with no sound in them. |
| Unknown signal | `unknown` | When it is there and how strongly, and nothing of its content | It is not known what this is, so the station does not play it. It could be private. |

## Bands

| MHz | Band | What is there | On the air |
| --- | --- | --- | --- |
| 1 to 1.705 | AM radio | Local talk and music stations, and distant ones at night. Needs a long antenna. | Now and then |
| 1.8 to 2 | Amateur radio, 160 m | Licensed radio amateurs, mostly at night. Needs a long antenna. | Now and then |
| 2.495 to 2.505 | Time signal, 2.5 MHz | The official time of the United States, from Colorado and Hawaii. | Now and then |
| 3.5 to 4 | Amateur radio, 80 m | Licensed radio amateurs, over long distances. Needs a long antenna. | Now and then |
| 4.995 to 5.005 | Time signal, 5 MHz | The official time of the United States, from Colorado and Hawaii. | Now and then |
| 5.9 to 6.2 | Shortwave radio, 49 m | Stations that broadcast to other countries. Which of them arrive depends on the time of day. | Now and then |
| 7 to 7.3 | Amateur radio, 40 m | Licensed radio amateurs, over long distances. Needs a long antenna. | Now and then |
| 7.3 to 7.4 | Shortwave radio, 41 m | Stations that broadcast to other countries. Which of them arrive depends on the time of day. | Now and then |
| 9.4 to 9.9 | Shortwave radio, 31 m | Stations that broadcast to other countries. Which of them arrive depends on the time of day. | Now and then |
| 9.995 to 10.005 | Time signal, 10 MHz | The official time of the United States, from Colorado and Hawaii. | Now and then |
| 10.1 to 10.15 | Amateur radio, 30 m | Licensed radio amateurs, over long distances. Needs a long antenna. | Now and then |
| 11.6 to 12.1 | Shortwave radio, 25 m | Stations that broadcast to other countries. Which of them arrive depends on the time of day. | Now and then |
| 13.57 to 13.87 | Shortwave radio, 22 m | Stations that broadcast to other countries. Which of them arrive depends on the time of day. | Now and then |
| 14 to 14.35 | Amateur radio, 20 m | Licensed radio amateurs, over long distances. Needs a long antenna. | Now and then |
| 14.99 to 15.01 | Time signal, 15 MHz | The official time of the United States, from Colorado and Hawaii. | Now and then |
| 15.1 to 15.8 | Shortwave radio, 19 m | Stations that broadcast to other countries. Which of them arrive depends on the time of day. | Now and then |
| 17.48 to 17.9 | Shortwave radio, 16 m | Stations that broadcast to other countries. Which of them arrive depends on the time of day. | Now and then |
| 18.068 to 18.168 | Amateur radio, 17 m | Licensed radio amateurs, over long distances. Needs a long antenna. | Now and then |
| 19.99 to 20.01 | Time signal, 20 MHz | The official time of the United States, from Colorado and Hawaii. | Now and then |
| 21 to 21.45 | Amateur radio, 15 m | Licensed radio amateurs, over long distances. Needs a long antenna. | Now and then |
| 21.45 to 21.85 | Shortwave radio, 13 m | Stations that broadcast to other countries. Which of them arrive depends on the time of day. | Now and then |
| 24.89 to 24.99 | Amateur radio, 12 m | Licensed radio amateurs, over long distances. Needs a long antenna. | Now and then |
| 24.99 to 25.01 | Time signal, 25 MHz | The official time of the United States, from Colorado and Hawaii. | Now and then |
| 26.965 to 27.41 | Citizens band | Short-range voice radio for anyone, common in trucks. | Now and then |
| 28 to 29.7 | Amateur radio, 10 m | Licensed radio amateurs, over long distances when the sun is active. | Now and then |
| 30 to 50 | Two-way radio, low band | Older radios of road crews, utilities and public services. | In short bursts |
| 50 to 54 | Amateur radio, 6 m | Licensed radio amateurs. | Now and then |
| 54 to 87.5 | Television, channels 2 to 6 | Digital TV. Each station is a flat block 6 MHz wide, on the air all day. | All the time |
| 87.5 to 108 | FM radio | Public music and talk stations. Each is a steady hill about 200 kHz wide, on the air all day. The station can play them. | All the time |
| 108 to 118 | Aircraft navigation beacons | Fixed beacons that guide aircraft. Steady and narrow. | All the time |
| 118 to 137 | Aircraft voice | Pilots and air traffic control. Short bursts of a few seconds, then silence. | In short bursts |
| 137 to 138 | Weather satellites | Pictures from satellites in low orbit. Heard for about 10 minutes while one passes over. | For minutes, a few times a day |
| 144 to 148 | Amateur radio, 2 m | Licensed radio amateurs, directly and through repeaters. | Now and then |
| 150 to 156 | Two-way radio, VHF | Businesses, public services and pagers. Short bursts. | In short bursts |
| 156 to 161.95 | Marine voice | Ships and harbors, with calls on 156.8 MHz. Trains and businesses share the upper part. Short bursts. | In short bursts |
| 161.95 to 162.05 | Ship positions (AIS) | Ships report where they are on 161.975 and 162.025 MHz, in bursts of a fraction of a second. One sweep often misses them. | In short bursts |
| 162.375 to 162.575 | NOAA weather radio | Public forecasts and warnings around the clock, on seven channels. The station can play them, and shows warnings as text. | All the time |
| 162.575 to 174 | Two-way radio, federal | Federal agencies and wireless microphones. Short bursts. | In short bursts |
| 174 to 216 | Television, channels 7 to 13 | Digital TV. Each station is a flat block 6 MHz wide, on the air all day. | All the time |
| 222 to 225 | Amateur radio, 1.25 m | Licensed radio amateurs. | Now and then |
| 225 to 314 | Military aircraft | Military aircraft and their controllers. Short bursts. | In short bursts |
| 314 to 316 | Remotes and sensors, 315 MHz | Car keys, garage doors and tire pressure sensors. Bursts of a fraction of a second. | In short bursts |
| 319 to 320 | Alarm sensors, 319.5 MHz | Door, window and motion sensors of alarm systems, and their remotes. Bursts of a fraction of a second. | In short bursts |
| 344 to 346 | Alarm sensors, 345 MHz | Door, window and motion sensors of alarm systems, and their remotes. Bursts of a fraction of a second. | In short bursts |
| 389 to 391 | Garage doors, 390 MHz | Garage and gate remotes. Bursts of a fraction of a second. | In short bursts |
| 400 to 406 | Weather balloons and satellites | Balloons that measure the upper air, usually launched twice a day. | For minutes, a few times a day |
| 420 to 433.05 | Amateur radio, 70 cm | Licensed radio amateurs. Radar shares the band. | Now and then |
| 433.05 to 434.79 | Sensors, 433 MHz | Weather stations, thermometers and remotes at home. Bursts of a fraction of a second, every minute or so. Amateurs share the band. | In short bursts |
| 434.79 to 450 | Amateur radio, 70 cm | Licensed radio amateurs, mostly through repeaters. | Now and then |
| 450 to 470 | Two-way radio, UHF | Businesses, public services and family radios. Short bursts. | In short bursts |
| 470 to 608 | Television, channels 14 to 36 | Digital TV. Each station is a flat block 6 MHz wide, on the air all day. | All the time |
| 617 to 806 | Mobile phones, 600 and 700 MHz | Wide, steady blocks from cell towers. Public safety networks share part of it. | All the time |
| 806 to 824 | Two-way radio, 800 MHz | Radios of police, fire and cities, on their way to a tower. | In short bursts |
| 824 to 851 | Mobile phones, 850 MHz | Phones on their way to a tower. Strong only if one is close. | Now and then |
| 851 to 869 | Two-way radio towers, 800 MHz | Towers of police, fire and city radio networks. Some channels are always on. | Now and then |
| 869 to 894 | Mobile phone towers, 850 MHz | Wide, steady blocks from cell towers. | All the time |
| 902 to 928 | Sensors and meters, 915 MHz | Smart meters, sensors and long-range gadgets. Short bursts that hop between frequencies. | In short bursts |
| 929 to 932 | Pagers | Paging towers, common near hospitals. | Now and then |
| 977 to 979 | Aircraft positions, 978 MHz | Small aircraft report where they are, in very short bursts. A sweep often misses them. | In short bursts |
| 979 to 1088.5 | Aircraft distance beacons | Beacons and radar that tell aircraft how far they are. Very short pulses. | In short bursts |
| 1088.5 to 1091.5 | Aircraft positions, 1090 MHz | Aircraft report where they are, in very short bursts. A sweep often misses them. | In short bursts |
| 1091.5 to 1215 | Aircraft distance beacons | Beacons and radar that tell aircraft how far they are. Very short pulses. | In short bursts |
| 1240 to 1300 | Amateur radio, 23 cm | Licensed radio amateurs. Radar shares the band. | Now and then |
| 1525 to 1559 | Satellites, 1.5 GHz | Satellite phones and messages. Too weak to see without a special antenna. | Now and then |
| 1559 to 1610 | GPS and similar | Navigation satellites. Always there, and too weak to see without special processing. | Now and then |
| 1610 to 1660 | Satellites, 1.6 GHz | Satellite phones and Iridium. Short bursts, and weak without a special antenna. | Now and then |
| 1675 to 1695 | Weather satellites, 1.7 GHz | Pictures and data from weather satellites. Needs a dish. | Now and then |
| 1695 to 2200 | Mobile phones, 1.7 to 2.2 GHz | Wide, steady blocks from cell towers, and phones close by. | Now and then |
| 2320 to 2345 | Satellite radio | Paid radio from satellites, and from towers in cities. Its content is encrypted. | All the time |
| 2400 to 2483.5 | Wi-Fi and Bluetooth, 2.4 GHz | Wi-Fi in blocks 20 MHz wide, Bluetooth hopping across, and microwave ovens. Changes all the time. | Now and then |
| 2496 to 2690 | Mobile phones, 2.5 GHz | Wide, steady blocks from cell towers. | All the time |
| 2700 to 3450 | Radar, 3 GHz | Weather and airport radar below 3 GHz, ships and the military above. Short pulses. | In short bursts |
| 3450 to 3980 | Mobile phones, 3.5 to 4 GHz | Newer 5G networks, in very wide blocks. | All the time |
| 3980 to 4200 | Satellite downlinks, 4 GHz | Television and data for large dishes. Phone networks take over part of it in the coming years. | Now and then |
| 4200 to 4400 | Aircraft altimeters | Aircraft that measure their height above the ground. Weak and wide. | In short bursts |
| 5150 to 5895 | Wi-Fi, 5 GHz | Wi-Fi in blocks 20 to 160 MHz wide. Radar shares part of it. | Now and then |

A frequency outside these bands is `unknown`. Only the types with sound can be listened to,
because they are broadcasts for the public. The station refuses everything else, whoever asks.

## How to read each type

The first two lines need no knowledge of radio. The third is for those who want it.

### FM radio station

- **Looks like:** A rounded hill about 200 kHz wide that stays in place. In the waterfall it is a straight, solid stripe. The highest hills are the closest or most powerful stations.
- **What to do:** Click a hill and listen to it. A strong station that you know is also a good test of the antenna and of the frequency scale.
- **Technical:** Wideband FM, 75 kHz deviation, stereo pilot at 19 kHz. In the Americas channels are 200 kHz apart, on odd tenths of a MHz.

### Weather radio

- **Looks like:** A thin line on one of seven frequencies, always in the same place.
- **What to do:** Listen to the strongest one: it reads the local forecast. If none is there, the transmitter is probably too far away for this antenna.
- **Technical:** Narrowband FM, 5 kHz deviation, channels every 25 kHz from 162.400 to 162.550 MHz.

### Television

- **Looks like:** A flat block 6 MHz wide with steep sides, like a table. It does not change.
- **What to do:** Watch it. If nothing comes, the station may be too weak here, or send in the newer format ATSC 3.0, which the station cannot read. Its level over time in History shows whether reception is steady.
- **Technical:** ATSC, 8VSB or OFDM. An 8VSB channel has a pilot 310 kHz above its lower edge.

### Aircraft voice

- **Looks like:** Thin lines that come and go within seconds. Many scans show nothing, although the band is in use.
- **What to do:** Go live and watch the waterfall: calls appear as short dashes. The station shows them and does not play them.
- **Technical:** AM voice, channels every 25 kHz. 121.5 MHz is the emergency frequency.

### Aircraft navigation beacon

- **Looks like:** Below 118 MHz a thin line that never moves. Near 1 GHz only very short pulses.
- **What to do:** Compare its level over time in History. A beacon that is suddenly gone is worth a second scan.
- **Technical:** VOR and ILS from 108 to 118 MHz. DME, TACAN and radar transponders from 960 to 1215 MHz, in pulses of a few microseconds.

### Aircraft position

- **Looks like:** Pulses far shorter than a sweep. A scan catches a few of them by chance, as a peak at 978 or 1090 MHz.
- **What to do:** Open Find, choose “Aircraft positions, 1090 MHz” and read the messages: a list shows which aircraft are near.
- **Technical:** ADS-B: 1090ES with 1 Mbit/s pulse position modulation in 112-bit frames, and UAT at 978 MHz.

### Ship position

- **Looks like:** Short dashes on two frequencies, 161.975 and 162.025 MHz. Not every scan has one.
- **What to do:** Open Find, choose “Ship positions (AIS)” and read the messages: a list shows which ships are near.
- **Technical:** AIS: GMSK at 9600 bit/s in slots of 26.7 ms, on channels 87B and 88B.

### Marine voice

- **Looks like:** Thin lines that come and go within seconds. 156.8 MHz is used most.
- **What to do:** Go live and watch the waterfall. The station shows calls and does not play them.
- **Technical:** Narrowband FM, channels every 25 kHz. Channel 16 at 156.800 MHz is for calls and distress.

### Amateur radio

- **Looks like:** Thin lines that last from seconds to minutes. A repeater stays on a little longer than whoever is talking.
- **What to do:** Look in History when the band is busy. The station shows activity and does not play it.
- **Technical:** Mostly narrowband FM on VHF and UHF, single sideband and Morse below 30 MHz, and various digital modes.

### Two-way radio

- **Looks like:** Thin lines that come and go within seconds, on many frequencies. The control channel of a radio network stays on.
- **What to do:** Look at how often a frequency is used in History. The station never plays private calls.
- **Technical:** Narrowband FM, or digital such as P25 and DMR, in channels of 12.5 or 25 kHz.

### Mobile phone network

- **Looks like:** Flat blocks 5 to 20 MHz wide that are always there. Blocks from phones are weak and flicker.
- **What to do:** Compare the blocks over time in History. A tower rarely changes. The content is encrypted and never read.
- **Technical:** LTE and 5G NR, OFDM. In most bands towers and phones use separate ranges.

### Wireless sensor or remote

- **Looks like:** Short dashes in the waterfall. Many scans show nothing, because a sensor sends for a fraction of a second and then waits.
- **What to do:** Open Find, choose an entry for sensors, car keys or garage doors, and read the messages. Then press a remote, or wait a minute for a thermometer.
- **Technical:** On-off or frequency-shift keying, often 1 to 20 kbit/s. Some 915 MHz devices use LoRa or hop between channels.

### Wi-Fi or Bluetooth

- **Looks like:** Wide blocks that flicker, and thin dots all over the 2.4 GHz band. Two scans never look the same.
- **What to do:** Look at the general level in History to see when the band is busy. The content is encrypted and never read.
- **Technical:** Wi-Fi: OFDM in channels of 20 to 160 MHz. Bluetooth: 1 or 2 MHz channels, up to 1600 hops a second.

### Satellite

- **Looks like:** A weak line that grows, fades and drifts a little while a satellite or balloon passes. Often nothing at all.
- **What to do:** Go live during a pass, with the antenna outside. Weak signals need a special antenna.
- **Technical:** Weather satellites at 137 MHz drift by about 3 kHz (Doppler). Balloons near 403 MHz use frequency-shift keying.

### Satellite navigation

- **Looks like:** Normally nothing. The signals are spread out so far that they lie below the noise.
- **What to do:** If something does stand out here, scan again. It is more likely interference than a satellite.
- **Technical:** GPS L1 is at 1575.42 MHz with a code of 1.023 Mchip/s, about 20 dB below the noise. Others use the same range.

### AM or shortwave radio station

- **Looks like:** A line with a mirrored smear on both sides, about 10 kHz wide. It fades slowly up and down.
- **What to do:** Look again at another time of day: which stations arrive changes with the sun. The station does not play them yet.
- **Technical:** AM, channels 10 kHz apart on medium wave in the Americas and 5 kHz apart on shortwave.

### Time signal

- **Looks like:** One thin line at exactly 2.5, 5, 10, 15, 20 or 25 MHz.
- **What to do:** Compare these frequencies. Which of them arrives depends on the time of day. Receivers can show a false line there too.
- **Technical:** WWV in Colorado and WWVH in Hawaii: an AM carrier with a tick every second.

### Radar

- **Looks like:** Very short pulses that return every few seconds, whenever the antenna turns towards you. Many scans show nothing.
- **What to do:** Go live and look for flashes at one frequency in a steady rhythm.
- **Technical:** Pulses of about a microsecond, hundreds of them a second, from an antenna that turns once in 5 to 60 seconds.

### Unknown signal

- **Looks like:** Something stands out where the station’s table has no entry.
- **What to do:** Scan again. If it is still there, look at its History, then go live. Interference from electronics nearby is common.
- **Technical:** Receivers also show false signals from strong transmitters elsewhere. A true signal does not move when the gain changes.

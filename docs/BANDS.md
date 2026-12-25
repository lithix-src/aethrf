# What is on each frequency

What the station expects on each band, and what it can do with it. Back to the
[README](../README.md). This page is written by `task docs:bands` from `internal/bands`, the
same table that the [web page](UI.md) and `GET /v1/bands` use. Do not edit it here.

It follows the rules of the United States, simplified. A type taken from this table is a
likely one, from the frequency alone. It is not proof of what was received.

## Types

| Type | In the API | What this version shows |
| --- | --- | --- |
| FM radio station | `fm_broadcast` | Sound, live and recorded |
| Weather radio | `weather_radio` | Sound, live and recorded |
| Television | `tv_broadcast` | When it is there and how strongly, and nothing of its content |
| Aircraft voice | `aircraft_voice` | When it is there and how strongly, and nothing of its content |
| Aircraft navigation beacon | `aircraft_navigation` | When it is there and how strongly, and nothing of its content |
| Aircraft position | `aircraft_position` | Strength only. Reading its messages is planned |
| Ship position | `ship_position` | Strength only. Reading its messages is planned |
| Marine voice | `marine_voice` | When it is there and how strongly, and nothing of its content |
| Amateur radio | `amateur` | When it is there and how strongly, and nothing of its content |
| Two-way radio | `two_way_radio` | When it is there and how strongly, and nothing of its content |
| Mobile phone network | `mobile_phone` | When it is there and how strongly, and nothing of its content |
| Wireless sensor or remote | `wireless_sensor` | Strength only. Reading its messages is planned |
| Wi-Fi or Bluetooth | `wifi_bluetooth` | When it is there and how strongly, and nothing of its content |
| Satellite | `satellite` | When it is there and how strongly, and nothing of its content |
| Unknown signal | `unknown` | When it is there and how strongly, and nothing of its content |

## Bands

| MHz | Band | What is there |
| --- | --- | --- |
| 1.8 to 2 | Amateur radio, 160 m | Licensed radio amateurs, mostly at night. Needs a long antenna. |
| 26.965 to 27.41 | Citizens band | Short-range voice radio for anyone, common in trucks. |
| 28 to 29.7 | Amateur radio, 10 m | Licensed radio amateurs, over long distances when the sun is active. |
| 30 to 50 | Two-way radio, low band | Older radios of road crews, utilities and public services. |
| 50 to 54 | Amateur radio, 6 m | Licensed radio amateurs. |
| 54 to 87.5 | Television, channels 2 to 6 | Digital TV. Each station is a flat block 6 MHz wide, on the air all day. |
| 87.5 to 108 | FM radio | Public music and talk stations. Each is a steady hill about 200 kHz wide, on the air all day. The station can play them. |
| 108 to 118 | Aircraft navigation beacons | Fixed beacons that guide aircraft. Steady and narrow. |
| 118 to 137 | Aircraft voice | Pilots and air traffic control. Short bursts of a few seconds, then silence. |
| 137 to 138 | Weather satellites | Pictures from satellites in low orbit. Heard for about 10 minutes while one passes over. |
| 144 to 148 | Amateur radio, 2 m | Licensed radio amateurs, directly and through repeaters. |
| 150 to 156 | Two-way radio, VHF | Businesses, public services and pagers. Short bursts. |
| 156 to 161.95 | Marine voice | Ships and harbors, with calls on 156.8 MHz. Trains and businesses share the upper part. Short bursts. |
| 161.95 to 162.05 | Ship positions (AIS) | Ships report where they are on 161.975 and 162.025 MHz, in bursts of a fraction of a second. One sweep often misses them. |
| 162.375 to 162.575 | NOAA weather radio | Public forecasts and warnings around the clock, on seven channels. The station can play them. |
| 162.575 to 174 | Two-way radio, federal | Federal agencies and wireless microphones. Short bursts. |
| 174 to 216 | Television, channels 7 to 13 | Digital TV. Each station is a flat block 6 MHz wide, on the air all day. |
| 222 to 225 | Amateur radio, 1.25 m | Licensed radio amateurs. |
| 225 to 314 | Military aircraft | Military aircraft and their controllers. Short bursts. |
| 314 to 316 | Remotes and sensors, 315 MHz | Car keys, garage doors and tire pressure sensors. Bursts of a fraction of a second. |
| 400 to 406 | Weather balloons and satellites | Balloons that measure the upper air, usually launched twice a day. |
| 420 to 433.05 | Amateur radio, 70 cm | Licensed radio amateurs. Radar shares the band. |
| 433.05 to 434.79 | Sensors, 433 MHz | Weather stations, thermometers and remotes at home. Bursts of a fraction of a second, every minute or so. Amateurs share the band. |
| 434.79 to 450 | Amateur radio, 70 cm | Licensed radio amateurs, mostly through repeaters. |
| 450 to 470 | Two-way radio, UHF | Businesses, public services and family radios. Short bursts. |
| 470 to 608 | Television, channels 14 to 36 | Digital TV. Each station is a flat block 6 MHz wide, on the air all day. |
| 617 to 806 | Mobile phones, 600 and 700 MHz | Wide, steady blocks from cell towers. Public safety networks share part of it. |
| 806 to 824 | Two-way radio, 800 MHz | Radios of police, fire and cities, on their way to a tower. |
| 824 to 851 | Mobile phones, 850 MHz | Phones on their way to a tower. Strong only if one is close. |
| 851 to 869 | Two-way radio towers, 800 MHz | Towers of police, fire and city radio networks. Some channels are always on. |
| 869 to 894 | Mobile phone towers, 850 MHz | Wide, steady blocks from cell towers. |
| 902 to 928 | Sensors and meters, 915 MHz | Smart meters, sensors and long-range gadgets. Short bursts that hop between frequencies. |
| 929 to 932 | Pagers | Paging towers, common near hospitals. |
| 977 to 979 | Aircraft positions, 978 MHz | Small aircraft report where they are, in very short bursts. A sweep often misses them. |
| 979 to 1085 | Aircraft distance beacons | Beacons and radar that tell aircraft how far they are. Very short pulses. |
| 1085 to 1095 | Aircraft positions, 1090 MHz | Aircraft report where they are, in very short bursts. A sweep often misses them. |
| 1095 to 1215 | Aircraft distance beacons | Beacons and radar that tell aircraft how far they are. Very short pulses. |
| 1240 to 1300 | Amateur radio, 23 cm | Licensed radio amateurs. Radar shares the band. |
| 1525 to 1660 | Satellites, L band | Satellite phones and navigation such as GPS. Too weak to see without a special antenna. |
| 1695 to 2200 | Mobile phones, 1.7 to 2.2 GHz | Wide, steady blocks from cell towers, and phones close by. |
| 2400 to 2483.5 | Wi-Fi and Bluetooth, 2.4 GHz | Wi-Fi in blocks 20 MHz wide, Bluetooth hopping across, and microwave ovens. Changes all the time. |
| 2496 to 2690 | Mobile phones, 2.5 GHz | Wide, steady blocks from cell towers. |
| 3450 to 3980 | Mobile phones, 3.5 to 4 GHz | Newer 5G networks, in very wide blocks. |
| 5150 to 5895 | Wi-Fi, 5 GHz | Wi-Fi in blocks 20 to 160 MHz wide. Radar shares part of it. |

A frequency outside these bands is `unknown`. Only the types with sound can be listened to,
because they are broadcasts for the public. The station refuses everything else, whoever asks.

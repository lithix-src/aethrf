# What you can look for

Every kind of signal that the [finder](FINDER.md) knows, from 1 MHz to 6 GHz. Back to the
[README](../README.md). This page is written by `task docs:bands` from `internal/finder`,
the same table that the page and `GET /v1/finder` use. Do not edit it here.

It follows the rules of the United States. How easy each is to receive is a judgement for a
HackRF with a simple antenna. A [reception check](FINDER.md#check-what-you-can-receive)
shows what is really received where you are. To scan one, use `find-` and its ID as the
recipe, for example `find-fm-radio`. Sources are in the [plan](plans/WP7.md#sources).

## Radio and television

| Kind | ID | MHz | You get | How easy |
| --- | --- | --- | --- | --- |
| Television, channels 2 to 6 | `television-low` | 54 to 87.5 | Spectrum | Takes some luck |
| FM radio | `fm-radio` | 87.5 to 108 | Sound | Easy |
| Television, channels 7 to 13 | `television-vhf` | 174 to 216 | Spectrum | Easy |
| Television, channels 14 to 36 | `television-uhf` | 470 to 608 | Spectrum | Easy |

**Television, channels 2 to 6.** Digital TV. Only a few stations use these channels. Looks like: Flat blocks 6 MHz wide, like a table. When: All the time. Needs: A simple antenna. Outside or at a window is better.

**FM radio.** Public music and talk stations. The best first thing to try, because it works almost everywhere. Looks like: Rounded hills about 200 kHz wide that never move. When: All the time. Needs: Any antenna, also indoors.

**Television, channels 7 to 13.** Digital TV. Looks like: Flat blocks 6 MHz wide, like a table. When: All the time. Needs: A simple antenna. Outside or at a window is better.

**Television, channels 14 to 36.** Digital TV. Most stations are here. Looks like: Flat blocks 6 MHz wide, like a table. When: All the time. Needs: A simple antenna. Outside or at a window is better.

## Weather

| Kind | ID | MHz | You get | How easy |
| --- | --- | --- | --- | --- |
| Weather satellites, 137 MHz | `weather-satellites` | 137 to 138 | Spectrum | Needs special equipment |
| NOAA weather radio | `weather-radio` | 162.375 to 162.575 | Sound | Easy |
| Weather balloons | `weather-balloons` | 400 to 406 | Spectrum | Takes some luck |
| Weather satellites, 1.7 GHz | `weather-satellites-goes` | 1675 to 1710 | Spectrum | Needs special equipment |
| Weather and airport radar, 3 GHz | `weather-radar` | 2700 to 3000 | Spectrum | Takes some luck |
| Airport weather radar, 5.6 GHz | `airport-weather-radar` | 5600 to 5650 | Spectrum | Needs special equipment |

**Weather satellites, 137 MHz.** Russian Meteor-M satellites send pictures at 137.1 and 137.9 MHz. The American NOAA satellites were switched off in 2025. Looks like: A block 120 kHz wide that grows and fades within 10 to 15 minutes. When: A few passes a day. Needs: An antenna with a free view of the sky, such as a V-dipole.

**NOAA weather radio.** Public forecasts and warnings, read aloud around the clock on seven channels. Looks like: A thin line that never moves. When: All the time. Needs: A simple antenna. Outside or at a window is better.

**Weather balloons.** Balloons that measure the upper air and send what they find. Looks like: A thin line that drifts a little, for up to two hours. When: Twice a day, between 3 and 5 o’clock, morning and afternoon, Pacific standard time, if one is launched within some 200 km. Needs: A simple antenna outside, with a free view of the sky.

**Weather satellites, 1.7 GHz.** GOES satellites send pictures of the whole Earth, at 1694.1 MHz among others. Looks like: A weak block 1 MHz wide that never moves. When: All the time. Needs: A dish of about 1 meter and a low-noise amplifier.

**Weather and airport radar, 3 GHz.** Rain radar of the weather service (NEXRAD), and radar at airports. Looks like: A sharp peak for a moment, each time the beam sweeps past. When: Every few seconds to minutes. Needs: Works close by. An antenna for this range is much better than a simple one. Best within some 50 km of a radar.

**Airport weather radar, 5.6 GHz.** Radar that warns of dangerous winds at some large airports. Wi-Fi has to make way for it. Looks like: A sharp peak for a moment, each time the beam sweeps past. When: Every few seconds, at airports that have one. Needs: Works close by. An antenna for this range is much better than a simple one.

## Aircraft

| Kind | ID | MHz | You get | How easy |
| --- | --- | --- | --- | --- |
| Aircraft navigation beacons | `aircraft-navigation` | 108 to 118 | Spectrum | Takes some luck |
| Aircraft voice | `aircraft-voice` | 118 to 137 | Spectrum | Takes some luck |
| Aircraft text messages (VDL) | `aircraft-data` | 136 to 137 | Spectrum | Takes some luck |
| Military aircraft | `military-aircraft` | 225 to 314 | Spectrum | Takes some luck |
| Small aircraft positions, 978 MHz | `aircraft-positions-978` | 977 to 979 | Spectrum. No decoder yet | Takes some luck |
| Aircraft distance beacons | `aircraft-distance` | 979 to 1085 | Spectrum | Takes some luck |
| Aircraft positions, 1090 MHz | `aircraft-positions` | 1085 to 1095 | Messages, with `find-aircraft-messages`. Or the spectrum | Easy |
| Aircraft altimeters, 4.3 GHz | `aircraft-altimeters` | 4200 to 4400 | Spectrum | Needs special equipment |

**Aircraft navigation beacons.** Fixed beacons near airports that guide aircraft. Looks like: Thin lines that never move. When: All the time. Needs: A simple antenna, at a window or outside, within some 50 km of a beacon.

**Aircraft voice.** Pilots and air traffic control. Looks like: Thin lines that come and go within seconds. When: Many times an hour near an airport. Needs: A simple antenna. Outside or at a window is better.

**Aircraft text messages (VDL).** Short data messages between aircraft and their airlines. Older ones, ACARS, are at 131.550 MHz. Looks like: Short dashes 25 kHz wide, most of them at 136.975 MHz. When: Every few seconds near a busy airport. Needs: A simple antenna. Outside or at a window is better.

**Military aircraft.** Voice of military aircraft and their controllers. Looks like: Thin lines that come and go within seconds. When: Rarely, except near a base. Needs: A simple antenna. Outside or at a window is better.

**Small aircraft positions, 978 MHz.** Small aircraft in the United States report where they are. Looks like: A brief peak at 978 MHz. When: Every second while one is in range. Needs: A simple antenna. Outside or at a window is better.

**Aircraft distance beacons.** Beacons and radar that tell aircraft how far they are. Looks like: Brief peaks, highest at 1030 MHz. When: All the time near an airport. Needs: A simple antenna at a window or outside.

**Aircraft positions, 1090 MHz.** Airliners report where they are, twice a second. Looks like: A brief peak at 1090 MHz. More flicker means more aircraft. When: All day where aircraft fly. Needs: A simple antenna at a window.

**Aircraft altimeters, 4.3 GHz.** Aircraft measure their height above the ground. Looks like: A weak, wide hump for a few seconds. When: While an aircraft flies low overhead. Needs: Works close by. An antenna for this range is much better than a simple one. Only right below an approach.

## Ships and boats

| Kind | ID | MHz | You get | How easy |
| --- | --- | --- | --- | --- |
| Marine voice | `marine-voice` | 156 to 161.95 | Spectrum | Takes some luck |
| Ship positions (AIS) | `ship-positions` | 161.95 to 162.05 | Messages, with `find-ship-messages`. Or the spectrum | Takes some luck |

**Marine voice.** Ships, harbors and the coast guard, with calls on 156.800 MHz. Looks like: Thin lines that come and go within seconds. When: Now and then near the water. Needs: A simple antenna, close to the water or high up.

**Ship positions (AIS).** Ships report where they are on 161.975 and 162.025 MHz. Looks like: Short dashes on two frequencies. When: Every few seconds near a busy harbor. Needs: A simple antenna, close to the water or high up.

## Around the house

| Kind | ID | MHz | You get | How easy |
| --- | --- | --- | --- | --- |
| Car keys and garage doors, 315 MHz | `remotes-315` | 314 to 316 | Messages, with `find-devices-315`. Or the spectrum | Easy |
| Alarm sensors, 319.5 MHz | `alarms-319` | 319 to 320 | Messages, with `find-devices-319`. Or the spectrum | Takes some luck |
| Alarm sensors, 345 MHz | `alarms-345` | 344 to 346 | Messages, with `find-devices-345`. Or the spectrum | Takes some luck |
| Garage doors, 390 MHz | `garage-390` | 389 to 391 | Messages, with `find-devices-390`. Or the spectrum | Takes some luck |
| Sensors at home, 433 MHz | `sensors-433` | 433.05 to 434.79 | Messages, with `find-devices-433`. Or the spectrum | Easy |
| Smart meters | `meters` | 902 to 928 | Messages, with `find-devices-915`. Or the spectrum | Takes some luck |
| LoRa and other gadgets, 915 MHz | `lora` | 902 to 928 | Spectrum. No decoder yet | Takes some luck |
| Drone video, 5.8 GHz | `drone-video` | 5725 to 5850 | Spectrum | Takes some luck |
| Cars and traffic lights, 5.9 GHz | `cars` | 5895 to 5925 | Spectrum | Needs special equipment |

**Car keys and garage doors, 315 MHz.** Remotes and tire pressure sensors. Looks like: Short dashes while a button is pressed. When: When someone presses a remote. Try your own. Needs: A simple antenna, within some 20 meters.

**Alarm sensors, 319.5 MHz.** Door, window and motion sensors of some alarm systems, and their remotes. Looks like: Short dashes near 319.5 MHz. When: When a door opens, and about every hour. Needs: A simple antenna, within some 50 meters.

**Alarm sensors, 345 MHz.** Door, window and motion sensors of some alarm systems, and their remotes. Looks like: Short dashes near 345 MHz. When: When a door opens, and about every hour. Needs: A simple antenna, within some 50 meters.

**Garage doors, 390 MHz.** Garage and gate remotes. Newer ones also use 310 and 315 MHz. Looks like: Short dashes while a button is pressed. When: When someone presses a remote. Try your own. Needs: A simple antenna, within some 20 meters.

**Sensors at home, 433 MHz.** Weather stations, thermometers and remotes. Looks like: Short dashes, most of them at 433.92 MHz. When: Every minute or so if there is a sensor nearby. Needs: A simple antenna, within some 50 meters.

**Smart meters.** Electricity, gas and water meters that report their readings. Looks like: Short dashes that hop between frequencies. When: Every minute or so near houses, if the utility uses this kind. Needs: A simple antenna. Outside or at a window is better.

**LoRa and other gadgets, 915 MHz.** Long-range gadgets such as LoRaWAN sensors and Meshtastic radios. Looks like: Short, flat blocks 125 to 500 kHz wide. When: Now and then in a city. Needs: A simple antenna. Outside or at a window is better.

**Drone video, 5.8 GHz.** Video links of drones, among a lot of Wi-Fi. Looks like: A steady block 10 to 40 MHz wide while one is flying. When: While someone is flying nearby. Needs: Works close by. An antenna for this range is much better than a simple one.

**Cars and traffic lights, 5.9 GHz.** Cars and roads that warn each other. Few use it so far. Looks like: Very short blocks 10 or 20 MHz wide. When: Rarely. Needs: Works close by. An antenna for this range is much better than a simple one.

## Phones and internet

| Kind | ID | MHz | You get | How easy |
| --- | --- | --- | --- | --- |
| Mobile phones, 600 and 700 MHz | `phones-600` | 617 to 806 | Spectrum | Easy |
| Mobile phone towers, 850 MHz | `phones-850` | 869 to 894 | Spectrum | Easy |
| Mobile phone towers, 1.9 GHz | `phones-1900` | 1930 to 1995 | Spectrum | Easy |
| Mobile phone towers, 2.1 GHz | `phones-2100` | 2110 to 2200 | Spectrum | Easy |
| Wi-Fi and Bluetooth, 2.4 GHz | `wifi-24` | 2400 to 2483.5 | Spectrum | Easy |
| Mobile phones, 2.5 GHz | `phones-2500` | 2496 to 2690 | Spectrum | Easy |
| Mobile phones, 3.5 to 4 GHz | `phones-3500` | 3450 to 3980 | Spectrum | Takes some luck |
| Wi-Fi, 5 GHz | `wifi-5` | 5150 to 5895 | Spectrum | Takes some luck |
| Wi-Fi, 6 GHz (lower end) | `wifi-6` | 5925 to 6000 | Spectrum | Takes some luck |

**Mobile phones, 600 and 700 MHz.** Cell towers and phones. The content is encrypted and never read. Looks like: Flat, wide blocks that do not move. When: All the time. Needs: Any antenna, also indoors.

**Mobile phone towers, 850 MHz.** Cell towers. The content is encrypted and never read. Looks like: Flat, wide blocks that do not move. When: All the time. Needs: Any antenna, also indoors.

**Mobile phone towers, 1.9 GHz.** Cell towers. The content is encrypted and never read. Looks like: Flat, wide blocks that do not move. When: All the time. Needs: Any antenna within a city.

**Mobile phone towers, 2.1 GHz.** Cell towers. The content is encrypted and never read. Looks like: Flat, wide blocks that do not move. When: All the time. Needs: Any antenna within a city.

**Wi-Fi and Bluetooth, 2.4 GHz.** Home networks, headphones and microwave ovens. The content is encrypted and never read. Looks like: Blocks 20 MHz wide that flicker, and thin dots all over. When: All day near homes. Needs: Any antenna, close by.

**Mobile phones, 2.5 GHz.** 5G towers. The content is encrypted and never read. Looks like: Flat, wide blocks that do not move. When: All the time. Needs: Any antenna within a city.

**Mobile phones, 3.5 to 4 GHz.** Newer 5G towers. The content is encrypted and never read. Looks like: Very wide, flat blocks. When: All the time. Needs: Works close by. An antenna for this range is much better than a simple one.

**Wi-Fi, 5 GHz.** Faster home networks. Radar and video links of drones share the band. The content is encrypted and never read. Looks like: Blocks 20 to 160 MHz wide that flicker. When: All day near homes. Needs: Within a few meters of a router. An antenna for 5 GHz is much better than a simple one.

**Wi-Fi, 6 GHz (lower end).** Newest home networks. Most of the band lies above 6 GHz, where a HackRF ends. The content is encrypted and never read. Looks like: Wide blocks that flicker. When: All day near a router that uses it. Needs: Within a few meters of a router.

## Satellites and space

| Kind | ID | MHz | You get | How easy |
| --- | --- | --- | --- | --- |
| Pictures from the space station, 145.8 MHz | `space-pictures-145` | 145.785 to 145.815 | [Pictures](PICTURES.md), with `find-pictures-145`. Or the spectrum | Needs special equipment |
| Pictures from the space station, 437.55 MHz | `space-pictures-437` | 437.535 to 437.565 | [Pictures](PICTURES.md), with `find-pictures-437`. Or the spectrum | Takes some luck |
| Hydrogen in the Milky Way | `hydrogen-line` | 1419 to 1422 | Spectrum | Needs special equipment |
| Satellite phones and messages (Inmarsat) | `satellite-phones` | 1525 to 1559 | Spectrum | Needs special equipment |
| GPS | `gps` | 1565 to 1586 | Spectrum | Needs special equipment |
| Iridium satellites | `iridium` | 1616 to 1627 | Spectrum | Needs special equipment |
| Satellite radio | `satellite-radio` | 2320 to 2345 | Spectrum | Takes some luck |
| Satellite downlinks, 4 GHz | `satellite-tv` | 4000 to 4200 | Spectrum | Needs special equipment |

**Pictures from the space station, 145.8 MHz.** The International Space Station sent pictures here until 2025, on a few days a year. The events of 2026 used 437.55 MHz. Looks like: A line about 5 to 10 kHz wide that slowly moves down, for 36 seconds to 3 minutes at a time, with a pause between pictures. When: Only on a few days, announced on ariss.org, and only while the space station passes: up to six times a day, for up to 10 minutes. Needs: A simple antenna outside, with a free view of the sky. Look up when it passes over you: the station does not know.

**Pictures from the space station, 437.55 MHz.** The International Space Station sends pictures here on a few days a year. All events of 2026 used this frequency. Looks like: A line about 5 to 10 kHz wide that slowly moves down, for 36 seconds to 3 minutes at a time, with a pause between pictures. When: Only on a few days, announced on ariss.org, and only while the space station passes: up to six times a day, for up to 10 minutes. Needs: A simple antenna outside, with a free view of the sky. Look up when it passes over you: the station does not know.

**Hydrogen in the Milky Way.** Cold gas in our galaxy glows at 1420.4 MHz. Nobody may transmit here. Looks like: A very low, broad bump that only shows after long averaging. When: Always, when the Milky Way is in view. Needs: A dish or horn, and a low-noise amplifier.

**Satellite phones and messages (Inmarsat).** Satellites over the equator for ships and aircraft. Looks like: Many thin, weak lines that never move. When: All the time. Needs: A special antenna with a free view of the sky, and an amplifier close to it.

**GPS.** Navigation satellites at 1575.42 MHz. Looks like: Nothing. The signal lies below the noise, and only a GPS receiver can pull it out. When: All the time. Needs: It never shows in a spectrum, whatever the antenna. If you see a peak here, it is something else.

**Iridium satellites.** Satellite phones and trackers, from satellites that pass all day. Looks like: Very short dashes. When: All the time, in bursts. Needs: A special antenna with a free view of the sky, and an amplifier close to it.

**Satellite radio.** SiriusXM, from satellites and from towers in cities. Encrypted, for subscribers. Looks like: Flat blocks about 2 to 4 MHz wide. When: All the time. Needs: An antenna for 2.3 GHz. Towers in a city are stronger than the satellites.

**Satellite downlinks, 4 GHz.** Satellites that feed television networks. The part below 4.16 GHz goes to phone networks by 2031. Looks like: Nothing without a dish. When: All the time. Needs: A large dish with a receiver head. That head needs its own power supply.

## Two-way radio

| Kind | ID | MHz | You get | How easy |
| --- | --- | --- | --- | --- |
| Citizens band (CB) | `cb-radio` | 26.965 to 27.41 | Spectrum | Needs special equipment |
| Two-way radio, low band | `two-way-low` | 30 to 50 | Spectrum | Needs special equipment |
| Two-way radio, VHF | `two-way-vhf` | 150 to 156 | Spectrum | Takes some luck |
| Trains | `trains` | 160.2 to 161.6 | Spectrum | Takes some luck |
| Two-way radio, UHF | `two-way-uhf` | 450 to 470 | Spectrum | Easy |
| Police, fire and city radio, 800 MHz | `two-way-800` | 851 to 869 | Spectrum | Easy |
| Pagers | `pagers` | 929 to 932 | Spectrum | Easy |

**Citizens band (CB).** Short-range voice radio for anyone, common in trucks. Looks like: Thin lines that come and go within seconds. When: Now and then. More along highways. Needs: An antenna for 27 MHz, which is meters long.

**Two-way radio, low band.** Older radios of road crews, utilities and public services. Few are left. Looks like: Thin lines that come and go within seconds. When: Rarely. Needs: An antenna for 40 MHz.

**Two-way radio, VHF.** Businesses, public services and some pagers. Looks like: Thin lines that come and go within seconds. When: Now and then. Needs: A simple antenna. Outside or at a window is better.

**Trains.** Railroads share the upper part of the marine band. Looks like: Thin lines that come and go within seconds. When: When a train is near. Needs: A simple antenna. Outside or at a window is better.

**Two-way radio, UHF.** Businesses, public services, and family radios at 462 and 467 MHz. Looks like: Thin lines that come and go within seconds. When: Many times an hour near a city. Needs: A simple antenna. Outside or at a window is better.

**Police, fire and city radio, 800 MHz.** Towers of public radio networks. Often encrypted, and never played. Looks like: Thin lines. Some control channels are always on. When: Control channels all the time. Needs: A simple antenna. Outside or at a window is better.

**Pagers.** Paging towers, common near hospitals. Their messages are private and never read. Looks like: Thin lines about 10 kHz wide, for seconds at a time. When: Every few minutes near a city. Needs: A simple antenna. Outside or at a window is better.

## Amateur radio

| Kind | ID | MHz | You get | How easy |
| --- | --- | --- | --- | --- |
| Amateur radio, 10 m | `amateur-10m` | 28 to 29.7 | Spectrum | Needs special equipment |
| Amateur radio, 6 m | `amateur-6m` | 50 to 54 | Spectrum | Needs special equipment |
| Amateur radio, 2 m | `amateur-2m` | 144 to 148 | Spectrum | Takes some luck |
| Amateur radio, 1.25 m | `amateur-125cm` | 222 to 225 | Spectrum | Needs special equipment |
| Amateur radio, 70 cm | `amateur-70cm` | 434.79 to 450 | Spectrum | Takes some luck |
| Amateur radio, 23 cm | `amateur-23cm` | 1240 to 1300 | Spectrum | Needs special equipment |

**Amateur radio, 10 m.** Radio amateurs, across oceans when the sun is active. Looks like: Thin lines that come and go within seconds. When: By day, in years with an active sun. Needs: An antenna for 28 MHz, which is meters long.

**Amateur radio, 6 m.** Radio amateurs. Suddenly far away on some summer days. Looks like: Thin lines that come and go within seconds. When: Now and then, mostly in summer. Needs: An antenna for 50 MHz.

**Amateur radio, 2 m.** Radio amateurs and their repeaters. Position reports (APRS) at 144.390 MHz, and at times the space station at 145.800 MHz. Looks like: Thin lines that come and go within seconds. When: Several times an hour near a city. Needs: A simple antenna. Outside or at a window is better.

**Amateur radio, 1.25 m.** Radio amateurs. Few use it. Looks like: Thin lines that come and go within seconds. When: Rarely. Needs: A simple antenna. Outside or at a window is better.

**Amateur radio, 70 cm.** Radio amateurs and their repeaters. Looks like: Thin lines that come and go within seconds. When: Several times an hour near a city. Needs: A simple antenna. Outside or at a window is better.

**Amateur radio, 23 cm.** Radio amateurs. Airport radar shares the band. Looks like: Thin lines, and brief pulses of radar. When: Rarely. Needs: An antenna for 1.3 GHz.

## Long distance, below 30 MHz

| Kind | ID | MHz | You get | How easy |
| --- | --- | --- | --- | --- |
| AM radio, upper half | `am-radio` | 1 to 1.7 | Spectrum | Needs special equipment |
| All of shortwave | `shortwave` | 2 to 26 | Spectrum | Needs special equipment |
| Amateur radio, 80 m | `amateur-80m` | 3.5 to 4 | Spectrum | Needs special equipment |
| Shortwave radio at night, 49 m | `shortwave-49m` | 5.9 to 6.2 | Spectrum | Needs special equipment |
| Amateur radio, 40 m | `amateur-40m` | 7 to 7.3 | Spectrum | Needs special equipment |
| Shortwave radio, 31 m | `shortwave-31m` | 9.4 to 9.9 | Spectrum | Needs special equipment |
| Time signals (WWV) | `time-signals` | 9.995 to 10.005 | Spectrum | Needs special equipment |
| Amateur radio, 20 m | `amateur-20m` | 14 to 14.35 | Spectrum | Needs special equipment |
| Shortwave radio by day, 19 m | `shortwave-19m` | 15.1 to 15.8 | Spectrum | Needs special equipment |

**AM radio, upper half.** Local talk and music stations. A HackRF starts at 1 MHz, so the lower half of the dial is missing. Looks like: Thin lines every 10 kHz. When: All day, and from far away at night. Needs: A long wire outside. A HackRF gets weaker towards 1 MHz, so expect only strong stations.

**All of shortwave.** Distant broadcasts, radio amateurs and time signals, in one look. The narrower kinds show more detail. Looks like: Groups of thin lines. Which groups are busy changes with the hour. When: Lower frequencies at night, higher ones by day. Needs: A long wire outside. A HackRF gets weaker towards 1 MHz, so expect only strong stations.

**Amateur radio, 80 m.** Radio amateurs within a few hundred kilometers. Looks like: Thin lines close together. When: Mostly at night. Needs: A long wire outside. A HackRF gets weaker towards 1 MHz, so expect only strong stations.

**Shortwave radio at night, 49 m.** Stations that broadcast to other countries. Looks like: Lines about 10 kHz wide, 5 kHz apart. When: In the evening and at night. Needs: A long wire outside. A HackRF gets weaker towards 1 MHz, so expect only strong stations.

**Amateur radio, 40 m.** Radio amateurs across the continent. Looks like: Thin lines close together. When: Day and night. Farther at night. Needs: A long wire outside. A HackRF gets weaker towards 1 MHz, so expect only strong stations.

**Shortwave radio, 31 m.** Stations that broadcast to other countries. One of the busiest bands. Looks like: Lines about 10 kHz wide, 5 kHz apart. When: Day and night. Best around sunset. Needs: A long wire outside. A HackRF gets weaker towards 1 MHz, so expect only strong stations.

**Time signals (WWV).** The official time of the United States, from Colorado and Hawaii, on 10 MHz. Also on 2.5, 5, 15, 20 and 25 MHz. Looks like: One thin line at exactly 10 MHz. Receivers can show a false one there too. When: All day. Which frequency arrives depends on the time of day. Needs: A long wire outside. A HackRF gets weaker towards 1 MHz, so expect only strong stations.

**Amateur radio, 20 m.** Radio amateurs all over the world. Looks like: Thin lines close together. When: By day. Needs: A long wire outside. A HackRF gets weaker towards 1 MHz, so expect only strong stations.

**Shortwave radio by day, 19 m.** Stations that broadcast to other countries. Looks like: Lines about 10 kHz wide, 5 kHz apart. When: By day. Needs: A long wire outside. A HackRF gets weaker towards 1 MHz, so expect only strong stations.

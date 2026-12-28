# What to look for in each kind of signal

What a skilled operator checks first, and how a good, a weak and a false reading look. Back to the
[README](../README.md). This page is
written by `task docs:bands` from `internal/library/kinds/table`, the same files that `GET /v1/kinds` and the
snapshot use. Do not edit it here.

[The snapshot](SNAPSHOT.md) shows how the station uses it to judge a record.

| Kind | ID | Width that fits | One scan is enough |
| --- | --- | --- | --- |
| [FM radio station](kinds/broadcasts.md#fm-radio-station) | `fm-radio` | 100 to 450 kHz | yes |
| [NOAA weather radio](kinds/broadcasts.md#noaa-weather-radio) | `weather-radio` | 0 to 60 kHz | yes |
| [Television channel](kinds/broadcasts.md#television-channel) | `television` | 3500 to 8000 kHz | yes |
| [AM or shortwave station](kinds/broadcasts.md#am-or-shortwave-station) | `shortwave` | 0 to 40 kHz | yes |
| [Time signal (WWV)](kinds/broadcasts.md#time-signal-wwv) | `time-signal` | 0 to 40 kHz | yes |
| [Aircraft voice](kinds/air-and-sea.md#aircraft-voice) | `aircraft-voice` | 0 to 60 kHz | no |
| [Navigation beacon](kinds/air-and-sea.md#navigation-beacon) | `navigation-beacon` | 0 to 80 kHz | yes |
| [Distance beacons and transponders near 1 GHz](kinds/air-and-sea.md#distance-beacons-and-transponders-near-1-ghz) | `distance-beacon` | not checked | no |
| [Aircraft altimeters](kinds/air-and-sea.md#aircraft-altimeters) | `altimeter` | not checked | no |
| [Aircraft positions (ADS-B)](kinds/air-and-sea.md#aircraft-positions-ads-b) | `aircraft-messages` | not checked | no |
| [Marine voice](kinds/air-and-sea.md#marine-voice) | `marine-voice` | 0 to 60 kHz | no |
| [Ship positions (AIS)](kinds/air-and-sea.md#ship-positions-ais) | `ship-messages` | 0 to 60 kHz | no |
| [Two-way radio](kinds/voice.md#two-way-radio) | `two-way-radio` | 0 to 60 kHz | no |
| [Amateur radio](kinds/voice.md#amateur-radio) | `amateur-radio` | 0 to 60 kHz | no |
| [Wireless sensors and remotes](kinds/data.md#wireless-sensors-and-remotes) | `sensors-and-remotes` | 0 to 600 kHz | no |
| [Phone network](kinds/data.md#phone-network) | `mobile-phone` | 1000 to 100000 kHz | yes |
| [Wi-Fi and Bluetooth](kinds/data.md#wi-fi-and-bluetooth) | `wifi-bluetooth` | not checked | no |
| [Weather satellite in low orbit](kinds/space-and-radar.md#weather-satellite-in-low-orbit) | `weather-satellite` | 40 to 200 kHz | no |
| [Pictures from the space station](kinds/space-and-radar.md#pictures-from-the-space-station) | `space-station-pictures` | 0 to 40 kHz | no |
| [Weather balloon](kinds/space-and-radar.md#weather-balloon) | `weather-balloon` | 0 to 200 kHz | yes |
| [Satellites above 1.5 GHz](kinds/space-and-radar.md#satellites-above-15-ghz) | `high-satellite` | not checked | yes |
| [GPS and similar](kinds/space-and-radar.md#gps-and-similar) | `satellite-navigation` | none: it cannot be seen | yes |
| [Radar](kinds/space-and-radar.md#radar) | `radar` | not checked | no |
| [Signal without a name](kinds/space-and-radar.md#signal-without-a-name) | `unknown` | not checked | yes |

# WP9 plan: read aircraft, ship and sensor messages

Back to the [README](../../README.md). Builds on [WP6](WP6.md) and [WP7](WP7.md). Asked for by
the owner on 2026-12-26: “let's get decoders first so we have initial data in which to review
and connect with the agentry”.

| Part | What | State |
| --- | --- | --- |
| 1 | [Aircraft](../DECODERS.md): ADS-B on 1090 MHz | Built, **not yet tried with a radio** |
| 2 | Ships: AIS on 161.975 and 162.025 MHz | Planned, a pull request of its own |
| 3 | Wireless sensors, such as weather stations | Planned. The owner decided on 2026-12-26: every sensor that can be decoded, also tire pressure, door, alarm and meter sensors, although fixed IDs can identify a person's car or home. Car keys and other remotes are not sensors, and are not read |

## Outcome of part 1

Someone picks “Aircraft positions” in the finder and presses “Read aircraft”. They see which
aircraft are near, where, how high and how fast, live or in a record that stays. An agent
reads the same through the API or MCP.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Whose decoder? | Our own, in Go: `internal/adsb` | No second program that opens the radio, nothing more to install, and it is tested with samples made for it |
| Where do the samples come from? | `aetherrf-rx`, which already listens. `-u adsb` opens a second, narrow range around 1090 MHz | It cannot transmit. Without the option it still refuses everything but public broadcasts |
| Is it private communication? | No. Aircraft [broadcast it](https://www.faa.gov/air_traffic/technology/equipadsb/privacy) for anyone to receive | Only these broadcasts are read. Replies to radar are not |
| Which frequency? | Fixed at 1090 MHz, by the class | A decoder that can be pointed elsewhere would need rules about where |
| What counts as a message? | One whose checksum is right. No bit is ever repaired | A repaired message can be an invented one |
| What counts as an aircraft? | Two messages from one address. Single ones are counted, as `heard_once` | Noise can pass a checksum by chance |
| Where is it? | Only from a matching pair of messages within 10 s | Each message alone fits many places, and choosing one would be a guess |
| Which height? | Barometric only | Mixing it with the satellite height would be wrong by hundreds of feet |
| How does someone start it? | A built-in recipe, `find-aircraft-messages`, next to the sweep that the entry always had | Queue, stop, records and permissions stay as they are. `finder` covers it |
| How is it stored? | A count on the observation, and one row per aircraft that nothing can change | The record says what was heard, and the last value of each kind. Not a track |
| A new tool for agents? | No. `aetherrf_find_signals` names the recipe, `aetherrf_read_observations` returns the aircraft | Fewer tools are easier to choose from |
| A map? | Not yet | Map pictures would have to come from the internet, and the page works without it |

## What it does not do

978 MHz (small aircraft in the United States), older transponders that only answer radar,
positions of aircraft on the ground, and tracks over time.

## Sources

Checked on 2026-12-26.

| Fact | Source |
| --- | --- |
| Message layout, checksum, position and speed, and the messages in the tests | [The 1090 Megahertz Riddle](https://books.open.tudelft.nl/home/catalog/book/11) |
| What is broadcast, to whom, and how an operator can use a changing address | [FAA](https://www.faa.gov/air_traffic/technology/equipadsb/privacy) |
| What each gain does | [HackRF documentation](https://hackrf.readthedocs.io/en/latest/setting_gain.html) |

The gains of the recipe (40 and 40 dB, amplifier off) are a starting point and not a
measurement. A strong transmitter nearby may need less.

## Edge cases

1. Nothing is read: the record says so, and that this does not mean that nothing flies there.
2. The station has no `aetherrf-rx`: the finder says that there is no decoder, as before.
3. Samples were lost: the record counts how often. Messages sent then are missing.
4. The sender lies or is wrong: the station cannot tell, and says that these are the
   aircraft's own words.
5. Simulation: the aircraft are called `SIM…`, have no assigned address, and are marked.
6. An operator uses a temporary address: it is shown as sent. The station looks up no owner.

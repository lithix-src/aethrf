# WP9 plan: read aircraft, ship and sensor messages

Back to the [README](../../README.md). Builds on [WP6](WP6.md) and [WP7](WP7.md). Asked for by
the owner on 2026-12-26: “let's get decoders first so we have initial data in which to review
and connect with the agentry”.

| Part | What | State |
| --- | --- | --- |
| 1 | [Aircraft](../DECODERS.md): ADS-B on 1090 MHz | Built, and works with a radio |
| 2 | [Ships](../SHIPS.md): AIS on 161.975 and 162.025 MHz | Built, **not yet tried with a radio** |
| 3 | [Wireless sensors, with car keys and garage remotes](../SENSORS.md) | Built, **not yet tried with a radio**. The owner decided on 2026-12-26: every sensor that can be decoded, also tire pressure, door, alarm and meter sensors, although fixed IDs can identify a person's car or home. Remotes were added the same day, with [a limit](#sensors-and-remotes-part-3) |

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
| A map? | Not in this package. [Work package 10](WP10.md) added one | Map pictures would have to come from the internet, until the station had a map of its own |

## Decisions for ships

Asked for with it, by the owner: “from the aspects that can also be read, we need clean labeling
and context management in ui”. So part 2 also gave everything that is read
[the same frame](../DECODERS.md#how-everything-that-is-read-is-shown).

| Question | Decision | Why |
| --- | --- | --- |
| Whose decoder? | Our own, `internal/ais`, instead of AIS-catcher as first planned | The reasons for aircraft hold here too |
| Which channels? | Both at once, from one stream of samples | Ships take turns between them |
| How are bits found? | Several readers run side by side, for 5 timings and 11 frequency errors on each channel. The checksum picks the right one | A message lasts 27 ms, and neither the HackRF nor a ship is exactly on frequency |
| Which messages? | 1 to 5, 9, 18, 19, 21 and 24: position, identity and voyage | The others are addressed to someone, or hold free text |
| How long? | 2 minutes, and a live list of 10 minutes | At anchor a ship sends every 3 minutes, and its name comes every 6 |
| Is an emergency beacon an alert? | No. It is named with “or a test of one” | Tests use the same messages, and the station must not claim a cause |
| Aircraft and ships in one list? | No. Each has a path, a table and a filter of its own | They share few values, and mixing them hides what a value means |

## Sensors and remotes (part 3)

The owner asked on 2026-12-26 that remotes are read too, code included, and that a device is easy
to discover and register, “so it doesn't have to be done manually”.

| Question | Decision | Why |
| --- | --- | --- |
| What is said about any remote? | Kind, button where it can be read, fixed or rolling code, time and strength. Never the code, or bits or samples it could be rebuilt from | A fixed code opens the door it belongs to, so a record of it would be a copy of someone's key |
| When is a fixed code shown? | Only for a remote that an owner registered as their own | It is their key |
| How is one registered? | Owner only. The station listens, the owner presses the remote several times within a short time, sees what was heard and confirms | Someone else's remote is rarely heard several times in that window. Hearing one never registers it |
| Can agents or other logins do it? | No, whatever their level | It unlocks a key |
| How is it made hard to register someone else's? | 3 presses of one remote within 20 s, and none if a second remote was heard twice meanwhile. What was found is kept in memory for 5 minutes. Only a search can lead to a registration, so nobody can type in a code that they got elsewhere | It has to be in the owner's hand |
| Whose decoder? | [rtl_433](https://github.com/merbanan/rtl_433), Ubuntu's package `rtl-433`, as a program that reads samples from our pipe | It knows some 250 kinds of devices. It never opens the radio, and cannot transmit |
| Which frequencies? | 315, 319.5, 345, 390, 433.92 and 915 MHz, one at a time | What the finder knows of. A HackRF cannot take in two of them at once |
| How many samples? | 250,000 a second below 800 MHz, and a million at 915 MHz | Of 56 test recordings, rtl_433 read 53 at the lower rate and 45 at the higher one. Devices at 915 MHz need more bandwidth |
| How are codes kept out? | `internal/devices` lets through what it knows by name: 74 kinds of remotes, and fields that are measurements. Everything else is left out | A list of what to hide would miss the next new field |
| What if two decoders claim one transmission? | A known remote wins, then a right checksum | A cheap remote is often taken for a smoke detector |
| Sensors and remotes in one list? | One request and record, because one receiver hears both at once. Three groups in it, each with a table of its own | See [three groups](../SENSORS.md#three-groups) |
| When is something listed? | Remotes after one press, sensors after one message with a checksum or two without | Nobody presses a remote twice for the station |
| Can the station send a code? | No. It stays receive-only | [CLAUDE.md](../../CLAUDE.md) |

Checked: nothing that part 3 adds makes other records say more. `aetherrf-rx` opens these
frequencies only with `-u ism`, whose samples go to the decoder and nowhere else. Sound stays limited
to public broadcasts. A stored or live spectrum is one moment, or a mean over 100 ms or more, and
cannot show bits of a millisecond. A scenario test searches the answers, the log and the journal
for the codes of its remotes.

## What it does not do

Devices that hop between frequencies, use LoRa or encrypt their messages, 978 MHz (small aircraft in the United States), older transponders that only answer radar,
positions of aircraft on the ground, ships' messages by satellite, and tracks over time.

## Sources

Checked on 2026-12-26.

| Fact | Source |
| --- | --- |
| Message layout, checksum, position and speed, and the messages in the tests | [The 1090 Megahertz Riddle](https://books.open.tudelft.nl/home/catalog/book/11) |
| What is broadcast, to whom, and how an operator can use a changing address | [FAA](https://www.faa.gov/air_traffic/technology/equipadsb/privacy) |
| When ships send what, and the message types | [US Coast Guard](https://www.navcen.uscg.gov/node/89) |
| The ship messages in the tests | `test/sample.aivdm` of [gpsd](https://gitlab.com/gpsd/gpsd), BSD license |
| What sensors and remotes send, and the recordings for the tests by hand | [rtl_433](https://github.com/merbanan/rtl_433) 23.11 and [its test recordings](https://github.com/merbanan/rtl_433_tests), checked on 2026-12-26 |
| What each gain does | [HackRF documentation](https://hackrf.readthedocs.io/en/latest/setting_gain.html) |

The gains for ships (32 and 30 dB) and sensors (24 and 24 dB) are a starting point and not a
measurement. Those for aircraft were 40 and 40 dB. The first record with a radio, on 2026-12-27, had a
background of -48 dB, which is noise of about 11 of 128 steps. That left only some 20 dB for aircraft,
so near ones were cut off. The receiver's own noise needs about one step. So they are now 40 and 20 dB,
which costs a weak signal about 0.3 dB and gives a strong one 20 dB more room. This follows from the
noise and holds for any antenna. It has not been tried with a radio.

That record held about 18 messages of each aircraft in 26 s, where some 100 can be expected. Since then
the decoder adds up each pulse as a wave, which cancels noise and echoes, and falls back to its power
for aircraft that are off their frequency. With made-up signals it reads 98 of 100 messages at 6.5 dB
above the noise, where it read 76. The antenna matters as much, and its part is not known.

The ship decoder got the same treatment before it met a real ship. It took each bit for a frequency,
which is simple and makes noise worse. Now it also follows the phase of the wave from bit to bit, with
more guesses at the frequency. With made-up signals it reads at least 95 of 100 position reports when a
bit has 8 dB more energy than the noise in one hertz. Before, it read none there, and needed about
14 dB for the same. In 160 s of noise it read nothing. One second of samples takes a third of a second of
one processor core of the test machine instead of a fifth.

The aircraft record also had a thin line at 1088.0 MHz, 18 dB above the noise. That is 136 times the sample rate of
8 MHz, so it is most likely the receiver's own clock. Such lines are marked and never count as reception.

## Edge cases

1. Nothing is read: the record says so, and that this does not mean that nothing flies there.
2. The station has no `aetherrf-rx`, or for sensors no `rtl_433`: the finder says that there is no decoder, as before.
   If `rtl_433` stops by itself, the fault is `adapter_error`, and does not blame the radio.
3. Samples were lost: the record counts how often. Messages sent then are missing.
4. The sender lies or is wrong: the station cannot tell, and says that these are the
   aircraft's own words.
5. Simulation: the aircraft are called `SIM…`, have no assigned address, and are marked.
6. An operator uses a temporary address: it is shown as sent. The station looks up no owner.

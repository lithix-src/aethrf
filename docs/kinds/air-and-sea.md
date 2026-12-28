# Kinds: aircraft and ships

Back to [all kinds](../KINDS.md) or the [README](../../README.md). This page is
written by `task docs:bands` from `internal/library/kinds/table`, the same files that `GET /v1/kinds` and the
snapshot use. Do not edit it here.

## Aircraft voice

ID: `aircraft-voice`. Look with `find-aircraft-voice`. Watch live for 5 minutes. One scan catches only who speaks at that moment.

1. A thin line that comes and goes within seconds.
2. The same few frequencies again and again.
3. One that never stops, which is a recorded airport report and a good test.

| Reading | How it looks |
| --- | --- |
| Good | 15 dB or more above the noise while someone speaks. |
| Weak | Seen in one look only. |
| False | On a frequency that never pauses and lies on a round multiple of 10 MHz. |
| Nothing | Finding no aircraft voice is normal for a single scan. Calls last seconds, with long pauses. |

**Confused with:**

- FM stations just below 108 MHz: In an overloaded receiver they show up here as wide hills, not as thin lines.
- Aircraft data at 136.975 MHz: Dashes far shorter than a second.

**Next:** See how often each frequency was used. The station never plays calls.

**Where the limits come from:**

- All values: our judgement.

## Navigation beacon

ID: `navigation-beacon`. Look with `find-aircraft-navigation`. One scan.

1. A thin line between 108 and 118 MHz that never moves and never pauses.
2. The same level at every look, because the beacon stands still.

| Reading | How it looks |
| --- | --- |
| Good | 15 dB or more above the noise, in every look. |
| Weak | There in some scans only. |
| False | A hill 100 kHz wide or more, which is FM radio in the wrong place. |
| Nothing | Finding no navigation beacon means that none is within reach of this antenna. |

**Confused with:**

- FM radio in an overloaded receiver: It is wide, and vanishes when the gain is lowered.

**Next:** Watch its level in the history. A beacon that is suddenly gone is worth another scan.

**Where the limits come from:**

- All values: our judgement.

## Distance beacons and transponders near 1 GHz

ID: `distance-beacon`. Look with `find-aircraft-distance`. Many sweeps, or live for a minute.

1. Pulses of a few microseconds. A scan catches some by chance, on another frequency each time.
2. 1030 and 1090 MHz, where most of the traffic is.

| Reading | How it looks |
| --- | --- |
| Good | Seen again and again on the same frequency. |
| Weak | Seen once. |
| False | A line that is always there. Beacons send pulses. |
| Nothing | Finding no distance beacon is normal. The pulses are far shorter than the time between two sweeps. |

**Confused with:**

- A line of the receiver: It is there in every look, and thin.

**Next:** Read the aircraft messages at 1090 MHz. They say more.

**Would need new processing:** Pulses have to be timed to tell the systems apart.

**Where the limits come from:**

- All values: our judgement.

## Aircraft altimeters

ID: `altimeter`. Look with `find-aircraft-altimeters`. Live, beside an airport.

1. A faint, wide rise for a few seconds while an aircraft passes low overhead.

| Reading | How it looks |
| --- | --- |
| Good | A rise that comes together with an aircraft. |
| Weak | Anything else. |
| False | A steady signal. |
| Nothing | Finding no altimeter is normal everywhere but beside a runway. |

**Confused with:**

- Links and phone networks next to it: They do not pass by.

**Next:** Compare the time with the aircraft messages.

**Where the limits come from:**

- All values: our judgement.

## Aircraft positions (ADS-B)

ID: `aircraft-messages`. Look with `find-aircraft-messages`. 30 seconds.

1. Messages that were read, and not the spectrum. One message lasts about a tenth of a millisecond.
2. Messages for each aircraft and second. Each sends up to 6 on average.
3. How many aircraft were heard only once.

| Reading | How it looks |
| --- | --- |
| Good | 2 messages or more for each aircraft and second. Then positions are complete. |
| Weak | Fewer than 2 for each aircraft and second. Most were lost on the way, so farther aircraft are missing altogether. |
| False | A line in the spectrum that stays on. Only messages prove aircraft. |
| Nothing | If no aircraft was heard, there can still be some. Ones that are far, low or behind a building go unheard with this antenna. |

**Confused with:**

- A line of the receiver at 1088 MHz: It is a multiple of the sample rate, 8 MHz.

**Next:** Read the messages once more. If they stay few, move the antenna to a window or change the gain by one step.

**Where the limits come from:**

- An aircraft should send at most 6.2 messages a second on average ([source](https://arxiv.org/pdf/1809.09026)).
- 2 messages for each aircraft and second as the limit between good and weak: our judgement.

## Marine voice

ID: `marine-voice`. Look with `find-marine-voice`. Watch live for 10 minutes.

1. A thin line that comes and goes within seconds.
2. 156.8 MHz, the calling channel, and then the same talk on another channel.

| Reading | How it looks |
| --- | --- |
| Good | 15 dB or more above the noise while someone speaks. |
| Weak | Seen in one look only. |
| False | A line that never pauses, above 157 MHz. That is mostly a pager or a business. |
| Nothing | Finding no marine voice is normal for a single scan, also at the coast. |

**Confused with:**

- Trains and businesses above 160 MHz: The frequency alone does not settle it. Inland it is hardly ever a ship.

**Next:** Read the ship messages. They name the ships that are near.

**Where the limits come from:**

- All values: our judgement.

## Ship positions (AIS)

ID: `ship-messages`. Look with `find-ship-messages`. 10 minutes in all. A ship under way reports every 2 to 10 seconds, and one at anchor every 3 minutes.

1. Messages that were read. A burst lasts 27 ms, so a scan mostly misses it.
2. Bursts on both channels, 161.975 and 162.025 MHz. A ship takes turns.

| Reading | How it looks |
| --- | --- |
| Good | A ship under way with several messages a minute. |
| Weak | One message in 10 minutes, or ships that were heard only once. |
| False | A line that stays on. AIS is sent in bursts. |
| Nothing | If no ship was heard, there can still be some. Under 3 minutes that does not even exclude a ship at anchor close by. |

**Confused with:**

- Weather radio 0.4 MHz higher: It never pauses.

**Next:** Read for 10 minutes. If weather radio at 162 MHz arrives well, distance or hills are the likely limit.

**Where the limits come from:**

- Every 2 to 10 seconds under way and every 3 minutes at anchor ([source](https://navcen.uscg.gov/node/89)).
- What counts as good and weak: our judgement.

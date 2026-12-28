# Kinds: satellites, radar and the unknown

Back to [all kinds](../KINDS.md) or the [README](../../README.md). This page is
written by `task docs:bands` from `internal/library/kinds/table`, the same files that `GET /v1/kinds` and the
snapshot use. Do not edit it here.

## Weather satellite in low orbit

ID: `weather-satellite`. Look with `find-weather-satellites`. Live during a pass, about 10 minutes. Look up the time of the pass first.

1. A flat-topped hill about 120 kHz wide at 137.1 or 137.9 MHz.
2. It rises, is strongest after some 5 minutes, and sinks again.

| Reading | How it looks |
| --- | --- |
| Good | 10 dB or more above the noise in the middle of the pass. |
| Weak | Only just there for a minute or two. |
| False | Something that is there for longer than 15 minutes. |
| Nothing | Finding no weather satellite is normal outside of a pass, which is most of the day. |

**Confused with:**

- Aircraft voice below 137 MHz: Thin lines that last for seconds.

**Next:** Compare the time with a table of passes.

**Would need new processing:** The picture, and the small drift of the frequency: it is about 3 kHz, less than one bin.

**Where the limits come from:**

- 120 kHz wide, at 137.9 MHz with 137.1 MHz in reserve ([source](https://sigidwiki.com/wiki/Low_Rate_Picture_Transmission_(LRPT))).
- The dB values and the times: our judgement.

## Pictures from the space station

ID: `space-station-pictures`. Look with `find-space-pictures-437`. Live during a pass on an announced day, about 10 minutes.

1. One line at 437.55 or 145.8 MHz, up to 15 kHz wide.
2. It stays for the whole of a picture, 36 seconds or 2 to 3 minutes, then pauses, and comes back.
3. Its frequency sinks during a pass, by up to 20 kHz at 437.55 MHz.

| Reading | How it looks |
| --- | --- |
| Good | 15 dB or more above the noise in the middle of the pass, and a picture without holes. |
| Weak | Only parts of a picture arrive. |
| False | Something that is there for longer than 12 minutes, or on another day. Radio amateurs use both ranges. |
| Nothing | Finding no pictures is normal. They are sent on a few days a year. |

**Confused with:**

- A repeater or a talk of radio amateurs: It stays at one frequency, and pauses in the rhythm of speech.

**Next:** Receive the pictures. The method is receive-space-pictures.

**Would need new processing:** Nothing more. The station turns it into pictures, and into nothing else.

**Where the limits come from:**

- 437.55 MHz in 2026 and 145.8 MHz before ([source](https://www.ariss.org/upcoming-sstv-events.html)).
- The shift, from the speed of the space station: our judgement.
- The dB values and the times: our judgement.

## Weather balloon

ID: `weather-balloon`. Look with `find-weather-balloons`. One scan every 10 minutes for 2 hours, from 23:00 or 11:00 UTC.

1. A thin line between 400 and 406 MHz that stays for an hour or more, and drifts slowly.
2. It appears shortly before 00:00 or 12:00 UTC.

| Reading | How it looks |
| --- | --- |
| Good | 10 dB or more above the noise, in several scans in a row. |
| Weak | Seen in one scan. |
| False | Something that is there all day. |
| Nothing | Finding no weather balloon is normal at other hours, or if no launch site is within some 200 km. |

**Confused with:**

- Satellite uplinks and beacons at 401 to 406 MHz: Bursts of a second and not a lasting line.

**Next:** See in the history when it began and ended.

**Would need new processing:** Its measurements and its position need a decoder.

**Where the limits come from:**

- Launched up to an hour before 00:00 and 12:00 UTC, for over two hours, at 400 to 405.9 MHz ([source](https://www.weather.gov/upperair/factsheet)).
- The width and the distance: our judgement.

## Satellites above 1.5 GHz

ID: `high-satellite`. Look with `find-satellite-radio`. One scan.

1. Nothing, with a simple antenna. What does stand out needs another explanation first.
2. Satellite radio at 2320 to 2345 MHz is the exception. In cities it comes from towers.

| Reading | How it looks |
| --- | --- |
| Good | It is there with a dish or patch antenna and gone when that points elsewhere. |
| Weak | Anything that a simple antenna shows. |
| False | A strong or thin line. That is nearly always from the ground or from the receiver. |
| Nothing | Finding no high satellite is normal without a special antenna. |

**Confused with:**

- Phone towers and links on the ground: They do not care where the antenna points.

**Next:** Leave it out, or look closer if it is strong.

**Where the limits come from:**

- All values: our judgement.

## GPS and similar

ID: `satellite-navigation`. Look with `find-gps`. One scan.

1. Nothing. The signals lie below the noise.
2. Something that does stand out, which is interference and worth reporting.

| Reading | How it looks |
| --- | --- |
| Good | None can be seen, however good the reception is. |
| Weak | The same. |
| False | Every peak. It is not a navigation satellite. |
| Nothing | Finding no satellite navigation is exactly what is expected. It does not mean that GPS is missing. |

**Confused with:**

- Interference from electronics or a transmitter: Everything that is visible here is that.

**Next:** Look closer, and see whether it was there before.

**Would need new processing:** Finding a satellite takes its code.

**Where the limits come from:**

- They arrive at about -158.5 dBW, far below the noise of a receiver ([source](https://www.gps.gov/technical/ps/2020-civil-monitoring-performance-specification.pdf)).

## Radar

ID: `radar`. Look with `find-weather-radar`. Live for 3 minutes. One scan mostly misses it.

1. A flash at one frequency each time the antenna turns past, in a steady rhythm of seconds to a minute.
2. The same frequency every time.

| Reading | How it looks |
| --- | --- |
| Good | At least 4 flashes at equal pauses. |
| Weak | One flash. |
| False | A line that is always there. |
| Nothing | Finding no radar is normal. The beam points somewhere else nearly all of the time, and a sweep can miss a pulse of 2 microseconds. |

**Confused with:**

- Phone networks above 3.45 GHz: Wide blocks that never pause.

**Next:** Watch live and measure the pause.

**Would need new processing:** The length of the pulses, which tells kinds of radar apart.

**Where the limits come from:**

- Weather radar turns at 5 to 30 degrees a second, so once in 12 to 72 seconds, with pulses of 1.5 to 4.8 microseconds ([source](https://roc.noaa.gov/public-documents/wsr88d/NEXRAD-Technical-Information.pdf)).
- 4 flashes as enough for a rhythm: our judgement.

## Signal without a name

ID: `unknown`. Look with `look-closer`. One closer look, 5 MHz to either side. Then live, if it is still there.

1. Is it there again in a second look? Many are not.
2. Width and shape. Thin is a carrier or a narrow channel, a hill is one wide station, and a block is digital.
3. Whether it never pauses, comes and goes, or repeats.
4. Neighbors at equal distances, a multiple of 10 MHz, or twice the frequency of a strong station. All three speak for a false signal.

| Reading | How it looks |
| --- | --- |
| Good | There in two looks, 15 dB or more above the noise, with no sign that the receiver made it. |
| Weak | Seen once, or close to the limit. |
| False | It moves or vanishes when the gain changes, or stays when the antenna is unscrewed. |
| Nothing | If nothing stood out, weak and short signals can still be there. They go unseen in a look like this. |

**Confused with:**

- A strong station elsewhere: Lower the gain by 8 dB. A true signal gets weaker by as much, and a false one by more.
- Electronics nearby: Switch off lamps, chargers and screens one by one.

**Next:** Look closer at it, and report it as unidentified with frequency, width and strength.

**Would need new processing:** The modulation: it takes the signal itself, and the station keeps only levels.

**Where the limits come from:**

- Unexpected frequencies that come with more gain are a sign of distortion ([source](https://hackrf.readthedocs.io/en/latest/setting_gain.html)).
- 15 dB and 8 dB: our judgement.

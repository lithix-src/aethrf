# Kinds: broadcasts

Back to [all kinds](../KINDS.md) or the [README](../../README.md). This page is
written by `task docs:bands` from `internal/library/kinds/table`, the same files that `GET /v1/kinds` and the
snapshot use. Do not edit it here.

## FM radio station

ID: `fm-radio`. Look with `find-fm-radio`. One scan. All stations are always on the air.

1. A rounded hill 100 to 450 kHz wide, not a thin line.
2. Its center on an odd tenth of a MHz, such as 94.9.
3. There in every look. Its height may move by a few dB.

| Reading | How it looks |
| --- | --- |
| Good | 25 dB or more above the noise. It plays clearly. |
| Weak | Under 15 dB. Sound has static, and the measured width is too small. |
| False | Off the odd tenths, or beside a station that is much stronger. |
| Nothing | Finding no FM station points to the antenna, its cable or the gain first, because FM stations are on the air nearly everywhere. |

**Confused with:**

- The digital sidebands of a strong station: They are two flat shoulders some 100 to 200 kHz beside its center, equally strong.
- An overloaded receiver: Hills between the channels, which vanish when the gain is lowered.

**Next:** Listen to it. The sound settles what it is, and many stations send their name as text.

**Would need new processing:** Stereo sound, and the digital channels of HD Radio.

**Where the limits come from:**

- Beyond 120 kHz from its center an FM station is at least 25 dB weaker, and beyond 240 kHz at least 35 dB ([source](https://www.law.cornell.edu/cfr/text/47/73.317)).
- 100 to 450 kHz as measured here, and 25 dB for clear sound: our judgement.

## NOAA weather radio

ID: `weather-radio`. Look with `find-weather-radio`. One scan. It never stops sending.

1. A thin line at one of seven frequencies, 162.400 to 162.550 MHz in steps of 25 kHz.
2. There in every look, day and night.

| Reading | How it looks |
| --- | --- |
| Good | 20 dB or more above the noise. |
| Weak | Under 15 dB. Speech is hard to follow. |
| False | A line between the seven frequencies, or one that comes and goes. |
| Nothing | Finding no weather radio can mean that no transmitter is near, because they reach about 40 miles. It says nothing about ships beside it at 162 MHz. |

**Confused with:**

- Two-way radio next to it: Calls stop after seconds. Weather radio does not.

**Next:** Listen to it. It names its place.

**Where the limits come from:**

- Seven frequencies, around the clock, about 40 miles ([source](https://www.weather.gov/dtx/nwr_faq)).
- 60 kHz as measured here, and the dB values: our judgement.

## Television channel

ID: `television`. Look with `find-television-uhf`. One scan. Stations are always on the air.

1. A flat block about 6 MHz wide with steep sides.
2. A thin peak 0.31 MHz above its lower edge, the pilot. It is often all that a weak channel shows.
3. No change from look to look.

| Reading | How it looks |
| --- | --- |
| Good | The whole block stands out, by 15 dB or more. |
| Weak | Only the pilot stands out, as a thin line. |
| False | A block that is much narrower or wider than 6 MHz. |
| Nothing | Finding no television channel means that none arrives with this antenna. If most of a range is filled with channels, the noise is judged too high and channels can go unseen. |

**Confused with:**

- A phone tower: Phone blocks are 5, 10 or 20 MHz wide, have no pilot, and begin at 617 MHz.
- A line of the receiver: The pilot sits 0.31 MHz above a channel edge. Look closer for the block to its right.

**Next:** Watch the channel. Its programs then have names, and there is a picture with sound.

**Would need new processing:** Stations that send in the newer format, ATSC 3.0, need another decoder.

**Where the limits come from:**

- 6 MHz channels, with the pilot 309.44 kHz above the lower edge ([source](https://sigidwiki.com/wiki/ATSC_Broadcast)).
- 3.5 to 8 MHz as measured here, because noise eats the edges: our judgement.

## AM or shortwave station

ID: `shortwave`. Look with `find-shortwave`. One scan by day and one at night. They differ.

1. A thin line, with a smear of about 5 kHz on both sides that the bins hardly show.
2. Several in a row, spaced 5 or 10 kHz.
3. Slow fading over seconds to minutes.

| Reading | How it looks |
| --- | --- |
| Good | 20 dB or more above the noise, at both looks a few minutes apart. |
| Weak | It fades in and out of the noise. |
| False | A line that is equally strong day and night. That is often electronics nearby. |
| Nothing | Finding no shortwave station is normal with a short antenna. It needs a long wire, and the right time of day. |

**Confused with:**

- Noise of power supplies and screens: Many lines at equal distances, or a broad hump, that ends when a device is switched off.

**Next:** Look again at another time of day.

**Would need new processing:** The station has no AM decoder, so it cannot play them.

**Where the limits come from:**

- All values: our judgement.

## Time signal (WWV)

ID: `time-signal`. Look with `find-time-signals`. One scan by day and one at night.

1. One thin line at exactly 2.5, 5, 10, 15, 20 or 25 MHz.
2. The same line at another of these frequencies. Two together make it far more likely.

| Reading | How it looks |
| --- | --- |
| Good | It fades slowly, and is stronger at some hours than at others. |
| Weak | Under 15 dB with a short antenna. Do not call it received. |
| False | A line that never changes by a dB. Receivers make lines of their own at round frequencies. |
| Nothing | Finding no time signal is normal with a short antenna. |

**Confused with:**

- A line of the receiver: Unscrew the antenna and scan again. A line that stays was never on the air.

**Next:** Compare its level by day and by night in the history.

**Would need new processing:** The ticks and the voice need an AM decoder.

**Where the limits come from:**

- 2.5, 5, 10, 15, 20 and 25 MHz ([source](https://nist.gov/pml/time-and-frequency-division/time-distribution/radio-station-wwv)).
- The dB values: our judgement.

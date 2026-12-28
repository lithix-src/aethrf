# Kinds: two-way radio

Back to [all kinds](../KINDS.md) or the [README](../../README.md). This page is
written by `task docs:bands` from `internal/library/kinds/table`, the same files that `GET /v1/kinds` and the
snapshot use. Do not edit it here.

## Two-way radio

ID: `two-way-radio`. Look with `find-two-way-uhf`. Watch live for 5 minutes, or use a duty and count how often each frequency is on.

1. Thin lines, 12.5 or 25 kHz apart, that come and go within seconds.
2. One that never pauses while others beside it come and go. That is the control channel of a radio network.
3. How often each one is used, more than how strong it is.

| Reading | How it looks |
| --- | --- |
| Good | 15 dB or more above the noise, seen in several looks. |
| Weak | Seen once, close to the limit. |
| False | Many lines at equal distances that all come and go together. That is one strong transmitter in an overloaded receiver. |
| Nothing | Finding no two-way radio is normal for a single scan. It means that nobody near spoke at that moment. |

**Confused with:**

- Pagers and control channels: They send data without a pause, and are thin and steady.
- Electronics nearby: Lines at equal distances that never pause.

**Next:** See in the history how often it is used. The station never plays or reads calls.

**Would need new processing:** Telling voice, data and digital systems such as P25 and DMR apart.

**Where the limits come from:**

- A digital channel of the P25 kind is 12.5 kHz wide ([source](https://sigidwiki.com/wiki/P25)).
- Everything else: our judgement.

## Amateur radio

ID: `amateur-radio`. Look with `find-amateur-2m`. Watch live for 10 minutes, best in the evening.

1. A thin line that lasts from seconds to minutes.
2. A repeater, which is on the same frequency each time and stays on a moment after each speaker.

| Reading | How it looks |
| --- | --- |
| Good | 15 dB or more above the noise, on one frequency at several looks. |
| Weak | Seen once. |
| False | A line that never pauses. Beacons do that, and so does electronics nearby. |
| Nothing | Finding no amateur radio is normal. Many of its bands are silent for hours. |

**Confused with:**

- Sensors near 433.9 MHz: They send for a fraction of a second, at regular times.

**Next:** See in the history when the band is busy. The station never plays it.

**Would need new processing:** Telling voice, Morse and data apart.

**Where the limits come from:**

- All values: our judgement.

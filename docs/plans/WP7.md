# WP7 plan: the finder and the reception check

Back to the [README](../../README.md). Builds on [WP6](WP6.md). Asked for by the owner on
2026-12-24. Looking at everything with one press came later: [its plan](REFRESH.md).

## Outcome

Someone who does not know frequencies picks “FM radio” or “Ships”, or types a name or a
frequency. The station knows the range, the settings, what to expect and which view fits. A
reception check shows which of them this antenna really picks up, and those come first.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Where do the known types live? | One table, `internal/finder`, on top of `internal/bands` | API, page and [the document](../SIGNALS.md) come from it |
| How does a choice become a scan? | Each entry has a built-in recipe, `find-…`, that jobs and duties can name | Hardware still runs only recipes that the station owns, and jobs need nothing new |
| Are they in `GET /v1/profiles`? | No. They come with `GET /v1/finder` | That list stays what the owner configured |
| Who may run them? | Owners. Another client needs `finder` among its profiles, which stands for all of them | No existing client gains anything by an upgrade |
| Can the names clash with an owner's recipe? | `finder`, `reception-check` and `find-…` are reserved | An entry must always run what it says |
| How does an owner add an entry? | By saving a sweep recipe. The finder lists those as “Your own” | One way to define a range, not two |
| What is the reception check? | One built-in recipe, `reception-check`: 20 sweeps from 1 MHz to 6 GHz | It steps across every band in one observation, with the queue, stop and records that jobs have |
| What does “active now” mean? | Signals in the range in the newest look at it, at most 1 hour old | An older look says nothing about now |
| How far back does it look? | 7 days, and never before the antenna was changed | Evidence from another antenna does not count |
| How does the station know the antenna? | It does not. The owner says it, and it starts as the ANT500 | A HackRF cannot recognize an antenna |
| An antenna of unknown range? | Added on 2026-12-27: the range may be left out, and `kind` says how it is built. Nothing is derived from its length | The owner has a short coiled one without a known range. A guess would become wrong advice |
| Is it the same antenna? | If the name is the same. Then its results stay | Someone may learn its range later |
| Noise in a scan of the whole range? | Judged per 100 MHz, with the 8 strongest signals kept per band | One noise level for 6 GHz hides weak bands, and one strong band would use up the list |
| Signals without a decoder? | The spectrum, and a plain sentence that reading them is not available | Nothing may look as if it worked |

Built-in recipes keep the amplifier and the bias-tee off. A powered antenna stays a separate
decision about one scan.

## Sources

Checked on 2026-12-25. Allocations are from the
[FCC table](https://www.fcc.gov/sites/default/files/fcctable.pdf) of April 2024.

| Fact | Source |
| --- | --- |
| ANT500: 75 MHz to 1 GHz, 20 to 88 cm | [Great Scott Gadgets](https://greatscottgadgets.com/ant500/) |
| A HackRF gets weaker towards 1 MHz | [Great Scott Gadgets](https://greatscottgadgets.com/2015/05-15-hackrf-one-at-1-mhz) |
| NOAA-15, 18 and 19 were switched off in 2025 | [NOAA](https://ospo.noaa.gov/operations/poes/status.html) |
| Meteor-M N2-4 sends pictures at 137.1 and 137.9 MHz | [WMO](https://space.oscar.wmo.int/satellites/view/meteor_m_n2_4) |
| WWV: 2.5, 5, 10, 15, 20 and 25 MHz | [NIST](https://nist.gov/pml/time-and-frequency-division/time-distribution/radio-station-wwv) |
| TV channels | [47 CFR 73.603](https://www.law.cornell.edu/cfr/text/47/73.603) |
| Aircraft data near 136 MHz | [Signal Identification Wiki](https://sigidwiki.com/wiki/VHF_Data_Link_%28VDL2%29) |
| Balloons moved to 400.15 to 406 MHz | [ITU workshop](https://www.itu.int/en/ITU-R/study-groups/workshops/RSG7-ITU-WMO-RSM-17/Documents/Transition%20of%20US%20radiosonde%20operations_V2.pdf) |
| NEXRAD: 2700 to 3000 MHz | [NOAA](https://roc.noaa.gov/public-documents/wsr88d/NEXRAD-Technical-Information.pdf) |
| 4.0 to 4.16 GHz moves from satellites to phones by 2031 | [Davis Wright Tremaine](https://www.dwt.com/blogs/broadband-advisor/2026/07/fcc-adopts-upper-c-band-transition-order) |

How easy each one is to receive is our judgement, not a measurement. The reception check
replaces it with evidence.

## Edge cases

1. Nothing at all is received: the finder says to check the antenna, and blames nothing.
2. Short bursts: a check often misses them. “Nothing received” says so where that is likely.
3. The antenna was changed: everything is “not checked” again.
4. A strong transmitter can appear in other bands. A signal in a range is not proof of a type.
5. A caller without `finder` can read it all, and gets `403` when it tries to scan.

## Verification

```sh
task check
task ui:test
```

No radio is available here. What only the owner can check is in the [handoff](../../HANDOFF.md).

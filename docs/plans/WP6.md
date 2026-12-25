# WP6 plan: live view, listening, and knowing what a record is

Back to the [README](../../README.md). Builds on [WP3](WP3.md) and [WP4](WP4.md). Asked for
by the owner on 2026-12-24, ahead of work package 5. It was built in two parts.

## Outcome

1. **Live and listening.** One click shows the band as it is now, until Stop. A click on an
   FM or NOAA weather station plays it. Record keeps what is heard. Every record says in
   plain words what it holds, what its signals probably are, and what can be done with it.
2. **Understanding changes**. Every change between scans is either
   explained from evidence or marked as unexplained, with a guide to each band.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| What is a live session? | A commissioned job with `live: true` | Queue, grants, stop, attribution and coverage already work for jobs |
| How does it end? | `finish` keeps what was measured. `cancel`, revocation and the emergency stop discard it, as for any job | Someone who ends a session normally wants its record |
| A forgotten session? | Ends 20 s after its owner stopped watching, or after 1 h. Both are settings | One receiver: nobody may block the schedule by accident |
| Duties during a session? | They wait, run once afterwards, and report missed slots | Nothing preempts silently, in either direction |
| May agents go live? | Only with the new scope `live`, which no permission level includes | Holding the receiver is more than one bounded scan |
| How does live data travel? | `GET /v1/jobs/{id}/live`, one JSON object per line | Works with a bearer header, in a browser and in a script. Reading it starts nothing |
| Which sound? | FM broadcast and the seven NOAA weather channels, enforced where profiles are checked | Both are meant for the public. Nothing else can be turned into sound |
| Which program reads the radio? | `aetherrf-rx`, 200 lines of C on libhackrf that can only receive | `hackrf_transfer` can also transmit, so the image does not contain it |
| Where is sound kept? | In the journal, with its own age limit and size limit | One transaction, one backup, and simulated sound cannot reach a live journal |
| Raw IQ? | Never stored, never sent | It would hold everything in the band, private or not |
| What is a signal? | A peak well above the noise, found when a spectrum is stored. Older spectra are examined once at startup | Filters work on everything that was ever recorded |
| What type is it? | Looked up in one table, `internal/bands`, when asked | A better table improves old records too. UI, API and docs share it |
| How sure is a type? | `basis`: `band_plan` is likely, from frequency alone. `received` means the station recognized the signal itself. `decoded` is for later decoders | A guess must never look like a fact |
| Changing station while live? | A new session. A waiting duty may go first | Each record has one frequency, and duties catch up |

## Understanding changes

`GET /v1/observations/{id}/changes` compares a scan with what is usual, or with one other
record. `internal/changes` decides, and is pure. The page only shows what it says.

| Question | Decision | Why |
| --- | --- | --- |
| What is usual? | The middle level of up to 200 earlier scans with the same range, bins, gains and board. It takes 12 | The same rule that the charts use |
| What counts as a change? | 6 dB, or 8 dB when fewer than 4 sweeps were averaged, and outside of 8 of 10 earlier levels | One sweep alone varies by some dB |
| What explains one? | Other gains, bins or board; most signals changing together; a signal that came and went before; a band of short bursts | Each is something the station recorded or the band table says |
| What does not? | A gap in watching. It is shown beside the change | It says when a change may have begun, not why |
| Everything weaker at once? | Reported once, as unexplained, with a hint to check the antenna | The cause is on this side, but the station cannot see which |
| A burst that stays? | Unexplained, although its band has bursts | That is what is unusual about it |
| Where do the texts about bands live? | In `internal/bands`, one per type: how it looks, what to do, technical details | API, page and [BANDS.md](../BANDS.md) share them |

## Listening

`aetherrf-rx` samples at 8 MS/s, tuned 300 kHz below the station, because a HackRF has a
false signal at its center. `internal/demod` filters, demodulates and measures. It also
makes the live spectrum, 5 MHz wide around the station, and leaves out the false signal.

A station counts as heard when its carrier is at least 10 dB above the noise in its channel,
estimated from how constant the signal's strength is. The 19 kHz stereo pilot is reported
as well. Sound is 32 kHz mono, 64 KB per second.

## Files

| Path | Purpose |
| --- | --- |
| `internal/bands` | What each frequency is used for, and what may be played |
| `internal/signals` | Finds signals in a spectrum |
| `internal/changes` | Explains what changed, or marks it |
| `internal/demod` | Samples to sound and live spectrum; pure |
| `internal/live` | Hands live data to watchers and keeps recordings until a session ends |
| `internal/receiver/hackrf/listen.go`, `live.go` | Listening, and sweeping without an end |
| `tools/aetherrf-rx` | The receive-only program |
| `internal/journal/migrations/0004_listening.sql` | Recordings, signals, how a record was captured |

## Edge cases

1. The page closes, or the network drops: the session ends as unattended and is kept.
2. A watcher is too slow: it loses live data, is told how much, and slows nobody.
3. A grant expires during a session: the session finishes and is kept.
4. The radio is unplugged during a session: a fault, as always. The recording is lost.
5. Recording reaches 10 minutes in one session: it stops by itself and says so.
6. Only static at a frequency: the record says that no station was heard.
7. Samples were lost: the record says how often. Nothing is filled in.
8. An older retention setting without a limit for sound: keeps the setting, adds the default.
9. A spectrum that expired before it could be examined: “not examined”, not “no signals”.
10. No listening recipe in an older configuration: the page offers to add one.

## Not in this package

Ship, aircraft and sensor decoders, AM and shortwave, stereo, and station names from RDS.

## Verification

```sh
task check
task ui:test
```

No radio is available here. What only the owner can check is in the [handoff](../../HANDOFF.md).

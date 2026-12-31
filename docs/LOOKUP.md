# Look things up

What is this frequency? How did it behave today? What does the spectrum look like, and how did the
station arrive at a number? The station answers these from its tables and records, for programs, for
agents and for whoever writes an answer with them. No model takes part, and nothing here uses the
receiver. Built, and tested with made-up signals. The [page](UI.md) shows spectra, history and guides in
its own way and does not use these answers yet. Back to the [README](../README.md).

| Question | API | Tool for agents |
| --- | --- | --- |
| What is this frequency, and what can be done there? | `GET /v1/frequencies/{hz}` | `aetherrf_explain_frequency` |
| Which kinds of signals are there, over all bands, and which are strongest? | `GET /v1/signals` | `aetherrf_read_signals` |
| Is anything new here, or busier than usual? How old is the newest look? [More](REFRESH.md) | `GET /v1/refresh` | `aetherrf_read_refresh` |
| Which channels and stations can be watched or heard here now, who detected them, and can “25” or “98.5” be played? [More](CHANNELS.md) | `GET /v1/channels`, with `q` for one | `aetherrf_list_channels` |
| How strong was it over time? | `GET /v1/frequencies/{hz}/levels` | `aetherrf_read_history` |
| What does a spectrum look like, in short? | `GET /v1/observations/{id}/spectrum/outline` | `aetherrf_read_spectrum` |
| How does a value come about, and what is lost on the way? | `GET /v1/processing`, or [as a page](PROCESSING.md) | `aetherrf_read_processing` |

All need `observe`. `AETHERRF` is the [network address](CLIENTS.md#1-open-the-port), and `TOKEN` the secret of
a login.

## What is this frequency?

<!-- sample, prints "read_messages" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -H "$AUTH" $AETHERRF/v1/frequencies/1090000000 |
  jq '{case, summary, abilities, look: .guide.look, processing, entries: [.entries[].title]}'
```

Frequencies are in Hz. Every one gets an answer, and `case` says how much is known:

| `case` | Example | Means |
| --- | --- | --- |
| `messages` | 1090 MHz | The station can read what is sent here |
| `sound` | 98.5 MHz | It can play it |
| `levels` | 850 MHz | It knows what is normally here, and measures only how strong it is |
| `unknown` | 1450 MHz | The [band table](BANDS.md) has no entry. The station does not know what is here, and can measure it |
| `out_of_range` | 0.5 MHz | The receiver does not reach it |

- `band` is what is **normally** there in the country of `region`. It is no proof of what was received.
- `abilities` always has all three: `measure`, `read_messages` and `listen`. Each says how, with a
  recipe, or why not.
- `records` are the newest of the last 7 days that covered the frequency. `signal_here: false` means that
  nothing stood out there, and never that nothing was there.

## Which signals are strongest?

<!-- sample, prints "looked" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/signals?limit=5" |
  jq '{summary, kinds: [.kinds[] | {title, signals, frequency_hz}], messages: [.messages[].summary],
    signals: [.signals[] | {frequency_hz, title, above_noise_db, measured_at}], looked: [.looked[] | {band, at, signals}]}'
```

One record covers one band, so the newest record alone cannot answer this. The station takes **the newest look at each
frequency** in the last 24 hours, or in a window `from` … `to` of at most 7 days, and ranks what stood out there.

- `kinds` has one line for each kind, with how many stood out and the strongest of them. A few strong television channels
  can fill the list of single signals, so start here for “what is there”.
- `messages` says for aircraft, ships, and sensors with remotes who was heard when the station last listened: `heard`, `none_heard`
  or `not_listened`. Their messages are too short to stand out in most scans. `none_heard` never means that none was there.
- The order is by `above_noise_db`, the distance from the noise in the same record. `level_db` depends on the gain, so
  compare it only within one recipe.
- A signal that a newer scan of the same frequency did not find is left out. It can be back: short bursts are often missed.
  With [several radios](RECEIVERS.md), only a newer scan of the same radio does that, because one may hear what another one
  misses. What several hear is there once, and `receiver_id` names the one where it stood out most.
- `looked` names every range that was looked at. `signals: 0` means that nothing stood out **in that range**. A range that is
  not in the list is unknown and not empty.
- Lines that the receiver makes itself are left out, and so are scans whose spectrum has expired.

## How strong was it over time?

<!-- sample, prints "scans_left_out" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/frequencies/98500000/levels?points=10" |
  jq '{summary, scans, scans_left_out, latest_db, middle_db, points: [.points[] | [.from, .middle_db]], jumps, gaps}'
```

The last 24 hours, or a window `from` … `to` of at most 7 days.

- **Only scans that can be compared are used**: those with the recipe, range, bins, gains and board of the newest one in
  the window. `scans_left_out` counts the rest. To see those of another recipe, name it with `profile_id`.
- A point joins scans that lie close together, with their lowest, middle and highest level. **A time
  without a point has no scan**, and `gaps` says when the station could not look, and why.
- `usual_low_db` and `usual_high_db` enclose 8 of 10 scans. They need at least 12.
- `jumps` are steps of 10 dB or more that lasted. The [highlights](HIGHLIGHTS.md#a-level-that-jumps) say how
  many other signals jumped at the same time, and where to look first. The cause is not known.

A spectrum is deleted before its record, so an old window can have records and no levels.

## What does the spectrum look like?

<!-- sample, prints "bins_per_point" -->
```sh
OBS=$(curl -s -H "$AUTH" "$AETHERRF/v1/observations?profile_id=fm_baseline&limit=1" | jq -r '.observations[0].id')
curl -s -H "$AUTH" "$AETHERRF/v1/observations/$OBS/spectrum/outline?from_hz=98000000&to_hz=99000000&points=5" |
  jq '{bin_width_hz, bins_per_point, middle_db, points}'
```

At most 200 points, each with the lowest, middle and highest level of its bins. A narrow signal shows in
`high_db` and hardly in `middle_db`. Ask for a smaller range to see more. `null` is a hole in the data, and
nothing fills it. The whole spectrum is at `…/spectrum`.

## How does a value come about?

<!-- sample, prints "Hz" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/processing?id=spectrum_sweep" |
  jq '.processes[0].steps[] | {title, plain, loses, can_go_wrong, numbers}'
```

Without `id` it has all of them: one for each kind of recipe, and `changes` for how scans are compared. The numbers
are those of the program that is running. [The same as a page](PROCESSING.md).

## As an agent

`aetherrf_read_signals` is the first call for “what is on the air?”, and `aetherrf_explain_frequency` for any question about a frequency. Its `next_actions`
lead on to the history, the newest record and the processing.

- For a whole task, such as reading ships, start with [the scan library](LIBRARY.md).
- Give `plain` to a beginner and `technical` to an expert. The facts are the same.
- At `unknown`, say that the station does not know. What you know yourself about such a frequency is your
  knowledge and not the station's, so keep the two apart.
- “Why can't you tell me …?” is often answered by `loses` and `can_go_wrong`.
- You get no sound, no raw samples and no codes of remotes. The first cannot be read by a tool, the second are
  never stored, and the third are [never shown](SENSORS.md#what-is-never-shown).

The exact rules: [the contract](specs/CONTRACT.md#looking-things-up). Why it was built this way: [the
plan](plans/WP11.md#part-2-everything-a-model-can-look-up).

# Use the station

Everyday questions, and how to answer each in the web page, over the API or as an agent. Back
to the [README](../../README.md).

The page is described in [The web page](../UI.md). For the API, create a login once. This one
is enough for every sample on this page:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name my-program --kind standalone --level operate --profiles fm_baseline,listen,finder
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...      # the secret it printed
```

`--profiles` names the recipes that it may scan with. These are from the example configuration;
the page lists yours under Recipes. `finder` stands for all of the [finder's](../FINDER.md#allow-it).

Agents use tools with the same meaning, named here in brackets. They start at
[Connect and run an agent](AGENTS.md).

**No radio?** Run `task demo`. Its port is 8438, so set `AETHERRF=http://127.0.0.1:8438`. Create its
login on its page, under Agents: `task access:enroll` is for the real station.

Everything before [Look again, now](#look-again-now) only reads, so it never uses the radio.

## What is on this band now?

**Page:** Station. Choose the band. Click a peak to see what it probably is.

**API** (`aetherrf_read_observations`):

<!-- sample, prints "Made up by the simulated receiver" -->
```sh
curl -s "$AETHERRF/v1/observations?profile_id=fm_baseline&limit=1" -H "Authorization: Bearer $TOKEN" |
  jq '.observations[0] | {id, ended_at, mode, description, signals: [.signals[]? | {frequency_hz, title, above_noise_db}]}'
```

An empty `signals` list means that nothing stood out. No list at all means that the spectrum
expired before it was examined. [Bands](../BANDS.md) explains each type.

Looking for something in particular (`aetherrf_find_signals`), such as aircraft or weather
radio? [The finder](../FINDER.md) knows where to look, with samples for programs.

**What is strongest, over all bands?** (`aetherrf_read_signals`) One record covers one band only. This ranks the newest look
at each, and says which ranges those were:

<!-- sample, prints "looked" -->
```sh
curl -s "$AETHERRF/v1/signals?limit=5" -H "Authorization: Bearer $TOKEN" | jq '{summary, looked: [.looked[] | {band, at, signals}]}'
```

## What is worth a look?

**Page:** Records, **To review**. Then **What stands out** in the record.

**API** (`aetherrf_read_observations` has them for one record):

<!-- sample, prints "summary" -->
```sh
OBS=$(curl -s "$AETHERRF/v1/observations?limit=1" -H "Authorization: Bearer $TOKEN" | jq -r '.observations[0].id')
curl -s $AETHERRF/v1/observations/$OBS/highlights -H "Authorization: Bearer $TOKEN" | jq '{summary, highlights: [.highlights[].title]}'
```

[Highlights](../HIGHLIGHTS.md) explains the rules, and how to mark one as reviewed.

## What is this frequency, and how did it behave?

**Page:** Station. Click the frequency in the spectrum. **History** shows its level over time.

**API** (`aetherrf_explain_frequency`, `aetherrf_read_history`):

<!-- sample, prints "The station can play it" -->
```sh
HZ=98500000
curl -s $AETHERRF/v1/frequencies/$HZ -H "Authorization: Bearer $TOKEN" | jq '{case, summary, abilities}'
curl -s $AETHERRF/v1/frequencies/$HZ/levels -H "Authorization: Bearer $TOKEN" | jq '{summary, jumps, gaps}'
```

[Look things up](../LOOKUP.md) has the shape of a spectrum and how each value comes about, too.

## What does my own model say about it?

**Page:** Station, **Ask the local agent**. It answers from the records, with sources, and starts nothing.
First [set a model up](../MODELS.md) under Settings, Models. [Ask the local agent](../DISCUSS.md) says how far to
trust an answer, and has the samples for programs.

## Did anything change?

**Page:** Station, **What changed**.

**API** (`aetherrf_read_changes`):

<!-- sample, prints "scans_needed" -->
```sh
OBS=$(curl -s "$AETHERRF/v1/observations?profile_id=fm_baseline&limit=1" -H "Authorization: Bearer $TOKEN" | jq -r '.observations[0].id')
curl -s $AETHERRF/v1/observations/$OBS/changes -H "Authorization: Bearer $TOKEN" | jq .
```

A young station answers `too_few_scans`: it needs 12 scans to know what is usual. A change
with `explained: false` has no known cause. Do not make one up.

## Was anyone watching at that time?

Ask this before you say that something was not there.

**Page:** History. Colors and patterns mark the time that nobody was watching.

**API** (`aetherrf_read_coverage`):

<!-- sample, prints "state" -->
```sh
curl -s "$AETHERRF/v1/coverage?from=$(date -u -d '1 hour ago' +%FT%TZ)&to=$(date -u +%FT%TZ)" \
  -H "Authorization: Bearer $TOKEN" | jq -c '.segments[] | {state, reason, from, to}'
```

On macOS, write the two times yourself. [Coverage](../specs/CONTRACT.md#coverage) says what each
state claims.

## What was recorded earlier?

**Page:** Records. Filter by type of signal, or choose “Sound you can play”,
“Aircraft that were read”, “Ships that were read” or “Sensors and remotes that were read”.

**API:** filter the same way, or fetch many spectra at once for a waterfall:

<!-- sample, prints "bin_count" -->
```sh
curl -s "$AETHERRF/v1/observations?signal_type=fm_broadcast&limit=5" -H "Authorization: Bearer $TOKEN" |
  jq -r '.observations[] | "\(.ended_at)  \(.holds | join(","))  \(.id)"'
curl -s "$AETHERRF/v1/spectra?profile_id=fm_baseline&limit=20" -H "Authorization: Bearer $TOKEN" |
  jq '.spectra[0] | {bin_count, bin_width_hz, encoding}'
```

[Observations](../specs/CONTRACT.md#observations) explains the encoding.

## Look again, now

This uses the radio. It waits its turn and never interrupts a scan that is running.

**Page:** Station or Queue, **New observation**, then **Start scan**.

**API** (`aetherrf_estimate_scan`, `aetherrf_submit_scan`, `aetherrf_read_jobs`):

<!-- sample, prints "succeeded" -->
```sh
curl -s $AETHERRF/v1/profiles/fm_baseline/estimate -H "Authorization: Bearer $TOKEN" | jq '{duration_ms, receiver_busy, next_duty}'
JOB=$(curl -s $AETHERRF/v1/jobs -H "Authorization: Bearer $TOKEN" -H "Idempotency-Key: my-scan-1" \
  -d '{"profile_id":"fm_baseline","start_within_seconds":120}' | jq -r .id)
until curl -s $AETHERRF/v1/jobs/$JOB -H "Authorization: Bearer $TOKEN" |
  jq -e 'select(.state | IN("queued","running","stopping") | not) | {state, reason, observation_id}'; do sleep 1; done
```

Use a new `Idempotency-Key`, of 8 to 128 characters, for each scan that you want, and the same one
to repeat a request that got no answer.

| It ends as | Do |
| --- | --- |
| `succeeded` | Read the observation that `observation_id` names |
| `expired` | The receiver was busy for longer than `start_within_seconds`. Ask again with a new key |
| `failed` | Look at Station health, or [what is wrong](OPERATE.md#when-something-is-wrong), first |
| `cancelled` | Someone stopped it. `reason` says how. Do not repeat it without asking them |

**Something without a name?** On the page, Find has **Look closer, anywhere** for any range up to 200 MHz wide.
Programs and agents request the recipe `look-closer`: [samples](../FINDER.md#workflow-a-general-scan).

**Is it a good look, and what next?** `GET /v1/observations/{id}/snapshot` and the tool `aetherrf_read_snapshot` have it judged
and ranked: [the snapshot](../SNAPSHOT.md).

**Not sure how to go about it?** The [scan library](../LIBRARY.md) has the steps for many tasks, and says how long to
listen and what an empty result means (`aetherrf_read_library`).

**Would a picture help?** Ask your agent to show it: a map of aircraft and ships, or [the visual that fits the signal](../VISUALS.md).

## Listen to a broadcast

FM radio and NOAA weather radio only. For everything else the [band table](../BANDS.md) says why
not, and so does `sound` in `GET /v1/bands`.

**Page:** Press **Listen** next to a station, or open Live and pick one. **Record** keeps the sound. [Find, play and delete it](../RECORDINGS.md).

**API:** a recording of a fixed length needs only `submit`:

<!-- sample, prints "RIFF" -->
```sh
JOB=$(curl -s $AETHERRF/v1/jobs -H "Authorization: Bearer $TOKEN" -H "Idempotency-Key: my-recording-1" \
  -d '{"profile_id":"listen","start_within_seconds":60,"tune":{"frequency_hz":98500000,"seconds":5}}' | jq -r .id)
until OBS=$(curl -s $AETHERRF/v1/jobs/$JOB -H "Authorization: Bearer $TOKEN" | jq -er .observation_id); do sleep 1; done
REC=$(curl -s $AETHERRF/v1/observations/$OBS -H "Authorization: Bearer $TOKEN" | jq -r '.recordings[0].id')
curl -s $AETHERRF/v1/recordings/$REC/audio -H "Authorization: Bearer $TOKEN" -o broadcast.wav
head -c 4 broadcast.wav      # RIFF: a WAV file
```

If the scan fails, the loop does not end: check the job's `state`. For an open-ended session
see [Go live, listen and record](../CLIENTS.md#5-go-live-listen-and-record).

## Which aircraft are near?

**Page:** Find, “Aircraft positions, 1090 MHz”, **Read aircraft for 30 s**.

**API** (`aetherrf_find_signals`, `aetherrf_submit_scan`, `aetherrf_read_observations`): request the
recipe `find-aircraft-messages` as any other scan, then read `/v1/observations/{id}/aircraft`.
[Read messages](../DECODERS.md) has the complete samples. Records that already have some:

<!-- sample, prints "observations" -->
```sh
curl -s "$AETHERRF/v1/observations?holds=aircraft&limit=5" -H "Authorization: Bearer $TOKEN" |
  jq '{observations: [.observations[] | {ended_at, id, aircraft: .decoded.count}]}'
```

## Which ships are near?

The same with “Ship positions (AIS)”, **Read ships for 2 min**, `find-ship-messages` and
`/v1/observations/{id}/ships`. [Read ship messages](../SHIPS.md) has the samples.

## Where are they?

**Page:** Map. It shows the last hour from records, and **Read aircraft live** or **Read ships live**
fills it. **API:** the last position of each, without using the receiver:

<!-- sample, prints "looked" -->
```sh
curl -s "$AETHERRF/v1/positions" -H "Authorization: Bearer $TOKEN" |
  jq '{looked, positions: [.positions[] | {kind, observation_id, at: (.aircraft // .ship).position_at}]}'
```

[See aircraft and ships on a map](../MAP.md) says what an empty answer means.

## What do the sensors near me say?

**Page:** Find, one of the entries for sensors, car keys, garage doors or meters, **Read sensors and
remotes for 2 min**. **API:** `find-devices-433` and `/v1/observations/{id}/devices`.
[Read sensors and remotes](../SENSORS.md) has the samples, and says how to register a remote of your
own.

## Keep up with events

**API** (`aetherrf_read_events`): store `next_cursor`, and ask for what came after it.

<!-- sample, prints "evt_" -->
```sh
curl -s "$AETHERRF/v1/events?limit=3" -H "Authorization: Bearer $TOKEN" |
  jq '{next_cursor, events: [.events[] | {occurred_at, type}]}'
```

[Events and cursors](../specs/CONTRACT.md#events-and-cursors) says what to do when a cursor is
too old.

# Several broadcasts at once

One radio takes in a whole piece of the spectrum. Every public broadcast in that piece can play and be recorded at the same time:
FM stations that lie close together, or the programs of one television channel. Back to the [README](../README.md).

| | State |
| --- | --- |
| Broadcasts that lie close together, on the page, over the API and for agents | **Built.** Tested from made-up samples to the players. **Not yet with a radio** |
| Two television channels side by side | **Planned**, as part 2 of [the plan](plans/WP18.md) |
| Three channels, a wall of pictures, and the local agent adding broadcasts when asked | **Planned**, as part 3 |

With [several radios](RECEIVERS.md), broadcasts that lie far apart can already play at the same time, one on each radio.

## What fits

| First broadcast | What can join it |
| --- | --- |
| An FM station, with a HackRF | Other FM stations from about 3.1 MHz below to 2.5 MHz above it |
| An FM station, with an RTL-SDR | From about 1 MHz below to 0.4 MHz above it |
| A NOAA weather channel | The other weather channels. Each reads [its own warnings](WEATHER_ALERTS.md) |
| A television channel, with a HackRF | Other programs of the same channel. Encrypted ones stay closed |

- The first one decides where the radio is tuned, and it stays there until the last one ends. Nothing that plays is interrupted.
- 0.3 MHz below the first one the radio has a false signal of its own. A station there fits only if it is started first.
- All of them have the same gains.
- Each counts for the [limit](LIMITS.md) `decoders_at_once`, normally 8. Each FM station takes a fifth of a processor core on a slow
  server. Programs of one television channel share the reading of it, and each needs about half a core more for its video.
- Scheduled scans of that radio wait, and nobody can join in a way that makes one wait longer.

## On the page

1. Press **Listen** or **Watch** as usual. Below the player is **At the same time**.
2. Press one of the stations or programs there, or type a frequency in the range that it names. It appears as a small player.
3. You hear one at a time, because two at once are noise. **Hear this one** or **Make it large** lets the two change places.
4. **Stop** on a small player ends that one and keeps its record. **Stop** at the top ends the main one, and the next takes its place.

If one does not fit, the page says why, and what already plays goes on. A page plays up to four, and one that you load again finds
those that still run. Another station from **Change the station** replaces the main one. The small ones go on if they lie close enough
to it, and otherwise end and are kept.

## Over the API

There is no new kind of job. **Each broadcast is a job, a live stream and a record of its own**, and the station lets it join a radio
that receives already. New are a question that says what fits, and an ID that belongs to all that were received together.

Create a login once. It is enough for all samples here:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name hears-several --kind standalone --scopes observe,submit,live --profiles listen,watch
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...             # the secret it printed
```

**1. Ask what fits.** This never uses a radio and promises nothing, because someone else can be quicker:

<!-- sample, prints "too_far_apart" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -H "$AUTH" "$AETHERRF/v1/together?frequency_hz=98500000,97100000,107100000&profile_id=listen" \
  | jq -c '.broadcasts[] | {frequency_hz, fits, order, receiver_id, joins, reason}'
```

**2. Request one job for each that fits**, in the order of `order`. Give each a key of its own:

<!-- sample, prints "running" -->
```sh
play() { curl -s -H "$AUTH" -H "Idempotency-Key: play-$1-$(date +%s)" -H "Content-Type: application/json" $AETHERRF/v1/jobs \
  -d '{"profile_id":"listen","live":true,"start_within_seconds":'$2',"tune":{"frequency_hz":'$1'}}' | jq -r .id; }
ONE=$(play 98500000 60)
until [ "$(curl -s -H "$AUTH" $AETHERRF/v1/jobs/$ONE | jq -r .state)" = running ]; do sleep 1; done
TWO=$(play 97100000 0)       # now or not at all
sleep 1
for JOB in $ONE $TWO; do curl -s -H "$AUTH" $AETHERRF/v1/jobs/$JOB | jq -c '{id, state, reception_id}'; done
```

With `start_within_seconds: 0` a broadcast that does not fit is declined with `receiver_busy`, and nothing changes. With more it
waits in the queue until a radio is free.

**3. Follow each on its own stream**, `GET /v1/jobs/{id}/live`, as [with a single one](CLIENTS.md). Each has its own `status`, sound or
video, and end. Play the sound of one of them.

What the radio receives now, with the range in which more can join:

<!-- sample, prints "reception_id" -->
```sh
curl -s -H "$AUTH" $AETHERRF/v1/receivers | jq '.receivers[] | select(.receiving) | {id, receiving}'
```

**4. End each by itself,** and read what was kept of them, together:

<!-- sample, prints "98.5" -->
```sh
RECEPTION=$(curl -s -H "$AUTH" $AETHERRF/v1/jobs/$ONE | jq -r .reception_id)
for JOB in $TWO $ONE; do
  curl -s -o /dev/null -H "$AUTH" -X POST $AETHERRF/v1/jobs/$JOB/finish
  until curl -s -H "$AUTH" $AETHERRF/v1/jobs/$JOB | grep -q '"observation_id"'; do sleep 1; done
done
curl -s -H "$AUTH" "$AETHERRF/v1/observations?reception_id=$RECEPTION" | jq -c '.observations[] | {id, reception_id, description}'
```

Jobs of a fixed length work the same with `"seconds"` in `tune` and without `live`, and need no scope `live`.

For two programs of a television channel, name the channel twice in the question, and send two jobs with the same
`frequency_hz` and another `program`.

### Values

| Value | Meaning |
| --- | --- |
| `reception_id` | The same for all jobs and records that one radio received together. Absent if there was only one |
| `all` | Whether everything that you asked for fits |
| `broadcasts[].order` | The first on a radio decides what else fits, so request them in this order |
| `broadcasts[].receiver_id` | The radio that would take it. Name it in the job |
| `broadcasts[].joins` | The radio receives already, or will with an earlier one of the list |
| `receiving` | In `GET /v1/receivers` and the `receiver` of the status, while others can join. `jobs` lists those that you may see, and `broadcasts` counts all |
| `dropouts` | Absent if the station does not know whether samples were lost while this one ran. The program counts them from its start |

| `reason` | What to do |
| --- | --- |
| `too_far_apart` | Wait until the others have ended, or use another radio |
| `receiver_line` | Start this one first, and the others after it |
| `other_gain` | Use the recipe that the others use |
| `ends_soon` | Ask again when that reception has ended |
| `decoders_at_once` | End one, or let the owner raise the limit |
| `receiver_busy` | Send the job with time to wait |
| `not_a_broadcast` | Nothing: the station plays only [public broadcasts](BANDS.md) |
| `adapter_unavailable`, `emergency_stop` | Tell the owner |

If one fails alone, for example because its video could not be made, its job says so and the others go on. If the radio is
unplugged, all of them fail with the same reason, and the timeline has one gap.

## For agents and services such as Mycelis

| Step | [MCP tool](specs/MCP.md) |
| --- | --- |
| What runs, and where others can join | `aetherrf_get_status`: `receiving` of each radio |
| What fits | `aetherrf_check_together` with `frequencies_hz` and `profile_id` |
| Start each | `aetherrf_submit_scan` once for each, with `tune` and its own `idempotency_key` |
| What came of them | `aetherrf_read_observations` with `reception_id` |

- A grant counts each broadcast as one of its `max_jobs`.
- Two logins can share a radio in this way. Neither sees or ends the broadcasts of the other. Revoking one ends only its own.
- An older station answers `404` to `/v1/together`. Then play one at a time.
- A service that shows several should let its user hear one, and say which. Each has `available` data as before, so the
  [list of outputs](OUTPUTS.md) has no new entry, only a new revision that says this.

The [brief for a service](workflows/SERVICE_BRIEF.md) has it in short, to paste. [What a client can rely on](specs/CONTRACT.md#jobs) is
in the contract.

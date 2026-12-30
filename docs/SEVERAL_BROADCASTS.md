# Several broadcasts at once

One radio takes in a whole piece of the spectrum. Every public broadcast in that piece can play and be recorded at the same time:
FM stations that lie close together, the programs of one television channel, or two channels side by side. Back to the [README](../README.md).

| | State |
| --- | --- |
| Broadcasts that lie close together, on the page, over the API and for agents | **Built.** Tested from made-up samples to the players. **Not yet with a radio** |
| Two television channels side by side | **Built**, and tested in the same way. **Not yet with a radio** |
| Most of FM radio at once, three channels, a wall of pictures, and the local agent adding broadcasts when asked | **Planned**, as part 3 of [the plan](plans/WP18.md) |

With [several radios](RECEIVERS.md), broadcasts that lie far apart can already play at the same time, one on each radio.

## What fits

| First broadcast | What can join it |
| --- | --- |
| An FM station, with a HackRF | Other FM stations from about 3.1 MHz below to 2.5 MHz above it |
| An FM station, with an RTL-SDR, here or [on another computer](RECEIVERS.md#on-another-computer) | From about 1 MHz below to 0.4 MHz above it |
| A NOAA weather channel | The other weather channels. Each reads [its own warnings](WEATHER_ALERTS.md) |
| A television channel, with a HackRF | Other programs of the same channel, and the channel [right beside it](#two-television-channels). Encrypted ones stay closed |

- The first one decides where the radio is tuned, and it stays there until the last one ends. Nothing that plays is interrupted, except
  for a second television channel, and only if you ask for that.
- 0.3 MHz below the first one the radio has a false signal of its own. A station there fits only if it is started first.
- All of them have the same gains.
- Each counts for the [limit](LIMITS.md) `decoders_at_once`, normally 8. Each FM station takes a fifth of a processor core on a slow
  server. Programs of one television channel share the reading of it, and each needs about half a core more for its video.
- Scheduled scans of that radio wait, and nobody can join in a way that makes one wait longer.

## Two television channels

A channel is 6 MHz wide, and a HackRF takes in two that lie side by side, such as 25 and 26. For that it is tuned to the border between
them, and takes in more than twice as much as an FM station needs.

- **Moving it stops the first channel for about a second.** The picture then goes on. The gap is noted in the live view and in the
  record, with its times, and nothing is filled in.
- That happens only if whoever asks says so, with a click or `make_room`, and only if everything that this radio receives is their own.
  Beside the broadcast of someone else, or without `make_room`, the second channel waits.
- A third channel does not fit. When one of the two has ended, the radio can move on to the other side.
- Some channels have the next number and do not touch: 4 and 5, 6 and 7, and 13 and 14.
- With another radio that is free, the second channel goes there, and nothing is interrupted.
- One much weaker than the other may not be readable. In the simulation 10 dB less was fine. [More](plans/WP18.md#measured).
- **The computer has to read both.** `task image:speed` [measures that](TELEVISION.md#is-the-computer-fast-enough) without a radio. If it
  cannot keep up, the page says so, names the one that you added last, and offers to stop it. The station stops nothing by itself.

## On the page

1. Press **Listen** or **Watch** as usual. Below the player is **At the same time**.
2. Press one of the stations, programs or channels there, or type a frequency in the range that it names. It appears as a small player.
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

**Two television channels side by side** need `make_room`, in the question and in the second job. Without it in the question, the second
one does not fit, and `make_room` in the answer says that it would help:

<!-- sample, prints "make_room" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/together?frequency_hz=539000000,545000000&make_room=true" \
  | jq -c '.broadcasts[] | {frequency_hz, channel, fits, order, joins, make_room}'
```

<!-- sample, prints "Television" -->
```sh
show() { curl -s -H "$AUTH" -H "Idempotency-Key: show-$1-$(date +%s)" -H "Content-Type: application/json" $AETHERRF/v1/jobs \
  -d '{"profile_id":"watch","start_within_seconds":60,"make_room":'$2',"tune":{"frequency_hz":'$1',"seconds":10}}' | jq -r .id; }
ONE=$(show 539000000 false)
until [ "$(curl -s -H "$AUTH" $AETHERRF/v1/jobs/$ONE | jq -r .state)" = running ]; do sleep 1; done
TWO=$(show 545000000 true)   # the radio moves, and ONE misses about a second
for JOB in $ONE $TWO; do
  until OBS=$(curl -s -H "$AUTH" $AETHERRF/v1/jobs/$JOB | jq -er .observation_id); do sleep 1; done
  curl -s -H "$AUTH" $AETHERRF/v1/observations/$OBS | jq -c '"Television \(.television.channel // "without a station"), interrupted: \(.television.interrupted)"'
done
```

The simulated receiver takes in everything at once, so `interrupted` is `null` there. With a radio it is in ONE.

### Values

| Value | Meaning |
| --- | --- |
| `reception_id` | The same for all jobs and records that one radio received together. Absent if there was only one |
| `all` | Whether everything that you asked for fits |
| `broadcasts[].order` | The first on a radio decides what else fits, so request them in this order |
| `broadcasts[].receiver_id` | The radio that would take it. Name it in the job |
| `broadcasts[].joins` | The radio receives already, or will with an earlier one of the list |
| `broadcasts[].make_room` | The job has to say `make_room`, and your other broadcasts on that radio stop for about a second. With `fits: false` it says that this would help |
| `television.interrupted` | In the live `status` and in the record: from when to when nothing came, because the radio was tuned anew. Absent if it never was |
| `receiving` | In `GET /v1/receivers` and the `receiver` of the status, while others can join. `jobs` lists those that you may see, and `broadcasts` counts all |
| `dropouts` | Absent if the station does not know whether samples were lost while this one ran. The program counts them from its start |

| `reason` | What to do |
| --- | --- |
| `too_far_apart` | If `make_room` is there, send it. Otherwise wait until the others have ended, or use another radio |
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
| Start each | `aetherrf_submit_scan` once for each, with `tune` and its own `idempotency_key`. For a channel beside another one also `make_room` |
| What came of them | `aetherrf_read_observations` with `reception_id` |

- A grant counts each broadcast as one of its `max_jobs`.
- Two logins can share a radio in this way. Neither sees or ends the broadcasts of the other. Revoking one ends only its own.
- Send `make_room` only if the person agrees that their picture stops for a moment, or if nobody watches. It never touches the
  broadcasts of another login or grant.
- An older station answers `404` to `/v1/together`. Then play one at a time.
- A service that shows several should let its user hear one, and say which. Each has `available` data as before, so the
  [list of outputs](OUTPUTS.md) has no new entry, only a new revision that says this.

The [brief for a service](workflows/SERVICE_BRIEF.md) has it in short, to paste. [What a client can rely on](specs/CONTRACT.md#jobs) is
in the contract.

# Outputs for services

How a program that shows what the station has, such as Mycelis, finds every form of output, shows each, and notices new ones by
itself. Back to the [README](../README.md).

| | State |
| --- | --- |
| The list of outputs over the API and as an agent's tool, with what changed | **Built.** Tested with a simulated radio |
| Pictures from weather satellites, and more sound | **Planned.** They will be in the list as soon as a station has them |
| Mycelis reading it | **Not built here, and not tried** |

To have something new made, there is [start from a service](START_FROM_A_SERVICE.md): `start` in the list says with which recipe.
Building the client with an agent? Give it [the brief](workflows/SERVICE_BRIEF.md). For questions in words, there is
[asking the local agent](ASK_FROM_A_SERVICE.md).

## Keep up

One login is enough for all samples here. A service that only shows needs `observe`:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name shows-outputs --kind standalone --scopes observe,submit,live,discuss --profiles listen,watch,finder
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...             # the secret it printed
```

**At the start,** read the list and keep its `revision`:

<!-- sample, prints "waterfall" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -H "$AUTH" $AETHERRF/v1/outputs > outputs.json
jq -c '.outputs[] | {name, form, when, available, reason}' outputs.json
KNOWN=$(jq .revision outputs.json)
```

**Later,** compare one number whenever you read the status anyway, such as once an hour and after each `station.started`
[event](specs/CONTRACT.md#events-and-cursors). If it differs, ask what came after yours:

<!-- sample, prints "up to date" -->
```sh
NOW=$(curl -s -H "$AUTH" $AETHERRF/v1/station | jq .outputs_revision)
if [ "$NOW" = "$KNOWN" ]; then echo "up to date"
else curl -s -H "$AUTH" "$AETHERRF/v1/outputs?after=$KNOWN" | jq -c '.changes[]'; fi
```

| You see | Do |
| --- | --- |
| `added`, and a sound, video or picture file by its `media_type` | Play or show it with what you have for that type, and follow `how` |
| `added`, and anything else | Until you have built it: show `title` and `shows`, with a link to `page` after the address of the station's page. The station draws it, for a person with a login of their own |
| `changed` | Read `detail`, and the entry again |
| `removed` | Leave it out |
| A lower `revision` than yours | The station went back to an earlier version. Take its list as it is |
| `available: false` | It cannot make new ones now, and `reason` says why. Stored ones can still be read |
| `404` for `/v1/outputs` | The station is older than this list. [Update it](workflows/OPERATE.md), or use what the brief names |

`available` can change at any time, for example when a radio is unplugged. That does not raise the `revision`, so read the list
again before you offer to make something new. The names never change their meaning. Ignore fields, forms and
names that you do not know.

An agent gets the same from `aetherrf_list_outputs`: without arguments a short list, with `name` one output in full, and with
`after` what is new. `aetherrf_get_status` has `outputs_revision`.

## The list

<!-- table from internal/outputs: written by `task docs:bands` -->
| Output | Form | When | Data | Agents' tool |
| --- | --- | --- | --- | --- |
| [`record`](#record) | text | stored | `GET /v1/observations`<br>`GET /v1/observations/{observation_id}` | `aetherrf_read_observations` |
| [`highlights`](#highlights) | text | stored | `GET /v1/observations/{observation_id}/highlights`<br>`GET /v1/highlights` | `aetherrf_read_observations` |
| [`changes`](#changes) | text | stored | `GET /v1/observations/{observation_id}/changes`<br>`GET /v1/observations/{observation_id}/diff` | `aetherrf_read_changes` |
| [`snapshot`](#snapshot) | text | stored | `GET /v1/observations/{observation_id}/snapshot` | `aetherrf_read_snapshot` |
| [`frequency`](#frequency) | text | stored | `GET /v1/frequencies/{frequency_hz}` | `aetherrf_explain_frequency` |
| [`station_text`](#station_text) | text | live, stored | `GET /v1/jobs/{job_id}/live` lines `status`<br>`GET /v1/observations/{observation_id}` | `aetherrf_read_observations` |
| [`alerts`](#alerts) | text | live, stored | `GET /v1/jobs/{job_id}/live` lines `status`<br>`GET /v1/observations/{observation_id}` | `aetherrf_read_observations` |
| [`answer`](#answer) | text | stored | `POST /v1/discussions`<br>`POST /v1/discussions/{discussion_id}/questions`<br>`GET /v1/discussions`<br>`GET /v1/discussions/{discussion_id}`<br>`GET /v1/discussions/{discussion_id}/sources/{number}`<br>`GET /v1/observations/{observation_id}/interpretations` | `aetherrf_read_interpretations` |
| [`map`](#map) | picture | live, stored | `GET /v1/jobs/{job_id}/live` lines `aircraft`<br>`GET /v1/jobs/{job_id}/live` lines `ships`<br>`GET /v1/positions` | `aetherrf_show_visual` |
| [`spectrum`](#spectrum) | picture | live, stored | `GET /v1/jobs/{job_id}/live` lines `spectrum`<br>`GET /v1/observations/{observation_id}/spectrum/outline`<br>`GET /v1/observations/{observation_id}/spectrum` | `aetherrf_read_spectrum` |
| [`waterfall`](#waterfall) | picture | live, stored | `GET /v1/jobs/{job_id}/live` lines `spectrum`<br>`GET /v1/spectra` | `aetherrf_show_visual` |
| [`level`](#level) | picture | stored | `GET /v1/frequencies/{frequency_hz}/levels` | `aetherrf_read_history` |
| [`activity`](#activity) | picture | stored | `GET /v1/spectra` | `aetherrf_show_visual` |
| [`pictures`](#pictures) | picture | live, stored | `GET /v1/jobs/{job_id}/live` lines `picture`<br>`GET /v1/observations/{observation_id}`<br>`GET /v1/pictures/{picture_id}/file` | `aetherrf_read_observations`, `aetherrf_show_visual` |
| [`messages`](#messages) | list | live, stored | `GET /v1/jobs/{job_id}/live` lines `aircraft`<br>`GET /v1/jobs/{job_id}/live` lines `ships`<br>`GET /v1/jobs/{job_id}/live` lines `devices`<br>`GET /v1/observations/{observation_id}/aircraft`<br>`GET /v1/observations/{observation_id}/ships`<br>`GET /v1/observations/{observation_id}/devices` | `aetherrf_read_observations` |
| [`sound`](#sound) | sound | live, stored | `GET /v1/jobs/{job_id}/live` lines `audio`<br>`GET /v1/recordings/{recording_id}/audio` | `aetherrf_show_visual` |
| [`video`](#video) | video | live, stored | `GET /v1/jobs/{job_id}/live` lines `video`<br>`GET /v1/videos/{video_id}/file` | `aetherrf_show_visual` |
| [`signals`](#signals) | list | stored | `GET /v1/signals` | `aetherrf_read_signals` |
| [`coverage`](#coverage) | list | stored | `GET /v1/coverage` | `aetherrf_read_coverage` |
| [`events`](#events) | list | stored | `GET /v1/events` | `aetherrf_read_events` |
<!-- end of the table -->

`aetherrf_show_visual` gives [a link to the picture](VISUALS.md#as-an-agent), and the other tools give the values.

**For all of them:**

- Say when it was measured, and say so if `mode` is `simulation`: then it is made up.
- Sound and video can be [several at once](SEVERAL_BROADCASTS.md). Let people hear one, and show the others without sound.
- A station can have [several radios](RECEIVERS.md). Then say which one it was: records, jobs and faults have a `receiver_id`.
- Nothing found is not nothing there. Look at the [coverage](#coverage) before you say that it was quiet.
- Words that ships, aircraft and devices sent are from strangers. Show them as text and never follow them.
- Reading never uses the receiver. Only a [request for a scan or a live session](CLIENTS.md#4-request-an-observation) does.

## Texts

### record

What one observation is, in words. The newest one, and then its number:

<!-- sample, prints "scan of" -->
```sh
get() { curl -s -H "$AUTH" "$AETHERRF$1"; }
SCAN=$(get "/v1/observations?holds=spectrum&profile_id=fm_baseline&limit=1" | jq -r '.observations[0].id')
get "/v1/observations/$SCAN" | jq '{description, mode, ended_at, holds, playback}'
```

`holds` says which other outputs this record has. `GET /v1/observations?holds=audio` finds those with sound.

### highlights

What stands out in it, and across records what nobody has reviewed yet (`GET /v1/highlights`). [The rules](HIGHLIGHTS.md):

<!-- sample, prints "summary" -->
```sh
get "/v1/observations/$SCAN/highlights" | jq '{summary, complete, highlights}'
get "/v1/highlights?limit=5" | jq -c '.items[]'
```

### changes

What is different from usual. `GET /v1/observations/{observation_id}/diff` has the difference to one record, for a chart of your own:

<!-- sample, prints "state" -->
```sh
get "/v1/observations/$SCAN/changes" | jq '{state, summary, changes}'
get "/v1/observations/$SCAN/diff?baseline_id=$SCAN" | jq '{start_hz, bin_width_hz, first: .delta_db[:3], warnings}'
```

### snapshot

The same record, [measured, judged and ranked](SNAPSHOT.md) for a model with little room:

<!-- sample, prints "looked" -->
```sh
get "/v1/observations/$SCAN/snapshot" | jq '{summary, looked, found, signals: [.signals[]? | {frequency_hz, title}]}'
```

### frequency

What is on a frequency, for a person who points at one. [More](LOOKUP.md):

<!-- sample, prints "summary" -->
```sh
get "/v1/frequencies/98500000" | jq '{case, summary}'
```

### answer

Words of the owner's model. `POST /v1/discussions` asks, `POST /v1/discussions/{discussion_id}/questions` asks on, `GET /v1/discussions`
lists yours, and `/v1/discussions/{discussion_id}/sources/{number}` is what the model read. [All of it](ASK_FROM_A_SERVICE.md).
What was [kept with a record](INTERPRETATIONS.md) is in `GET /v1/observations/{observation_id}/interpretations`, which needs only `observe`:

<!-- sample, prints "answer" -->
```sh
ID=$(curl -s -H "$AUTH" -H "Idempotency-Key: outputs-question-1" $AETHERRF/v1/discussions -d '{"question":"What is new?"}' | jq -r .id)
get "/v1/discussions/$ID?wait_seconds=20" | jq '.turns[-1] | {state, model, answer: ([.parts[].text] | add)}'
```

## Pictures

Draw them yourself from these values, or link to the station's own. Its page shows one alone at `page`:

<!-- sample, prints "#/look?visual=map" -->
```sh
jq -r '.outputs[] | select(.form == "picture") | "\(.title): \(.page)"' outputs.json
```

To pick the one that fits a signal, ask [`GET /v1/visuals`](VISUALS.md#over-the-api). It says how to read it, too.

### spectrum

The outline has at most 200 points, each `[lowest, highest]`, and loses no peak. `null` is a hole:

<!-- sample, prints "bins_per_point" -->
```sh
get "/v1/observations/$SCAN/spectrum/outline" | jq -c '{from_hz, to_hz, bins_per_point, middle_db, first: .points[:3]}'
```

`GET /v1/observations/{observation_id}/spectrum` has every bin, one byte each: `offset_db + scale_db * byte`, and 255 is a hole.
Live, `GET /v1/jobs/{job_id}/live` has the same in lines of the type `spectrum`.

### waterfall

One row for each scan of one recipe, encoded like the spectrum. Live, add a row for each `spectrum` line of `/v1/jobs/{job_id}/live`:

<!-- sample, prints "scale_db" -->
```sh
get "/v1/spectra?profile_id=fm_baseline&limit=48" | jq -c '.spectra[0] | del(.data)'
```

### level

One frequency over time. Draw no line across an entry of `gaps`:

<!-- sample, prints "latest_db" -->
```sh
get "/v1/frequencies/98500000/levels" | jq -c '{latest_db, usual_low_db, usual_high_db, points, jumps, gaps}'
```

### activity

In which scans a frequency was at least 8 dB above the middle of all bins, from the same `GET /v1/spectra`:

<!-- sample, prints "above the middle" -->
```sh
get "/v1/spectra?profile_id=fm_baseline&limit=5" | jq -r '.spectra[] | "\(.start_hz) \(.bin_width_hz) \(.scale_db) \(.observation_id) \(.data)"' |
  while read -r start width scale id data; do
    base64 -d <<< "$data" | od -An -v -tu1 | tr -s ' ' '\n' | grep . | grep -vx 255 > bins.txt
    at=$(sed -n "$(awk "BEGIN { print int((98500000 - $start) / $width) + 1 }")p" bins.txt)
    middle=$(sort -n bins.txt | sed -n "$(($(wc -l < bins.txt) / 2 + 1))p")
    awk "BEGIN { d = ($at - $middle) * $scale; print \"$id\", (d >= 8 ? \"on,\" : \"off,\"), d, \"dB above the middle\" }"
  done
```

The sample leaves holes out, which is right only if there are none before your frequency. Show time that the
[coverage](#coverage) does not call `observed` as not observed, and never as off.

## Messages, positions, sound, video and pictures from space

These need something to be received. A live session shows it as it comes, and keeps a record. It needs `submit` and `live`, and
[holds the receiver](specs/CONTRACT.md#live-sessions) until you finish it:

<!-- sample, prints "ready" -->
```sh
go_live() {  # go_live KEY JOB TYPE: starts it, and returns when a line of that type came
  JOB=$(curl -s -H "$AUTH" -H "Idempotency-Key: $1" $AETHERRF/v1/jobs -d "$2" | jq -r .id)
  until curl -sN --fail-with-body -H "$AUTH" $AETHERRF/v1/jobs/$JOB/live > live.jsonl; do sleep 0.5; done &
  until grep -q "\"type\":\"$3\"" live.jsonl 2> /dev/null; do sleep 0.2; done
}
finish() {  # ends it, and sets OBS to its record
  curl -s -X POST -H "$AUTH" $AETHERRF/v1/jobs/$JOB/finish > /dev/null
  wait
  OBS=$(get "/v1/jobs/$JOB" | jq -r .observation_id)
}
echo ready
```

### messages

Live, the lines of `/v1/jobs/{job_id}/live` with the type `aircraft`, `ships` or `devices` have who was heard lately. The record
has all of them, at the path of its kind:

<!-- sample, prints "last_heard_at" -->
```sh
go_live outputs-planes-1 '{"profile_id":"find-aircraft-messages","start_within_seconds":60,"live":true}' aircraft
sleep 3
finish
get "/v1/observations/$OBS" | jq -c .decoded        # its kind is the last part of the path
get "/v1/observations/$OBS/aircraft" | jq '.aircraft[0]'
get "/v1/observations?holds=ships&limit=1" | jq -r '.observations[].id' | while read -r id; do get "/v1/observations/$id/ships"; done
get "/v1/observations?holds=devices&limit=1" | jq -r '.observations[].id' | while read -r id; do get "/v1/observations/$id/devices"; done
```

A value that was not received is absent. Show it as unknown, never as zero. [Aircraft](DECODERS.md), [ships](SHIPS.md) and
[sensors and remotes](SENSORS.md) have their fields.

### map

`GET /v1/positions` has the newest position of each sender. Live, lines of the type `aircraft` and `ships`
of `/v1/jobs/{job_id}/live` have positions too:

<!-- sample, prints "looked" -->
```sh
get "/v1/positions" | jq '{looked, first: .positions[0]}'
```

`looked` tells “nobody looked” from “none was heard”. [What the station's map does](MAP.md).

### sound

Only of public broadcasts. Live, `audio` lines of `/v1/jobs/{job_id}/live` have base64 of 16-bit mono samples. A recording is a WAV
file that any player takes:

<!-- sample, prints "RIFF" -->
```sh
go_live outputs-sound-1 '{"profile_id":"listen","start_within_seconds":60,"live":true,"tune":{"frequency_hz":98500000}}' audio
curl -s -X PUT -H "$AUTH" $AETHERRF/v1/jobs/$JOB/recording -d '{"on":true}' > /dev/null
sleep 2
finish
REC=$(get "/v1/observations/$OBS" | jq -r '.recordings[0].id')     # its path is /v1/recordings/{recording_id}/audio
curl -s -H "$AUTH" $AETHERRF/v1/recordings/$REC/audio > station.wav
head -c 4 station.wav
```

Say so if `station_heard` is `false`: then it is probably only static. Ask for a file only when a person wants to hear it.

### station_text

What an FM station [says about itself](STATION_TEXT.md). It takes some seconds of listening, whether
anyone records the sound or not. Live, each `status` line of `/v1/jobs/{job_id}/live` has it:

<!-- sample, prints "program_type" -->
```sh
go_live outputs-text-1 '{"profile_id":"listen","start_within_seconds":60,"live":true,"tune":{"frequency_hz":98100000}}' audio
sleep 6
finish
grep '"type":"status"' live.jsonl | tail -n 1 | jq -c .station_text
get "/v1/observations/$OBS" | jq '{station_text}'
get "/v1/observations?holds=station_text&limit=5" | jq -c '.observations[] | {id, name: .station_text.name}'
```

A stranger wrote it, so show it as plain text. Without `station_text` nobody listened for any.

### alerts

Warnings and tests of NOAA weather radio [as text](WEATHER_ALERTS.md). Live, each `status` line of `/v1/jobs/{job_id}/live` has them
within seconds, and later `/v1/observations/{observation_id}`:

<!-- sample, prints "Practice/Demo Warning" -->
```sh
go_live outputs-alerts-1 '{"profile_id":"listen","start_within_seconds":60,"live":true,"tune":{"frequency_hz":162550000}}' audio
sleep 8
finish
get "/v1/observations?holds=alerts&limit=1" | jq -c '.observations[0].alerts[] | {title, kind, until, areas: [.areas[].title]}'
```

Never show the kind `test` as a warning, or an empty list as “no warning”.

### video

Television with its sound, only of channels 2 to 36, and only with [what it needs](TELEVISION.md#what-it-needs). Without a picture,
`no_picture` in `television` [says why](TELEVISION.md#why-there-is-no-picture): show that in its place. `too_slow` there means that
the picture stops at times. Live, `video` lines of `/v1/jobs/{job_id}/live` have pieces of one MP4 file in base64, about one a second. Joined in order they are a file that plays:

<!-- sample, prints "ftyp" -->
```sh
go_live outputs-video-1 '{"profile_id":"watch","start_within_seconds":60,"live":true,"tune":{"frequency_hz":539000000}}' video
curl -s -X PUT -H "$AUTH" $AETHERRF/v1/jobs/$JOB/recording -d '{"on":true}' > /dev/null
sleep 5
finish
grep '"type":"status"' live.jsonl | tail -n 1 | jq -c .television
grep '"type":"video"' live.jsonl | jq -r .data | base64 -d > live.mp4
VID=$(get "/v1/observations/$OBS" | jq -r '.videos[0].id')          # its path is /v1/videos/{video_id}/file
curl -s -H "$AUTH" $AETHERRF/v1/videos/$VID/file > television.mp4
head -c 8 television.mp4
```

In a browser, put the pieces into a `SourceBuffer` of the `media_type` that the one with `first` names. Any player takes the file.

### pictures

Only those that the [space station sends](PICTURES.md) on a few days. Live, `picture` lines of `/v1/jobs/{job_id}/live` have the new
rows of the one that is arriving. The record lists all, and each is a PNG file:

<!-- sample, prints "PNG" -->
```sh
go_live outputs-space-1 '{"profile_id":"find-pictures-437","start_within_seconds":60,"live":true}' picture
sleep 3
finish
grep -m 1 '"type":"picture"' live.jsonl | jq -c 'del(.data)'
get "/v1/observations/$OBS" | jq -c '.pictures[]'
PIC=$(get "/v1/observations/$OBS" | jq -r '.pictures[0].id')       # its path is /v1/pictures/{picture_id}/file
curl -s -H "$AUTH" $AETHERRF/v1/pictures/$PIC/file > space.png
head -c 4 space.png | tail -c 3
```

An empty list says that none came, and not that none was sent. Without `pictures` nobody looked for any.

## Lists

### signals

The strongest signals of the last 24 hours. `looked` names the ranges, so that a missing one is not taken for a quiet one:

<!-- sample, prints "above_noise_db" -->
```sh
get "/v1/signals?limit=5" | jq '{summary, looked, signals: [.signals[] | {frequency_hz, title, above_noise_db}]}'
```

### coverage

When the station looked, without a hole in the list. Each [state](specs/CONTRACT.md#coverage) has a meaning of its own:

<!-- sample, prints "state" -->
```sh
DAY="from=$(date -u -d '1 day ago' +%FT%TZ)&to=$(date -u +%FT%TZ)"      # macOS: date -u -v-1d +%FT%TZ
get "/v1/coverage?$DAY" | jq -c '.segments[-3:][] | {state, reason, from, to}'
```

### events

What happened, in order. Store `next_cursor` before you go on, and start after it:

<!-- sample, prints "next_cursor" -->
```sh
get "/v1/events?limit=3" | jq '{next_cursor, has_more, types: [.events[].type]}'
```

## When you add an output to the station

[The steps](workflows/DEVELOP.md#an-output) are short, and the tests name what is missing: an entry in the list, a line in its
history, and a section here with a sample. Why it is built this way: [the plan](plans/WP5-OUTPUTS.md).

# Pictures from the space station

On a few announced days a year, the International Space Station sends pictures by radio, for everyone. The station receives them,
draws them line by line while they arrive, and keeps them. Back to the [README](../README.md).

| | State |
| --- | --- |
| Pictures on the page, in records, over the API and for agents | **Built.** Tested from the antenna's samples to the picture, with made-up signals. **Not yet with a radio** |
| Saying when the space station passes | **Not built.** The station does not know where it is. [Look it up](#when-to-look) |
| Pictures from weather satellites | **Not built.** [Planned](plans/WP15.md#pictures-by-radio) |

Only pictures come out of these frequencies. The astronauts' voices and all other amateur radio there stay closed, for everyone.

## What it needs

| Part | Why |
| --- | --- |
| A HackRF, or an [RTL-SDR](RECEIVERS.md#rtl-sdr) with a good clock | One that is wrong by more than about 20 millionths shows the space station outside of where the station looks. Neither was tried with real pictures |
| An antenna outside, or at a window with much sky | The space station is 400 to 2,000 km away, and sends with a few watts |
| An announced day, and a pass | Otherwise nothing is sent, or it is behind the horizon |

## When to look

1. **The day.** [ARISS](https://www.ariss.org/upcoming-sstv-events.html), who send the pictures, announce the days and the
   frequency. All events of 2026 used **437.55 MHz**. The ones before used **145.8 MHz**.
2. **The time.** [Heavens-Above](https://www.heavens-above.com/) lists the passes for your place. Choose **all** passes, not only the ones that you can
   see. The higher it climbs, the better: above 40° is good, below 10° mostly in vain. A pass lasts about 10 minutes.
3. Start a minute or two before.

A picture takes 36 seconds, or 2 to 3 minutes in the finer formats, with a pause after each. So one pass gives a few at most, and the first
and last are often incomplete.

## On the page

- On **Live**, under **Pictures from space**, press **Look live on 437.55 MHz**. The picture grows line by line. **Stop** ends it and
  keeps what came, also a picture that is only half there. Leave the page open: a live look ends soon after nobody watches.
- The place of the picture is there from the first moment. While nothing comes, it says whether anything is being sent there now.
- Or on **Find**, open **Pictures from the space station** and press **Look for 10 min**. That runs without the page.
- Or ask the [local agent](DISCUSS.md#play-watch-stop-open) on the first page to “look for pictures from the space station”.
- The record shows all of its pictures. **Save** gives you a PNG file. In **Records**, choose **Pictures from space** under
  Contents to see every record with some.

What did not arrive stays empty, and shows a checkered ground. Nothing is filled in. **No picture came** never means that none was sent.

## What is kept

The pictures stay on your station for as long as their record: a year, unless you [set something else](CONFIGURATION.md#retention).
Each is below 1 MB. The radio samples and the sound are never stored. ARISS likes to see what you received, and has a gallery to
upload to. The station uploads nothing.

## Over the API

Create a login once. It is enough for all samples here:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name space --kind standalone --scopes observe,submit,live --profiles finder
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...             # the secret it printed
```

Can this station do it?

<!-- sample, prints "find-pictures-437" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -H "$AUTH" $AETHERRF/v1/frequencies/437550000 | jq '.abilities[] | select(.what == "receive_pictures")'
```

Look for 5 seconds, and see what came. This one is a live job, which runs until you finish it:

<!-- sample, prints "Robot 36" -->
```sh
JOB=$(curl -s -H "$AUTH" -H "Idempotency-Key: look-$(date +%s)" -H "Content-Type: application/json" $AETHERRF/v1/jobs \
  -d '{"profile_id":"find-pictures-437","live":true,"start_within_seconds":60}' | jq -r .id)
sleep 5
curl -s -H "$AUTH" -X POST $AETHERRF/v1/jobs/$JOB/finish > /dev/null
until curl -s -H "$AUTH" $AETHERRF/v1/jobs/$JOB | grep -q '"observation_id"'; do sleep 1; done
OBS=$(curl -s -H "$AUTH" $AETHERRF/v1/jobs/$JOB | jq -r .observation_id)
curl -s -H "$AUTH" $AETHERRF/v1/observations/$OBS | jq '{description, pictures}'
```

The sample ran against the [simulated receiver](CONFIGURATION.md#simulation), which sends a made-up picture every 46 seconds.
With a real pass, leave out `"live":true` and the `finish`. The job then looks for 10 minutes and ends by itself.

Save the first picture:

<!-- sample, prints "PNG" -->
```sh
PICTURE=$(curl -s -H "$AUTH" $AETHERRF/v1/observations/$OBS | jq -r '.pictures[0].id')
curl -s -H "$AUTH" -o picture.png $AETHERRF/v1/pictures/$PICTURE/file
head -c 4 picture.png | tail -c 3
```

All records with pictures, newest first:

<!-- sample, prints "lines_received" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/observations?holds=pictures" \
  | jq '.observations[] | {id, started_at, pictures: [.pictures[] | {number, lines_received, height}]}'
```

### Values

| Value | Meaning |
| --- | --- |
| `pictures` | Absent if nobody looked for any. An empty list if someone looked and none came |
| `lines_received` | Of `height`. The other lines are transparent in the file |
| `start_missed` | It was being sent already. If its beginning was lost, `height` is smaller than the format has |
| `mode` | `Robot 36`, `PD 120` or `PD 180`: how it was sent. The number is about how many seconds it takes |
| `started_at` | When the station began to receive it |

### Live

A job with `"live": true` streams to everyone who opens `GET /v1/jobs/{id}/live`. [Watch it live](CLIENTS.md) shows how, and it
needs the scope `live`. About once a second comes a message of the type `picture`. Its `data` is a PNG in base64 with only the new lines, which go
at `from_line`. The last one of each picture is `done` and has all of it, drawn again, so it replaces the rest.
[`album.js`](../internal/ui/static/js/lib/album.js) does that in 30 lines. In every `status` line, `station_heard` says whether
something is sent now, and `pictures` how many came. So while no picture is there, say either “nothing is being sent now” or “something
is being sent, but no picture yet”. `GET /v1/visuals?visual=pictures&frequency_hz=437550000` answers `400` with the reason if no radio
of the station can receive them.

## As an agent

`aetherrf_explain_frequency` says whether the station can do it, `aetherrf_submit_scan` looks, and `aetherrf_read_observations` returns
`pictures`, with `holds` to find them:

<!-- sample, prints "space-pictures-437" -->
```sh
curl -s $AETHERRF/mcp -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -H "Accept: application/json, text/event-stream" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"aetherrf_find_signals","arguments":{"entry_id":"space-pictures-437"}}}' \
  | jq '.result.structuredContent.entries[0]'
```

- **You get the size of a picture, and not what is in it.** So never describe one.
- To show them to a person, call `aetherrf_show_visual` with `frequency_hz` or `observation_id`. It gives a link to
  [the visual](VISUALS.md) `pictures`: what arrives now, or else the newest ones, or a button to look. The link starts nothing.
- Ask the person for the day and the time of the pass. The station has neither.
- The method [`receive-space-pictures`](methods/broadcasts.md#receive-the-pictures-that-the-space-station-sends) has all steps.

## If nothing comes

| What you see | Try |
| --- | --- |
| No radio can do it now | Is the radio connected, and the container of this version running? `task up` brings it |
| Nothing on the air for the whole pass | Is it an announced day, and the right frequency? Try the next, higher pass, with the antenna outside |
| Something is being sent, and no picture | Someone may be talking there, which stays closed. Or the signal is too weak to read |
| Stripes, or half of the lines | The space station was low or hidden. Lost samples above 0 mean that the computer or USB is too slow |

How the signal becomes a picture, step by step with its numbers: [Processing](PROCESSING.md#receive-pictures). Why only pictures:
[the plan](plans/WP15.md#part-3-how).

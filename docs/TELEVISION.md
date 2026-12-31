# Watch television

The station turns a television channel into a picture with sound, live in the browser and as a recording that you can watch
again. It reads what American stations send in the usual digital format, ATSC 1.0. Back to the [README](../README.md).

| | State |
| --- | --- |
| Television on the page, as a recording, over the API and for agents | **Built.** On 2026-12-28 a HackRF One showed a real channel with picture and sound, for a few seconds at a time, because reading was too slow. The quicker reading since then was **not yet tried with a radio** |
| Subtitles, surround sound, a second language | **Not built.** The first sound track plays, in stereo |
| ATSC 3.0, the newer format | **Not planned.** Many of its channels are encrypted. [Why](plans/WP15.md#can-a-hackrf-receive-television) |

## What it needs

| Part | Why |
| --- | --- |
| A HackRF | A channel is 6 MHz wide. An RTL-SDR takes in less than half of that, so it can never do this |
| USB 2.0 without gaps | Television takes 24 MB a second, half as much again as listening. The record counts [lost samples](#if-there-is-no-picture) |
| A computer with four cores | Reading the channel takes more than one core all the time, and making the video about half of another. [Measure yours](#is-the-computer-fast-enough) |
| The [container](DEPLOYMENT.md) of this version | It holds FFmpeg, which makes the video. Without a container, install `ffmpeg` yourself |
| An antenna for 174 to 216 and 470 to 608 MHz, at a window | Television needs a clean signal, about 15 dB above the noise with the echoes removed. A short antenna may get only strong stations |

If something is missing, the page says what, and nothing else changes.

## On the page

1. On **Find**, open **Television, channels 14 to 36** and press **Find a channel and watch it**. The station scans the band once and
   shows the strongest channel. **See the signal live** shows only how strong each is: flat blocks, 6 MHz wide. Above them are buttons to
   watch those channels.
2. Or press **Watch** beside a channel, on Find, in a record or on the page of a frequency. On **Live**, you can also type a channel.
   The first click adds a recipe called Watch television to the station, if your login may do that.
3. The picture comes a few seconds after the station is found. **Program** changes to another one of the same channel.
4. **Record** keeps the video, up to 5 minutes in one session unless the [limit](LIMITS.md) is another one. **Stop** saves it.
   After **Stop recording**, one button ends the session, saves it and opens it. [Find, play and delete it](RECORDINGS.md)

The screen is there from the first moment. While it has no picture, it says why, and the station goes on trying. How strong the signal
is comes below it, folded up.

The player has play, pause, volume and full screen. A recording also has a timeline and **Save**, which gives you an MP4 file.
Some browsers start without sound. Then **Turn sound on** appears.

You can also [ask the local agent](DISCUSS.md#play-watch-stop-open) on the first page: “watch channel 25”.

- **The number is the one on the air**, 2 to 36. A television shows another one, such as 9.1, which the station sends along.
  The page shows that one with each program.
- **No television station arrives** means that nothing was noticed that this station can read. It can still be ATSC 3.0, or too
  weak to notice. It does not mean that there is no television.
- **Arrives, but not well enough** means that a station is there, too weak or with too many echoes. Moving the antenna can help.
- **Encrypted** programs are listed and stay closed, for everyone.
- **This computer cannot keep up** means that samples were lost, so the picture stops at times. The antenna is not the cause.
  [What helps](#is-the-computer-fast-enough)
- **Nothing is recorded yet** beside **Record** means that no picture came since you pressed it.
- **Channels that arrive here** is [a short list](CHANNELS.md) that stays current. [**Refresh**](REFRESH.md) renews it, and [any other channel](CHANNELS.md#type-any-other-channel) goes into the field above it.
- **Damaged packets** show as blocks in the picture. Move the antenna, not the gain, first.
- **Several at once.** Other programs of the same channel, and [the channel right beside it](SEVERAL_BROADCASTS.md#two-television-channels),
  can play too, small and without sound.
- While you watch, scheduled scans of that radio wait.

In **Records**, choose **Television you can watch** under Contents to see all recordings.

## What is kept

- Live, only what someone records. Nothing else is stored, and the radio samples never are.
- A recording stays on your station, for 30 days and up to 10 GB, about 6 hours, unless you [set
  something else](CONFIGURATION.md#retention). Then the video goes, and its record stays and says so.
  The owner can [delete one](RECORDINGS.md#delete-one) at any time.
- The station sends it nowhere. What you may do with a recorded program is a question of the law where you live.

## Over the API

Create a login once. It is enough for all samples here:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name watches --kind standalone --scopes observe,submit --profiles watch
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...             # the secret it printed
```

Can this station do it, at 539 MHz?

<!-- sample, prints "Television channel 25" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -H "$AUTH" $AETHERRF/v1/frequencies/539000000 | jq '.abilities[] | select(.what == "watch")'
```

Record 6 seconds of that channel, wait, and see what it carries:

<!-- sample, prints "9.1" -->
```sh
JOB=$(curl -s -H "$AUTH" -H "Idempotency-Key: tv-$(date +%s)" -H "Content-Type: application/json" $AETHERRF/v1/jobs \
  -d '{"profile_id":"watch","start_within_seconds":60,"tune":{"frequency_hz":539000000,"seconds":6}}' | jq -r .id)
until curl -s -H "$AUTH" $AETHERRF/v1/jobs/$JOB | grep -q '"observation_id"'; do sleep 1; done
OBS=$(curl -s -H "$AUTH" $AETHERRF/v1/jobs/$JOB | jq -r .observation_id)
curl -s -H "$AUTH" $AETHERRF/v1/observations/$OBS | jq '{television, videos}'
```

The sample ran against the [simulated receiver](CONFIGURATION.md#simulation), whose channels with odd numbers show a test card.
`tune.program` with a `number` from `programs` chooses another program. Without it, the first one is recorded.

Save the video:

<!-- sample, prints "ftyp" -->
```sh
VIDEO=$(curl -s -H "$AUTH" $AETHERRF/v1/observations/$OBS | jq -r '.videos[0].id')
curl -s -H "$AUTH" -o television.mp4 $AETHERRF/v1/videos/$VIDEO/file
head -c 8 television.mp4
```

All recordings, newest first:

<!-- sample, prints "MADE-UP" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/observations?holds=video" \
  | jq '.observations[] | {id, programs: [.television.programs[].name], seconds: .videos[0].seconds}'
```

### Values

| Value | Meaning |
| --- | --- |
| `television.received` | `false` means that nothing could be read, and not that there is nothing |
| `television.no_picture` | [Why nothing is shown](#why-there-is-no-picture). Absent while a program is shown, and in records from before this existed |
| `television.snr_db` | How clean the signal was, after echoes were removed. Below about 15 nothing can be read |
| `programs[].number` | For `tune.program`. `channel` is what a television shows |
| `programs[].name` | What the station calls itself. Nobody checked it |
| `too_slow` | The computer lost samples: live in the last 10 seconds, in a record at any time. Absent otherwise |
| `recording_empty` | Someone recorded, and no picture came meanwhile. Absent otherwise |
| `packets_damaged` | Of `packets`. Each can be a flaw in the picture |
| `videos[].state` | `expired` once [retention](CONFIGURATION.md#retention) removed the video. The file then answers `410 video_expired`. `deleted` once an owner [deleted](RECORDINGS.md#delete-one) it |

### Why there is no picture

`no_picture` is in the `television` of a record, of each live `status` line, and of `aetherrf_read_observations`. So a service such as
Mycelis can say the same as the page, where it would show the picture:

| `no_picture` | What to say | What may help |
| --- | --- | --- |
| `no_station` | Nothing arrives that can be read. Never “there is no television” | Another channel, or the antenna at a window |
| `not_readable` | A station is there, too weak or with too many echoes | Moving the antenna a little at a time |
| `not_yet` | It is found, and the picture is about to start | Waiting some seconds |
| `all_encrypted` | Every program is closed | Another channel. There is no way around it |
| `not_shown` | The program in `tune.program` is encrypted or not there | Another `number` from `programs` |

Channel 14 is empty in simulation:

<!-- sample, prints "no_station" -->
```sh
JOB=$(curl -s -H "$AUTH" -H "Idempotency-Key: empty-$(date +%s)" -H "Content-Type: application/json" $AETHERRF/v1/jobs \
  -d '{"profile_id":"watch","start_within_seconds":60,"tune":{"frequency_hz":473000000,"seconds":5}}' | jq -r .id)
until curl -s -H "$AUTH" $AETHERRF/v1/jobs/$JOB | grep -q '"observation_id"'; do sleep 1; done
curl -s -H "$AUTH" $AETHERRF/v1/observations/$(curl -s -H "$AUTH" $AETHERRF/v1/jobs/$JOB | jq -r .observation_id) | jq .television
```

A new value may come later. Then say that there is no picture, and show `description` of the record.

### Live

A job with `"live": true` streams to everyone who opens `GET /v1/jobs/{id}/live`. [Watch it live](CLIENTS.md) shows how, and it
needs the scope `live`. Television adds messages of the type `video`: `data` is a piece of an MP4 file in base64, about
one a second. The one with `first` starts the file and has its `media_type`. Whoever joins later gets it first. In a
browser, put the pieces into a `SourceBuffer` of that type, as
[`tube.js`](../internal/ui/static/js/lib/tube.js) does. `television` is in every `status` line.

## As an agent

`aetherrf_explain_frequency` says whether the station can do it, `aetherrf_submit_scan` records with `tune`, and
`aetherrf_read_observations` returns `television` and `videos`, with `holds` to find them:

<!-- sample, prints "9.2" -->
```sh
curl -s $AETHERRF/mcp -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -H "Accept: application/json, text/event-stream" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"aetherrf_read_observations","arguments":{"holds":"video","limit":1}}}' \
  | jq '.result.structuredContent.observations[0].television'
```

- **You get the names, and never the picture or the sound.** So never describe what was shown.
- To show it to a person, call `aetherrf_show_visual` with `frequency_hz` or `observation_id`. It gives a link to
  [the visual](VISUALS.md) `video`: what is live, or else the newest recording, or a button to watch. The link starts nothing.
- The method [`watch-television`](methods/broadcasts.md#receive-a-television-channel-for-a-person-to-watch) has all steps.

## If there is no picture

| What you see | Try |
| --- | --- |
| No radio can do it now | Is the HackRF connected? `task image:check` says whether the container has `ffmpeg` |
| No station arrives on any channel | Look at the band on **Find**. If no blocks show, it is the antenna or its place |
| Blocks show, but no picture | Turn or move the antenna, away from walls and electronics. Then try **LNA** and **VGA** gain lower and higher |
| Only some channels fail, next to strong ones | A channel right beside may be up to about 100 times (20 dB) stronger. Beyond that turn the antenna, or lower the gain |
| Picture with blocks, or it stops | See the damaged packets on the page. If lost samples are above 0, the computer is too slow or USB is |

## Is the computer fast enough?

This measures it with a made-up channel, without a radio, and the station can go on meanwhile. It takes about a minute:

```sh
task image:speed
```

```
Reading a made-up television channel with 4 processors. This takes about a minute.
A clear signal                   0.17 s for each second of television
A weak signal                    0.26 s for each second of television
Two channels at once, both weak  0.43 s for each second of television
This computer reads television with room to spare, also two channels at once.
Making a picture comes on top of that, on other processors: about 0.6 of one for each.
```

This was a server with 2.3 GHz. A processor without AVX2 and FMA, such as a PC from before 2013 or a Raspberry Pi, takes about [twice as long](plans/SPEED.md). Above 1 s the picture cannot go on. If it is close to that, close other programs that are busy, or watch
one at a time. Up to 4 seconds of delay are made up for. After that the station leaves out about 2 seconds in one piece and goes on.

How a channel becomes a picture, step by step with its numbers: [Processing](PROCESSING.md#watch-television). Why it is built
this way: [the plan](plans/WP15.md).

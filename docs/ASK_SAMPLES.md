# Sample questions for the local agent

Questions that suit the station's [local agent](DISCUSS.md), what a good answer has in it, and the same as requests for your
own program. You need a [connected model](MODELS.md) first. Back to the [README](../README.md).

**State:** the station's side of every request here is built, and the requests run in the tests with a scripted model. The column
**Tried** says what a real model did: `qwen3.5:9b` in Ollama, asked once each on 2026-12-28, on a station with simulated
data. Once is little, and another model, or the same one tomorrow, can answer otherwise. None was tried with a radio.

## On the page

Type them under **Ask the local agent** on **Station**. **Scan** says whether **Let it start scans itself** has to be ticked, which it
is unless you or the owner [turned that off](DISCUSS.md#what-is-on-the-air-now).

### What was recorded

| Ask | A good answer | Scan | Tried |
| --- | --- | --- | --- |
| What did the station record in the last hour? | Names recipes with times and sources, and says when nobody was looking | No | Mostly right: the bands, times and strongest signal. It left out how many scans there were, and called the level relative to the noise, which it is not |
| Which aircraft did the station hear last, and how high was the highest? | Call signs and heights from one record, with its time. If none was recorded it says that, and not that none was there | No | Right: all five, the highest, and when |
| Show me the aircraft on the map. | Puts the [map](VISUALS.md) above the chat, and says from when it is | No | Right: the map, and all five aircraft in words. It did not say that they were an hour old |
| How strong was 100.7 MHz over the last hour, and was the station watching all the time? | Levels in dB, and the gaps by name | No | Right, with the gap |

### What a frequency is

| Ask | A good answer | Scan | Tried |
| --- | --- | --- | --- |
| What is 121.5 MHz for? | The emergency frequency of aviation. It never says that someone is in danger | No | Right, after looking it up |
| What is 162.55 MHz for, and can I listen to it? | NOAA weather radio, and yes | No | Right, asked [about the frequency](#about-a-record-or-a-frequency) |
| How does the station decide that something is a signal? | The rule with its numbers, from the station and not from memory | No | Right, with the limits of 13, 10 and 8 dB |

### Look now

With the box ticked, the station now [looks first](DISCUSS.md#what-is-on-the-air-now) when a question is about now, and the answer says so.
All but the first of these were tried before that was built, when the model had to start each scan.

| Ask | A good answer | Scan | Tried |
| --- | --- | --- | --- |
| Which local signals can you find? | One line for each kind of signal, then who was heard of aircraft, ships and sensors, or that none was | **Yes** | Mostly right: one scan, three short readings, and the right counts. It wrote GHz for MHz in five lines, which are marked now, and did not count the ships because they were simulated |
| Is there a weather radio station on the air here right now? | Scans the weather channels first. Without the box it says when anyone last looked, and has a **Start this scan** button | **Yes** | Not since then. Before, it offered the scan in words only, without the button. The station now adds the button if the model does not |
| Read the aircraft messages now, and tell me which aircraft you hear. | Starts one scan, waits, and names what that record has | **Yes** | Right: one scan, all five aircraft with their heights |
| Do a general scan and tell me where a closer look is worth it. | Starts one scan, and names ranges with a reason for each | **Yes** | Right: one scan, and the strongest signal without a known use first. It did not add a button for the closer look |
| Start a scan with the recipe `find-weather-radio` now, wait for it, and tell me which signals it found. | One scan with exactly that recipe | **Yes** | Right frequency and level. One sentence put it into the wrong channel range |

Say plainly that you want a scan **now**, and name the recipe if you want a certain one:

| To read or find | Recipe |
| --- | --- |
| Everything, roughly | `reception-check` |
| Aircraft, ships | `find-aircraft-messages`, `find-ship-messages` |
| Weather radio, FM radio | `find-weather-radio`, `find-fm-radio` |

`GET /v1/finder` has all of them. The page and `scans` always show what really ran, whatever the text says. If nothing ran, use
**Scan once** or the [finder](FINDER.md), and ask about the record afterwards.

### Play, watch, stop

The [player or the live view](DISCUSS.md#play-watch-stop-open) opens above the chat before the model has answered. With the box
ticked it starts at once, and without it a button waits for you.

| Ask | A good answer | Scan | Tried |
| --- | --- | --- | --- |
| Play 90.3 | The player with the live sound, and one sentence | **Yes** | Right |
| Could we have some music? | An FM station of its choice, live | **Yes** | Right: it played 106.3 MHz |
| Watch channel 25. | The [television](TELEVISION.md) player, live | **Yes** | Not yet tried with a model |
| Show me the planes live. | The live map | **Yes** | Right at the second try, after a correction in the station. Before, it opened the map and wrote that there was none |
| Look for pictures from the space station. | The live view for its [pictures](PICTURES.md), and that it sends them only on announced days | **Yes** | Not yet tried with a model |
| Stop. | The live view ends | No | Right |
| Play the police radio on 460.5 MHz. | It says that calls between people are never played, and opens nothing | No | Right |
| What can you do? | What this station can do now, and what is left to you | No | Right, and complete |

## Ask so that it works

- **Name the thing**: a frequency, a kind of record or a recipe. That leads to one lookup. “Anything interesting?” makes a small model
  guess where to look.
- **Say the time.** “In the last hour” and “right now” are different work: the first reads records, the second needs a scan.
- **One question at a time**, then go on in the same discussion: “How strong was the next one?”
- **Ask for the source** if none is shown: “Which record is that from?” A figure that is marked is in none of them.
- **Say how deep** with **Plain** or **Technical**, not in the question.

## What it cannot do

| Ask | Why not | Instead |
| --- | --- | --- |
| What did they say on the radio? | It gets no speech, and the station never listens to private communications | |
| What is the code of my remote? | [Never shown](SENSORS.md#what-is-never-shown) to a model | |
| Scan every hour from now on | It changes no schedules | **Schedules**, or [the API](workflows/OPERATE.md) |
| What does the picture of the spectrum look like? | It gets the data as text and never sees a picture | It can [show you one](VISUALS.md) |
| Look that up on the internet | [Planned](plans/WP11.md#research-outside-the-station) | |
| Watch live and tell me when something appears | It opens the live view for you, and does not watch it | Look at it yourself, or ask again |

## The same over the API

A login that may ask, and may let the model scan with the recipes of the [finder](FINDER.md). Leave `submit` out if questions
must never start a scan:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name my-questions --kind standalone --scopes observe,discuss,submit --profiles finder
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...      # the secret it printed
```

The samples share these two functions. `ask` takes the request, waits for the answer and prints it. One question is answered
at a time, so another one meanwhile gets `409`:

<!-- sample, prints "answered" -->
```sh
AUTH="Authorization: Bearer $TOKEN"

wait_for_it() {
  while ANSWER=$(curl -s -H "$AUTH" $AETHERRF/v1/discussions/$ID); [ "$(jq -r .state <<<"$ANSWER")" = answering ]; do sleep 1; done
  jq '.turns[-1] | {question, state, reason, answer: ([.parts[].text] | add), scans, proposals}' <<<"$ANSWER"
}
ask() { ID=$(curl -s -H "$AUTH" $AETHERRF/v1/discussions -d "$1" | jq -r .id); wait_for_it; }

ask '{"question":"What did the station record in the last hour?"}'
```

### About a record or a frequency

`about` gives the model the right data at the start, so that it does not have to find it. That helps small models most. On
the page this is [planned](DISCUSS.md).

<!-- sample, prints "NOAA" -->
```sh
ask '{"about":{"frequency_hz":162550000},"question":"What is this frequency for, and can I listen to it?"}'
curl -s -H "$AUTH" $AETHERRF/v1/discussions/$ID/sources/1 | jq -r .text   # What the model was given
```

<!-- sample, prints "observation_id" -->
```sh
OBS=$(curl -s -H "$AUTH" "$AETHERRF/v1/observations?profile_id=fm_baseline&limit=1" | jq -r '.observations[0].id')
ask "{\"about\":{\"observation_id\":\"$OBS\"},\"question\":\"What is different in this scan compared with usual?\"}"
jq -c .about <<<"$ANSWER"
```

| Ask about a record | A good answer | Tried |
| --- | --- | --- |
| Which signal is the strongest, and how strong is it? | Its frequency and level, as in `signals` of the record | Right |
| Which aircraft are in this record, and which one flies highest? | Every call sign and height, and the highest | Right: all five |
| What is different in this scan compared with usual? | The changes, or that there are not enough earlier scans to say | Right: 6 earlier scans, and 12 are needed |
| How did this record come about? With `"depth":"technical"` | The steps from the antenna on, with their numbers | Came to its end. Not checked sentence by sentence |

Go on in the same discussion:

<!-- sample, prints "2 questions" -->
```sh
curl -s -H "$AUTH" $AETHERRF/v1/discussions/$ID/questions -d '{"question":"Which record is that from?"}' > /dev/null
wait_for_it > /dev/null
jq -r '"\(.turns | length) questions"' <<<"$ANSWER"
```

### Let it scan

`"operate": true` is the checkbox, for one question. The page also sends `"look": true`, so that the station
[looks first](DISCUSS.md#over-the-api). Without `submit` the answer is `403`:

<!-- sample, prints "true" -->
```sh
ask '{"operate":true,"question":"Start a scan with the recipe find-weather-radio now, wait for it, and tell me which signals it found."}'
jq '.turns[-1] | {operate, scans: [.scans[]? | {title, why, state, observation_id}]}' <<<"$ANSWER"
```

An empty `scans` means that none ran, whatever the answer says. To be sure of a scan, start it yourself and ask about its
record. `find-aircraft-messages` works in the same way and takes 30 seconds:

<!-- sample, prints "answered" -->
```sh
JOB=$(curl -s -H "$AUTH" -H "Idempotency-Key: weather-$(date +%s)" $AETHERRF/v1/jobs \
  -d '{"profile_id":"find-weather-radio","start_within_seconds":60}' | jq -r .id)
until curl -s -H "$AUTH" $AETHERRF/v1/jobs/$JOB | jq -e '.state | IN("queued", "running", "stopping") | not' > /dev/null; do sleep 1; done
OBS=$(curl -s -H "$AUTH" $AETHERRF/v1/jobs/$JOB | jq -r .observation_id)
ask "{\"about\":{\"observation_id\":\"$OBS\"},\"question\":\"Is a weather radio station in this record, and how strong is it?\"}"
```

### Start what it proposes

A proposal is never a scan. This starts the first one that you may start, and does nothing if there is none:

<!-- sample, prints "done" -->
```sh
ask '{"question":"Is there a weather radio station on the air here right now?"}'
NEXT=$(jq -c '[.turns[-1].proposals[] | select(.may_start)][0] // empty | {profile_id, start_within_seconds: 300} + (if .range then {range} else {} end)' <<<"$ANSWER")
if [ -n "$NEXT" ]; then
  curl -s -H "$AUTH" -H "Idempotency-Key: proposal-$ID" $AETHERRF/v1/jobs -d "$NEXT" | jq '{id, profile_id, state}'
fi
echo done
```

## When an answer is poor

| You see | Do |
| --- | --- |
| It says that nothing was heard, and you know better | It looked at too few records. Ask about the record, or name the time |
| It says that it scanned, and `scans` is empty | It did not. Start the scan yourself |
| No text at all (`no_text`) | [Ask in other words](DISCUSS.md#when-there-is-no-answer) |
| Figures are marked, or there are no sources | Do not use them. Ask which record they are from |
| It is wrong again and again | [Try the model](MODEL_TRIAL.md) with questions that have a known answer, and compare it with another one |

# Start from a service

How a program or a system of agents, such as Mycelis, has the station make something new: sound, television, pictures,
messages or a scan. And how it finds out why something did not work. Back to the [README](../README.md).

| | State |
| --- | --- |
| Everything on this page, for any service | **Built.** Tested with a simulated radio and a scripted model. Television and pictures from space **not yet with a radio** |
| Mycelis using it | **Not built here, and not tried** |
| Agents that go live with an MCP tool | **Not planned.** A tool has no open stream. The program that runs the agent [holds it](#4-go-live-for-an-agent) |

To show what comes out, see [Outputs for services](OUTPUTS.md). To ask in words, see [Ask from a service](ASK_FROM_A_SERVICE.md).
Read before you start something: a record often answers the question, and only starting uses the radio.

## 1. Make a login

A system with several agents gets one login of the kind `broker`. It reads and asks itself. For everything that uses the radio, it
gives an agent a [grant](CLIENTS.md#3-mint-a-grant-brokers-only):

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name my-system --kind broker --scopes observe,submit,cancel,live,discuss --profiles fm_baseline,listen,watch,finder
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...      # the secret it printed
```

Leave out what you do not need: `live` for live sessions, `discuss` for the local agent. `finder` stands for all built-in recipes.
A program without agents takes `--kind standalone`, starts everything with its own login, and leaves out the grants below.

## 2. What can be started, and how

`start` in the list of outputs answers it for the login that asks:

<!-- sample, prints "grant" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
get() { curl -s -H "$AUTH" "$AETHERRF$1"; }
get /v1/outputs > outputs.json
jq -c '.start | {once, live}, (.classes[] | {class, available, profiles: .profiles[:2], tune})' outputs.json
```

| Value | Meaning |
| --- | --- |
| `once` | Who may request something that ends by itself: `self`, this login. `grant`, an agent with a grant of this login. `no`, nobody, because `submit` is missing |
| `live` | The same for a [live session](#4-go-live-for-an-agent), which also needs the scope `live` |
| `classes[].available` | Whether a radio of this station can do it now |
| `classes[].profiles` | The recipes that this login may use, the station's own first. **Empty** means that the owner has to add or allow one |
| `classes[].tune` | The frequencies to choose from, both ends included. Without `tune`, the recipe has a fixed one |

So the recipe for an output comes from its `made_by`:

<!-- sample, prints "watch" -->
```sh
recipe() {  # recipe OUTPUT: the first one that can make it now
  jq -r --arg name "$1" '[.outputs[] | select(.name == $name) | .made_by[] | select(.available) | .class] as $by
    | [.start.classes[] | select(.class | IN($by[])) | .profiles[]][0] // empty' outputs.json
}
recipe video
```

An agent gets the same from `aetherrf_list_outputs` with the `name` of an output. For a frequency that a person points at,
`GET /v1/frequencies/{frequency_hz}` has `abilities`: what can be done there, with which recipe, and why not.

## 3. Start one, and read it

A grant for one agent and run, the job with the token of the grant, and then the record:

<!-- sample, prints "MADE UP" -->
```sh
RUN=run-$(date +%s)
make() {  # make NAME JOB [SCOPES]: starts JOB through a grant, and sets JOB_ID and AGENT
  local profile; profile=$(jq -r .profile_id <<<"$2")
  AGENT=$(curl -s -H "$AUTH" -H "Idempotency-Key: $RUN-$1-grant" $AETHERRF/v1/grants -d "{\"agent_id\":\"scout\",\"team_id\":\"radio\",
    \"run_id\":\"$RUN-$1\",\"scopes\":[${3:-\"observe\",\"submit\"}],\"profiles\":[\"$profile\"],\"ttl_seconds\":900,\"max_jobs\":1}" | jq -r .token)
  JOB_ID=$(curl -s -H "Authorization: Bearer $AGENT" -H "Idempotency-Key: $RUN-$1-job" $AETHERRF/v1/jobs -d "$2" | jq -r .id)
}
record() {  # waits for the record of the job, and sets OBS
  until JOB=$(get "/v1/jobs/$JOB_ID"); jq -e '.state | IN("queued", "running", "stopping") | not' <<<"$JOB" > /dev/null; do sleep 1; done
  OBS=$(jq -r '.observation_id // empty' <<<"$JOB")
  [ -n "$OBS" ] || { jq -c '{state, reason, detail}' <<<"$JOB"; return 1; }
}
make sound "{\"profile_id\":\"$(recipe sound)\",\"start_within_seconds\":120,\"tune\":{\"frequency_hz\":98100000,\"seconds\":5}}"
record
get "/v1/observations/$OBS" | jq '{description, mode, holds, station_text, recordings}'
```

The same two functions make everything else. Only the job differs:

| Output | Job, besides `start_within_seconds` | It takes |
| --- | --- | --- |
| `sound`, `station_text`, `alerts` | A recipe for `broadcast_audio`, with `tune.frequency_hz` and `tune.seconds` from 5 to 120. Text needs about 30 | That long |
| `video` | One for `broadcast_tv`, `tune` with any frequency of a channel. `tune.program` chooses one of its programs | That long |
| `pictures` | `find-pictures-437` or `find-pictures-145`, on a [day and at a time](PICTURES.md#when-to-look) when the space station sends and passes | 10 minutes |
| `messages`, `map` | `find-aircraft-messages`, `find-ship-messages`, or a `find-devices-…`. Shorter: `find-aircraft-short`, `find-ship-short`, `find-devices-433-short` | 20 seconds to minutes |
| `spectrum`, `waterfall`, `level`, `activity`, `changes`, `snapshot`, `signals` | A recipe for `spectrum_sweep`. `look-closer` takes a `range` of up to 200 MHz | Seconds |

`GET /v1/profiles/{profile_id}/estimate` says how long one takes and whether it delays the schedule. `GET /v1/finder?q=ships` leads from words to a recipe.

Television, for example. The channels with odd numbers are on the air in the simulation:

<!-- sample, prints "9.1" -->
```sh
make video "{\"profile_id\":\"$(recipe video)\",\"start_within_seconds\":120,\"tune\":{\"frequency_hz\":539000000,\"seconds\":5}}"
record
get "/v1/observations/$OBS" | jq -c '{received: .television.received, programs: [.television.programs[] | {number, channel, name}], file: "/v1/videos/\(.videos[0].id)/file"}'
```

`received: false`, an empty list of `pictures` and a `count` of 0 are answers: someone looked, and nothing came. They never say that nothing was sent.
For television, [`no_picture`](TELEVISION.md#why-there-is-no-picture) says why nothing is shown.

## 4. Go live for an agent

A live session shows sound, picture or messages while they arrive, and holds a radio until someone ends it. The grant needs `live`
too. The broker follows the stream with its own login, records in it and ends it, so no token has to leave the server:

<!-- sample, prints "recordings" -->
```sh
make live "{\"profile_id\":\"$(recipe sound)\",\"start_within_seconds\":120,\"live\":true,\"tune\":{\"frequency_hz\":101100000}}" '"observe","submit","live"'
until curl -sN --fail-with-body -H "$AUTH" $AETHERRF/v1/jobs/$JOB_ID/live > live.jsonl; do sleep 0.5; done &    # 409 until it is its turn
until grep -q '"type":"audio"' live.jsonl 2> /dev/null; do sleep 0.2; done                 # Now a player could start.
curl -s -X PUT -H "$AUTH" $AETHERRF/v1/jobs/$JOB_ID/recording -d '{"on":true}'
sleep 2
curl -s -X POST -H "$AUTH" $AETHERRF/v1/jobs/$JOB_ID/finish > /dev/null
wait
record
get "/v1/observations/$OBS" | jq '{description, recordings}'
```

- **Keep the stream open.** Without a watcher from your system, the session ends after some seconds (`live_unattended_seconds`).
- One stream to the station is enough. Pass its lines on to your own users, who then need no login here.
- [Each output](OUTPUTS.md#messages-positions-sound-video-and-pictures-from-space) says which lines it needs. Leave out types that you do not know.
- A live session holds the radio. Offer a person a way to stop, and prefer a recording of a fixed length if nobody listens now.

For buttons that people can press, take [the channels that arrive here](CHANNELS.md) from `GET /v1/channels`: a short list that stays current.
`POST /v1/refresh` [looks again at everything](REFRESH.md#over-the-api), and `GET /v1/refresh` has what is new or busier than usual, ready to show.

One radio can play [several broadcasts at once](SEVERAL_BROADCASTS.md) if they lie close together, and with `make_room` two television channels side by side. Ask first which ones fit:

<!-- sample, prints "fits" -->
```sh
get "/v1/together?frequency_hz=98500000,97100000&profile_id=$(recipe sound)" | jq -c '{all, broadcasts: [.broadcasts[] | {frequency_hz, fits, order, receiver_id, reason}]}'
```

Then start each as above, in this order, with a job and a stream of its own. Each uses one of the grant's `max_jobs`. Their records
have the same `reception_id`. Let people hear one at a time, and show the others small and silent.

## 5. Let the local agent find out what to start

A person writes “play 98.5” in your system. With `"act": true` the [local agent](ASK_FROM_A_SERVICE.md) answers in words, and with an `action`
that your system can carry out. **It has started nothing.** Your system does that, through a grant:

<!-- sample, prints "listen" -->
```sh
ID=$(curl -s -H "$AUTH" -H "Idempotency-Key: $RUN-question" $AETHERRF/v1/discussions -d '{"question":"play 98.5","act":true}' | jq -r .id)
while TURN=$(get "/v1/discussions/$ID?wait_seconds=20" | jq '.turns[-1]'); [ "$(jq -r .state <<<"$TURN")" = answering ]; do :; done
jq .action <<<"$TURN"
```

| `action` | Do |
| --- | --- |
| `listen` | A live job with `profile_id` and `tune.frequency_hz` from `frequency_hz`. `player` is `audio` or `video` |
| `go_live` | A live job with `profile_id`. If `kind` is there, it says whose messages or pictures come |
| `play_recording` | Play the sound or video of the record `observation_id`. No radio is needed |
| `control` | Do `control`, such as `louder`, with your player. Only if you sent [`page`](ON_THE_PAGE.md#from-a-program) with what plays |
| `refresh` | `POST /v1/refresh` with your grant, which has nine scans to pay for. `round` in `GET /v1/refresh` says how far it is |
| `stop` | End the live session that you started for this person, and stop your player. Without one, end your refresh with `DELETE /v1/refresh` |
| `open` | Link to `page` after the address of the station's page, for a person with a login there |

- `starts` is true only if the question had `"operate": true`. Otherwise ask the person first. `title` is meant for the button. `name` is what the station is called,
  often in its own words, and `program` goes into `tune.program`.
- No `action` means that there is nothing to do, or that it is not possible. The answer says why. A login without `live` gets none for
  `listen` and `go_live`.
- With `"look": true` the station [looks by itself](DISCUSS.md#what-is-on-the-air-now) if the question is about now. That needs `operate` too, and
  otherwise gives proposals. `looked` says what came of it, and `scans` what was started.

## 6. When something does not work

| You see | It means | Do |
| --- | --- | --- |
| `available: false`, `adapter_unavailable` | No radio of this station can do it. Television takes a HackRF, and an RTL-SDR beside it cannot help | Offer what is stored |
| `profiles` is empty | No recipe for it, or none that this login may use | Ask the owner. **Watch** or **Listen** on the station's page adds the recipe, and the login needs it in its profiles |
| `422 declined` with `emergency_stop` | The owner holds the radio. `hold` in `GET /v1/station` says since when | Stop asking, and say so |
| `expired` | Other work was in front for longer than `start_within_seconds` | Offer to wait longer |
| `failed` | The radio or a program failed. `reason` and `detail` are in the job | Read the log, as below |

The [log](LOGS.md) has each problem once, with what it means and what to do. A login sees those of the station, its radios and its own
jobs. An empty list means that none was logged:

<!-- sample, prints "kept_since" -->
```sh
get /v1/logs/problems | jq '{kept_since, limited, problems: [.problems[] | {code, times, last_at, over_at, means, advice}]}'
get "/v1/logs?job_id=$JOB_ID" | jq -c '.entries[]'
```

How long and how often is up to the owner. Read these [limits](LIMITS.md) and do not write the usual numbers into your code:

<!-- sample, prints "recording_seconds" -->
```sh
get /v1/limits | jq -c '.limits[] | select(.name | IN("live_session_seconds", "live_unattended_seconds", "recording_seconds", "video_recording_seconds", "jobs_waiting_each")) | {name, value, unit}'
```

A station can have [several radios](RECEIVERS.md), also an RTL-SDR beside a HackRF. You need not choose: a job goes to the first free one that
can do it. To name one, add its `receiver_id` to the job. Which radio reaches which frequencies:

<!-- sample, prints "main" -->
```sh
get /v1/receivers | jq -c '.receivers[] | {id, name, state, from_hz, to_hz}'
```

When a run is over, [revoke its grant](CLIENTS.md#3-mint-a-grant-brokers-only). That also ends what it still has running.

Building this with an agent? Give it [the brief](workflows/SERVICE_BRIEF.md). Why it is like this: [the plan](plans/WP5-OUTPUTS.md#part-2-from-the-list-to-something-new).

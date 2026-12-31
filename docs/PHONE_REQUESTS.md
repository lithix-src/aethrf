# What a phone does for you

Ask your own phone to look again, to show something or to ask you, and find it when it is lost. For owners, and from [there](#what-an-app-has-to-do) on for authors of apps.
Back to [your devices](DEVICES.md) and the [README](../README.md).

| Part | State |
| --- | --- |
| The station's side, over the API | **Built.** Tested with made-up phones |
| An app that answers | Not yet. The Android app needs a new version, and until then nothing can be asked of a phone |
| Buttons on the page, and the local agent asking for its owner | **Built.** Tested in a browser and with a scripted model, not with a real one |
| `tell`: a card with a notification | Planned. The station sends none yet, so an app leaves it out until `tell` is a kind of request in the [contract](../api/schemas/phones.yaml) |

## Who allows what

- **The person at the phone** turns each kind on in the app, and chooses whether it needs a tap. Everything is off at first.
- **Root at the station** trusts the phone. Without that, a look needs a tap at the phone, and the phone cannot be found.
- **Only an owner** asks: a login of an owner, also while [root](ROOT.md) is locked, and any login of another kind while it has unlocked root. Afterwards that one cannot. No agent,
  program or other login can, whatever its scopes, and `manage` is not enough. The station never connects to a phone: the phone comes and asks.

Trust ends at once from either side, and with the login. A phone that joins again is not trusted.

## On the page

Open **Settings**, **Devices**. A phone that offers something shows what, and under it:

- **Trust it**, which asks for [root](ROOT.md) if that is on;
- **Look again** and **Ask its person**, and what became of the last three requests;
- **Find it**, and **Its last place**. The place is on a small map there, with how exact and how old it is. **Let it ring** and **End the search** come with it.

## With the local agent

Ask as you would ask a person: “Which networks are around my phone now?” or “Can they hear 98.5 where the phone is?”. The [local agent](DISCUSS.md) asks the phone if that helps, only
while it answers an owner, and at most 3 times for one answer.

- If the phone is trusted and listens at that moment, because its app is open or **Answer at once** is on, the agent waits up to 20 seconds and answers with what the phone found.
- Otherwise it does not wait. It says that the phone was asked and when it last reported, and never that nothing was found. Ask again later.
- It never learns where a phone is. “Where is my phone?” leads to **Find it**.
- After a search on the internet, or an answer from a [tool server](TOOL_SERVERS.md), it asks no phone in that discussion.

## Ask for a new look


Here `$OWNER_SECRET` is a login of an owner, and a made-up phone plays its own part:

<!-- sample, prints "waiting" -->
```sh
OWNER="Authorization: Bearer $OWNER_SECRET"
MADE=$(curl -s -X POST -H "$OWNER" "$AETHERRF/v1/admin/clients" -d '{"name":"pocket","kind":"standalone","scopes":["report"],"profiles":[]}')
PHONE="Authorization: Bearer $(jq -r .secret <<<"$MADE")"
ID=$(jq -r .id <<<"$MADE")
curl -s -X PUT -H "$PHONE" "$AETHERRF/v1/me/device" -d '{"kind":"app","version":"1.0.0","paused":false,
  "senses":[{"sense":"wifi","state":"on"}],"offers":[{"offer":"look","how":"itself"},{"offer":"ask","how":"tap"}]}' | jq -c .
curl -s -X PUT -H "$OWNER" "$AETHERRF/v1/admin/device-logins/$ID/trust" -d '{"trusted":true}' | jq -c '[.name, .trusted]'
curl -s -X POST -H "$OWNER" "$AETHERRF/v1/device-logins/$ID/requests" -d '{"kind":"look"}' | jq -c '[.kind, .tap, .state]'
```

The phone fetches it, looks, sends its [report](MESH.md#from-a-program), and says that it is done:

<!-- sample, prints "done" -->
```sh
REQUEST=$(curl -s -H "$PHONE" "$AETHERRF/v1/me/device/requests" | jq -r '.requests[0].request_id')
curl -s -X POST -H "$PHONE" "$AETHERRF/v1/me/device/requests/$REQUEST" \
  -d "{\"state\":\"done\",\"looked_at\":\"$(date -u +%Y-%m-%dT%H:%M:%SZ)\"}" | jq -c .
curl -s -H "$OWNER" "$AETHERRF/v1/device-logins/$ID/requests" | jq -c '.requests[0] | [.kind, .state, .looked_at]'
```

What it found is in [`GET /v1/mesh`](MESH.md). `state` says what became of the request:

| `state` | It means |
| --- | --- |
| `waiting` | The phone did not fetch it yet. In the background it comes every 9 to 15 minutes |
| `taken` | It works on it, or waits for the tap |
| `done`, `refused`, `cannot` | Finished, or the person said no, or it was not possible, with a `reason` |
| `ended` | `too_late` after an hour, `trust_ended`, or `taken_back` |

A phone that did not answer is never “nothing found”. A second look within 2 minutes gets the one that is there. The station refuses with `409 invalid_state`, and says why, if
the phone does not offer it, is paused, or has 8 open requests.

## Ask its person, or show something

<!-- sample, prints "receive_here" -->
```sh
curl -s -X POST -H "$OWNER" "$AETHERRF/v1/device-logins/$ID/requests" \
  -d '{"kind":"ask","ask":{"question":"receive_here","frequency_hz":98500000}}' | jq -c '[.kind, .ask.question, .tap]'
```

`{"kind":"show","show":{"screen":"map"}}` offers a card that opens a screen of the app. Both always need a tap.

## Find a lost phone

Only with [root](ROOT.md) turned on, and only if **Can be found** was turned on in the app and the phone was trusted before it was lost.

| Call | Does |
| --- | --- |
| `PUT /v1/admin/device-logins/{client_id}/find` with `{"ring":false}` | Begins the search. The phone shows that it is looked for |
| The same with `{"ring":true}` | Lets it ring, once more each time |
| `GET` on the same | Says whether the search runs, and the last exact place in `found`, with its time and battery. `from` is `search` or `low_battery` |
| `DELETE` on the same | Ends the search and forgets the place |

- A search waits up to 24 hours for a phone that is away. It ends 30 minutes after the first place.
- A phone that can be found also says where it is once, when its battery falls to 10 percent. Then `GET` has it without a search.
- Only root sees the exact place. It is in one file that only the station can read, for at most 24 hours, and in no report, event, log or record. It goes when you end the
  search, when trust or the login ends, and when root is turned off.
- It cannot find a phone that is off, offline, or whose location is off. Keep the search of the phone's maker on as well.

[Events](specs/CONTRACT.md#events-and-cursors) say that trust changed (`client.trusted`) and that a search began or ended (`client.searched`), and never where. The contract is in
[`api/paths/phones.yaml`](../api/paths/phones.yaml), the reasons in the [plan](plans/WP24.md#decisions-for-part-3-what-a-phone-offers-the-agent).

## What an app has to do

1. The app says with each check what it **offers**, and how: by itself, or after a tap.
2. It asks the station for **requests**. The station never connects to a phone.
3. It says what became of each: taken, done, refused, or not possible just now.

Everything is typed. No request has a command, a web address or words of a model in it, and none leads to a recording of sound or a picture of the surroundings.
[What every device does](DEVICES.md#what-an-app-has-to-do) stays as it is.

## Does this station have it?

The answer of `PUT /v1/me/device` then has `name` and `trusted`:

```json
{"paused": false, "off": [], "name": "whisper", "trusted": false}
```

`trusted` is there only at a station that can ask. Send `offers` only after you saw it, because an older station refuses fields that it does not know. `name` is what
the owner called this login.

## Say what the phone offers

One more field in `PUT /v1/me/device`:

```json
{"kind": "app", "version": "0.6.0", "pace_seconds": 900, "paused": false,
 "senses": [{"sense": "wifi", "state": "on"}],
 "offers": [{"offer": "look", "how": "itself"}, {"offer": "find", "how": "itself"}, {"offer": "ask", "how": "tap"}]}
```

| `offer` | The person allows | `how` can be |
| --- | --- | --- |
| `look` | Looking again now, with the senses that are on | `itself`, `tap` |
| `find` | **Can be found**: the exact place while root looks for it, ringing, and the last place before the battery is empty. Only with the permission for notifications, because a search must never be secret | `itself` |
| `show` | A card that opens something of the station | `tap` |
| `tell` | A card, and a notification | `itself` |
| `ask` | A question with buttons | `tap` |

What is missing is not offered. Everything is off until the person turns it on at the phone.

**Trust.** `how: itself` is the person's part. The other part is root's, at the station: `trusted`. The station sends `tap: false` only if both are there. The app still
follows its own setting: a request with `tap: false` for something that the person set to `tap` needs the tap. Trust belongs to the login. Whoever joins again has a new one,
and is not trusted.

## Get requests

`GET /v1/me/device/requests?wait_seconds=0`. For every login that may use `PUT /v1/me/device`.

- With `wait_seconds` from 1 to 300 the station answers as soon as there is a request, or with an empty list at the end. The app does this while it is open, and
  always if its person turned on **Answer at once**. Otherwise it asks with 0 at each check. What the app already said something about does not end the wait.
- Only one waits for each login. A newer one ends the older with an empty list.
- A request comes again with each answer until the app said what became of it.

```json
{"requests": [
  {"request_id": "req_01", "kind": "look", "tap": false, "for": "agent",
   "made_at": "2026-12-31T20:00:00.000Z", "until": "2026-12-31T21:00:00.000Z",
   "look": {"senses": ["wifi", "bluetooth"], "newer_than": "2026-12-31T19:58:00.000Z"}}
]}
```

`for` is `agent`, when the local agent asks for its person, or `owner`, when somebody pressed a button. Show which. The field that is named like the `kind` has its details:

| `kind` | Has | The app |
| --- | --- | --- |
| `look` | `senses`, of `connection`, `cellular`, `wifi` and `bluetooth`, and none that it said is off. `newer_than` | Looks once with them, sends its usual [report](MESH.md#from-a-program), and says `done` once that arrived. If it already looked with all of them after `newer_than` and that report arrived, it says `done` at once. The report brings the square of about 1 km, so there is no request for a place alone |
| `find` | `ring`, a number, if it shall ring. `every_seconds`, 60, as a goal | See [below](#find) |
| `show` | `screen`: `now`, `signals`, `map`, `ask`, or `record` with its `observation_id`. `signals` can have `frequency_hz` | Shows a card. A press opens it, and [without the app in sight](#when-the-app-is-not-in-sight) a notification does. Never starts a scan or a player that uses the receiver |
| `tell`, not sent yet | `about`: `scan_done`, `look_wanted` or `warning`. `text`, at most 200 characters, which the station wrote and no model. Perhaps `show`, as above | Shows it as a card and as a notification. A press opens what `show` names. There is never a place or an address in it |
| `ask` | `question`: `receive_here`, with `frequency_hz` | Shows a card with its own words, **Yes**, **No** and **I cannot say**. For yes and no it sends a report with a `signal`, `basis: person`, its time and square, as for “What do you receive here?”. Then it says `done` with the `answer`. The report is the finding, and the answer is not |

Do not carry out a `kind`, `question`, `screen` or `about` that the app does not know or its login cannot open: answer `cannot` with `not_known`. An app without a screen for a single record answers a `show` with `record` the same way. So the station can learn new ones without breaking an older app.

## Say what became of it

`POST /v1/me/device/requests/{request_id}`:

```json
{"state": "done", "looked_at": "2026-12-31T20:00:04.000Z"}
```

| `state` | Means | With it |
| --- | --- | --- |
| `taken` | The app has it and works on it, or waits for the tap | |
| `done` | Finished | `look`: `looked_at`. `ask`: `answer`, which is `yes`, `no` or `unsure` |
| `refused` | The person said no, or ended a search on the phone | |
| `cannot` | Not possible now | `reason`: `screen_off`, `no_permission`, `sense_off`, `location_off`, `battery_saver`, `not_open`, `not_offered`, `not_known` or `try_later` |

The station answers with the request as it is now, `{"open": true, "request": {…}}`, or `{"open": false}` when it is over. So what changed in it, such as `ring`, arrives here too. Sending the same again changes nothing, so repeat it if the answer was lost.

| Answer | Do |
| --- | --- |
| `404 not_found` | Not a request of this login. Forget it |
| `409 invalid_state` | It is over: its time ran out, it was taken back, or trust ended. Stop at once |
| `401` | The login ended. Stop everything |
| `429` | Wait as `Retry-After` says |

- A sense that could not look goes into the report as `not_looked`, as always. If at least one of the senses looked, the request is `done`.
- If none did, send that report too, and then `cannot`. `try_later` is for a system that gave no answer, or allows no more looks just now. Never say `done` then: the station would take
  it for a look, and answer with it for 2 minutes.
- A request ends after an hour. The local agent does not wait for it. It says when the phone last reported and that a look was asked for. A silent phone is never “nothing found”.
- At most one look in 2 minutes and 8 open requests for each phone. The station keeps to that, and the app may refuse more.
- A look counts also if the station asked for a slower pace: that is about reports nobody asked for. A sense that is off stays off.
- `paused` holds back looks and questions. `find` still comes, because a paused phone can be lost too. Reports from before a pause are kept and sent after it, if they are less
  than 24 hours old then.

### When the app is not in sight

A `look` that needs a tap, a `show` and an `ask` wait for the person. If the app is closed then, it answers `taken` and shows a notification in its own words, without a place. A press on it leads
to the card. The app takes the notification away when the request is over: at `until`, or as soon as the station says so. Without the permission for notifications it answers `cannot` with `not_open`.

## Find

Only root can look for a phone, only a trusted one that offers `find`, and only at a station where root is on.

1. The request has `until`, up to 24 hours ahead, for a phone that is off now.
2. The app answers `taken` with `found`, at once and then every `every_seconds`, and shows a notification for as long as it does so:

   ```json
   {"state": "taken", "found": {"latitude": 51.4779, "longitude": -0.0015, "accuracy_m": 12, "found_at": "2026-12-31T20:01:00.000Z", "battery_percent": 34}}
   ```

3. `every_seconds` is a goal. A phone that lies still may wake only every 9 minutes, and nobody may read a gap as a lost phone.
4. `ring` counts up from 1. The app rings once for each number that it did not ring for yet, at full volume, for at most 2 minutes or until somebody stops it on the phone. Then it sends
   `{"state": "taken", "rang": 1}`. Without `ring` it does not ring, and stops if it does.

| The search ends | The app sends |
| --- | --- |
| 30 minutes after the first `found`, which the app counts itself | `done` |
| The person at the phone ends it in the notification | `refused` |
| The person takes the permission for notifications away, or turns **Can be found** off | `cannot`, with `no_permission` or `not_offered` |
| Root ends it, or trust ends | Nothing. The station answers `{"open": false}` or `409` |

If the phone cannot find its place, it says `cannot` with `location_off`, `battery_saver` or `screen_off`, and goes on trying: for `find` these, and `try_later`, do not end the request. An exact place goes only into `found` and into the
next call, never into a report.

### Before the battery is empty

`PUT /v1/me/device/last-place`, once when the battery falls to 10 percent or less, if `find` is offered and `trusted` is true:

```json
{"latitude": 51.4779, "longitude": -0.0015, "accuracy_m": 12, "found_at": "2026-12-31T20:01:00.000Z", "battery_percent": 9}
```

The answer is `{"kept_until": "…"}`, 24 hours later at most. The phone sends this with its everyday login and needs no unlock: **writing needs no root, reading does**. Nobody
gets it back over the API without root, also not the login that sent it. It is in a file of its own that only the station's user can read, and in no report, event, log or
record. It is not encrypted against somebody who controls the station's computer. More than 10 percent, a phone that is not trusted, or a station where root is off is refused
with `409 invalid_state`. The same `found_at` again answers `200`, for a reply that was lost. Another one within an hour is `429`. The phone shows that it sent its last place, and when.

### What people have to know

After it restarted, a phone needs one tap in the app before it can be found. The app's main switch stops it completely, and then it cannot be found. Battery saver may turn the location off.

## Open

- An iPhone or a browser could take part only while the page is open. The station's own page offers nothing yet.
- More questions than `receive_here`. Each new one is an entry in the station and words in the app.
- How long a phone's maker lets **Answer at once** keep its connection, and what it costs in battery with waits of 300 seconds. Nobody tried it.

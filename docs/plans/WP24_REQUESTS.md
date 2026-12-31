# WP24 part 3: the contract between the station and a phone (draft)

Back to the [plan](WP24.md) and the [README](../../README.md). For the authors of the station and of apps.

**State: a draft of 2026-12-31, corrected with what the authors of the Android app found. Nothing here is built, and no station answers these calls yet.** An app can be written against it. What is certain is what the owner
decided, which the [plan](WP24.md#decisions-for-part-3-what-a-phone-offers-the-agent) has. Names and numbers here can still change until the calls are in
[`api/openapi.yaml`](../../api/openapi.yaml), which then counts. [What a device already does](../DEVICES.md#what-an-app-has-to-do) stays as it is.

## In short

1. The app says with each check what it **offers**, and how: by itself, or after a tap.
2. It asks the station for **requests**. The station never connects to a phone.
3. It says what became of each: taken, done, refused, or not possible just now.

Everything is typed. No request has a command, a web address or words of a model in it, and none leads to a recording of sound or a picture of the surroundings.

## Does this station have it?

The answer of `PUT /v1/me/device` then has two more fields, which are not there today:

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
| `show` | A card that opens something of the station, while the app is open | `tap` |
| `tell` | A card, and a notification | `itself` |
| `ask` | A question with buttons | `tap` |

What is missing is not offered. Everything is off until the person turns it on at the phone.

**Trust.** `how: itself` is the person's part. The other part is root's, at the station: `trusted`. The station sends `tap: false` only if both are there. The app still
follows its own setting: a request with `tap: false` for something that the person set to `tap` needs the tap. Trust belongs to the login. Whoever joins again has a new one,
and is not trusted.

## Get requests

`GET /v1/me/device/requests?wait_seconds=0`. For every login that may use `PUT /v1/me/device`.

- With `wait_seconds` from 1 to 300 the station answers as soon as there is a request, or with an empty list at the end. The app does this while it is open, and
  always if its person turned on **Answer at once**. Otherwise it asks with 0 at each check.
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
| `look` | `senses`, only ones that it said are on. `newer_than` | Looks once with them, sends its usual [report](../MESH.md#from-a-program), and says `done` once that arrived. If it already looked with all of them after `newer_than` and that report arrived, it says `done` at once. The report brings the square of about 1 km, so there is no request for a place alone |
| `find` | `ring`, a number, if it shall ring. `every_seconds`, 60, as a goal | See [below](#find) |
| `show` | `screen`: `now`, `signals`, `map`, `ask`, or `record` with its `observation_id`. `signals` can have `frequency_hz` | Shows a card, if the app is in sight. A press opens it. Never starts a scan or a player that uses the receiver |
| `tell` | `about`: `scan_done`, `look_wanted` or `warning`. `text`, at most 200 characters, which the station wrote and no model. Perhaps `show`, as above | Shows it as a card and as a notification. A press opens what `show` names. There is never a place or an address in it |
| `ask` | `question`: `receive_here`, with `frequency_hz` | Shows a card with its own words, **Yes**, **No** and **I cannot say**. For yes and no it sends a report with a `signal`, `basis: person`, its time and square, as for “What do you receive here?”. Then it says `done` with the `answer`. The report is the finding, and the answer is not |

Do not carry out a `kind`, `question`, `screen` or `about` that the app does not know or its login cannot open: answer `cannot` with `not_known`. So the station can learn new ones without breaking an older app.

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
| `cannot` | Not possible now | `reason`: `screen_off`, `no_permission`, `sense_off`, `location_off`, `battery_saver`, `not_open`, `not_offered` or `not_known` |

The station answers with the request as it is now, `{"open": true, "request": {…}}`, or `{"open": false}` when it is over. So what changed in it, such as `ring`, arrives here too. Sending the same again changes nothing, so repeat it if the answer was lost.

| Answer | Do |
| --- | --- |
| `404 not_found` | Not a request of this login. Forget it |
| `409 invalid_state` | It is over: its time ran out, it was taken back, or trust ended. Stop at once |
| `401` | The login ended. Stop everything |
| `429` | Wait as `Retry-After` says |

- A sense that could not look goes into the report as `not_looked`, as always. `cannot` is for a request of which nothing could be done.
- A request ends after an hour. The local agent does not wait for it. It says when the phone last reported and that a look was asked for. A silent phone is never “nothing found”.
- At most one look in 2 minutes and 8 open requests for each phone. The station keeps to that, and the app may refuse more.
- A look counts also if the station asked for a slower pace: that is about reports nobody asked for. A sense that is off stays off.
- `paused` holds back looks and questions. `find` still comes, because a paused phone can be lost too. Reports from before a pause are kept and sent after it, if they are less
  than 24 hours old then.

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

If the phone cannot find its place, it says `cannot` with `location_off`, `battery_saver` or `screen_off`, and goes on trying: for `find` these three do not end the request. An exact place goes only into `found` and into the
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

## At the station

| Call | Who | Does |
| --- | --- | --- |
| `PUT /v1/admin/device-logins/{client_id}/trust` | An owner, with root if it is on | `{"trusted": true}`, or takes it back, which ends open requests at once |
| `POST /v1/device-logins/{client_id}/requests` | Only a login of an owner. It needs no root | Asks for one of the kinds but `find` |
| `GET` on the same | The same | What was asked, and what became of it |
| `PUT`, `GET` and `DELETE /v1/admin/device-logins/{client_id}/find` | An owner, with root | Begins a search or rings, shows the last exact place, and ends it, which also forgets the place |

The local agent asks for a look, a view or a question only while it answers an owner. Agents over MCP, brokers and every other login cannot ask a phone for anything.
Changing trust and beginning or ending a search are events, without a place. An iPhone or a browser can take part in this only while the page is open.

## Open

- More questions than `receive_here`. Each new one is an entry in the station and words in the app.
- How long a phone's maker lets **Answer at once** keep its connection, and what it costs in battery with waits of 300 seconds. Nobody tried it.

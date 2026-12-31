# Connecting clients

How a program, an agent or a person on another machine talks to the station. Back to the
[README](../README.md). AI agents have [a workflow of their own](workflows/AGENTS.md), through MCP.
The rules behind it are in the
[authority matrix](specs/AUTH_MATRIX.md) and the [contract](specs/CONTRACT.md).

## 1. Open the port

A station without a `.env` or a `network` setting listens on no port. The `.env` that
`task up` creates opens one for this computer only, because the [web page](UI.md) needs it.
The owner's socket always works.

| Setup | Do this |
| --- | --- |
| Docker, programs on the same host | Nothing if `task up` made your `.env`. Otherwise add `COMPOSE_FILE=compose.yaml:compose.network.yaml` to `.env`, then `task up`. The API is on `http://127.0.0.1:8437` |
| Without Docker, same host | Set `network.listen: 127.0.0.1:8437` in the config |
| From another machine | An SSH tunnel to either of the above: `ssh -L 8437:127.0.0.1:8437 station-host`. Or [TLS](CONFIGURATION.md#network) |
| From a phone or tablet, in a browser | [Use the station from a phone](PHONE.md) |

## 2. Enroll the client

On the station's host. The secret is printed once.

<!-- login, sets BROKER_SECRET -->
```sh
task access:enroll -- --name my-agents --kind broker --level operate
export BROKER_SECRET=...     # the secret it printed
```

Without Docker, the same options go to `aetherrf enroll`.

| Kind | For | Can |
| --- | --- | --- |
| `broker` | A system that runs agents. Mycelis is one example | Mint grants up to its own scopes and profiles. Not submit jobs itself |
| `standalone` | One program | Use its scopes and profiles directly |
| `owner` | You, over the network. `task ui` makes one for your browser | Everything except enrolling another owner. Takes no scopes or profiles |

How much it may do is a level: `read`, `operate` (also request scans), `manage` (also run
the station's schedule, and see what everyone did) or `full` (also change
gains). A level covers every profile the station has now, unless you add `--profiles`.
The [finder's](FINDER.md#allow-it) recipes are not included: add `finder` to `--profiles` for them.
Instead of a level you can pick single scopes with `--scopes`:

| Scope | Allows |
| --- | --- |
| `observe` | Read status, coverage, observations and events, and its own jobs |
| `submit` | Request an observation with one of its profiles |
| `cancel` | Cancel its own jobs |
| `override_rf_params` | Change gains or bin width for one job, if the station's [policy](CONFIGURATION.md#policy) allows that too |
| `live` | Go live: hold the receiver until it finishes. No level includes it, so name it |
| `arrange` | [Change what the first page shows](DASHBOARD.md), for everyone who has it open. Uses no receiver. No level includes it |
| `locate` | [Know where we are](PLACE.md), if someone shared it, and [who else shares it](PEOPLE.md). A program may also say it, a `broker` and its agents never. No level includes it |
| `report` | [Take part as another source](MESH.md#from-a-program) and report what it finds itself. A `broker` only passes it on. No level includes it |
| `discuss` | [Ask the owner's model](ASK_FROM_A_SERVICE.md), also as a `broker`. Needs `observe`, and no level includes it |
| `audit` | See everything everyone did, plus settings and clients. No secrets |
| `manage` | Change standing duties, custom recipes, hardware defaults, the expected HackRF, the antenna and the page's settings, review highlights, choose and test models. Give it only to a system you trust to run the station. [How long records are kept](CONFIGURATION.md#retention) stays with the owner |

For a program of your own that scans, listens and goes live, which the samples in steps 4 to 6 do:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name my-program --kind standalone --scopes observe,submit,cancel,live --profiles fm_baseline,listen
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...             # the secret it printed
```

Give either `--level` or `--scopes`, not both. `live` is in no level, so a login that goes live needs
`--scopes`. To change a login, revoke it and enroll it again.

`audit` and `manage` cannot be passed on in a grant. To let a trusted agent system run the
station for you:

```sh
task access:enroll -- --name soma --kind broker --level full
```

The web page does the same under **Agents**, with a setup to paste, and under Settings, Access & agents.
`task access:list` shows every client, and when it was last used (`last_used_at`, absent if not since the
station started). `task access:revoke -- cli_…` ends one at once, with its grants and its work.

A program can do it over the API, with [samples](workflows/MANAGE.md#agents-from-outside):

| Request | Does | Needs |
| --- | --- | --- |
| `GET /v1/admin/clients` | List the logins | `audit` |
| `POST /v1/admin/clients` | Enroll one. The answer has its secret, once | An owner |
| `POST /v1/admin/clients/{client_id}/revoke` | End one | An owner |
| `GET /v1/admin/grants` | List every grant, without its token | `audit` |
| `GET /v1/admin/configuration` | Read the settings in force, without secrets | `audit` |

### A code that works once

With `"one_time": true` the secret in the answer is a code. It lasts 15 minutes and does only one thing: set the secret that the client made
itself, of which the station gets the SHA-256. The code to sign in a phone, and that for [a device](MESH.md#add-a-device), are such codes. For a
login that is not an owner's, `links` has the encrypted addresses of the station with the code, also to scan.

<!-- login, sets OWNER_SECRET -->
```sh
task access:enroll -- --name me --kind owner
export AETHERRF=http://127.0.0.1:8437
export OWNER_SECRET=...   # the secret that it printed
```

<!-- sample, prints "active" -->
```sh
CODE=$(curl -s -X POST -H "Authorization: Bearer $OWNER_SECRET" "$AETHERRF/v1/admin/clients" \
  -d '{"name":"garden","kind":"standalone","scopes":["report"],"profiles":[],"one_time":true}' | jq -r .secret)
SECRET=rfc_$(od -An -N20 -tx1 /dev/urandom | tr -d ' \n')
HASH=$(printf %s "$SECRET" | sha256sum | cut -d' ' -f1)
curl -s -X POST -H "Authorization: Bearer $CODE" "$AETHERRF/v1/me/secret" -d "{\"secret_sha256\":\"$HASH\"}" | jq -r .state
```

While nobody used the code, the login has `code_until`. Afterwards it is revoked. A client ends its own login with `POST /v1/me/revoke`.

## 3. Mint a grant (brokers only)

<!-- sample, prints "token" -->
```sh
curl -s $AETHERRF/v1/grants \
  -H "Authorization: Bearer $BROKER_SECRET" -H "Idempotency-Key: run-42-scout" \
  -d '{"agent_id":"scout","team_id":"rf","run_id":"run-42","scopes":["observe","submit"],
       "profiles":["fm_baseline"],"ttl_seconds":900,"max_jobs":1}'
```

Give the `token` to the agent. When the run ends, revoke it:
`POST /v1/grants/{grant_id}/revoke`. That cancels its waiting jobs and stops a running one.

## 4. Request an observation

`TOKEN` is the secret of the program from step 2, or the `token` of a grant.

<!-- sample, prints "job_" -->
```sh
curl -s $AETHERRF/v1/jobs \
  -H "Authorization: Bearer $TOKEN" -H "Idempotency-Key: run-42-scan-1" \
  -d '{"profile_id":"fm_baseline","start_within_seconds":120}'
```

The answer is `202` with a job. Follow it with `GET /v1/jobs/{id}`, or read
`GET /v1/events?after=<cursor>`. A `succeeded` job names its `observation_id`.

Rules for a well-behaved client:

1. Make one key per intention, of 8 to 128 characters, and store it before you send the request.
2. No reply? Send the same request with the same key. It never scans twice.
3. Branch on `code`, never on `detail`.

| You get | It means | Do |
| --- | --- | --- |
| `401` | The credential is unknown, expired or revoked | Ask your broker. Do not retry |
| `403` | Not allowed for this scope, profile or policy | Do not retry |
| `409 idempotency_conflict` | This key was used for something else | Fix the bug that reused it |
| `422 declined` | Refused, with a `reason` | Try later, with a new key |
| `429 budget_exhausted` | The grant has no jobs left | Ask your broker for a new grant |
| `403 root_needed` | An owner's login, while [root](ROOT.md) is on | Unlock it, and send the same again. Better: a login that is no owner's |
| `429 too_many_reports` | This login [reports](MESH.md#from-a-program) more than 60 times a minute | Wait a moment and send it again |
| `503`, or no answer | The station is restarting | Retry with the same key |

`queued` is not a promise. If the receiver is busy for longer than
`start_within_seconds`, the job becomes `expired`, and no scan happens.

## 5. Go live, listen and record

A live session holds the receiver until you finish it. It needs the scope `live` besides
`submit`, in the login and in the grant. This one plays an FM station:

<!-- sample, prints "recordings" -->
```sh
JOB=$(curl -s $AETHERRF/v1/jobs \
  -H "Authorization: Bearer $TOKEN" -H "Idempotency-Key: run-42-live-1" \
  -d '{"profile_id":"listen","start_within_seconds":60,"live":true,"tune":{"frequency_hz":98500000}}' | jq -r .id)
# Watch in the background. Until it is this session's turn, the answer is 409.
until curl -sN --fail-with-body $AETHERRF/v1/jobs/$JOB/live -H "Authorization: Bearer $TOKEN" > live.jsonl; do sleep 1; done &
until grep -q '"audio"' live.jsonl; do sleep 0.2; done     # it plays
curl -s -X PUT $AETHERRF/v1/jobs/$JOB/recording -H "Authorization: Bearer $TOKEN" -d '{"on":true}'
sleep 3
curl -s -X POST $AETHERRF/v1/jobs/$JOB/finish -H "Authorization: Bearer $TOKEN" > /dev/null
wait                     # the stream ends
OBS=$(curl -s $AETHERRF/v1/jobs/$JOB -H "Authorization: Bearer $TOKEN" | jq -r .observation_id)
curl -s $AETHERRF/v1/observations/$OBS -H "Authorization: Bearer $TOKEN" | jq '{description, recordings}'
```

Keep the stream open: it has one JSON object per line, and without it, the session ends after a few seconds. A sweep profile works
the same way, without `tune`. Leave out `live` for a recording of a fixed length.
The observation then lists its `recordings`, and `GET /v1/recordings/{id}/audio` returns a
WAV file.

Television, pictures from space and messages work the same way, and a broker does it through a grant: [Start from a
service](START_FROM_A_SERVICE.md).

Every observation says what it is in `description`, `signals`, `holds` and `playback`. To
find some, use `GET /v1/observations?signal_type=fm_broadcast&holds=audio`.
[The contract](specs/CONTRACT.md#live-sessions) has the details, and `GET /v1/bands` the
[band table](BANDS.md).

## 6. Ask what changed

<!-- sample, prints "state" -->
```sh
curl -s $AETHERRF/v1/observations/$OBS/changes -H "Authorization: Bearer $TOKEN"
```

Each change has `explained`, a `reason` to branch on, a `detail` to show to people, and
`actions` that make sense next. Give the ones with `explained: false` to whoever decides,
as they are: the station does not know their cause, and a client should not claim one either.
Add `?baseline_id=` to compare with one record. This never uses the receiver.
[The contract](specs/CONTRACT.md#changes) lists the reasons.

## 7. Find what can be received

`GET /v1/finder` lists known kinds of signals, how to look for each, and which of them are
active now. [The finder](FINDER.md#over-the-api) has complete workflows.

## 8. Over a slow connection

Ask for packed answers. The station then sends those from 1 kB on with gzip, which makes the list of kinds of signals 8 times smaller:

<!-- sample, prints "entries" -->
```sh
curl -s --compressed $AETHERRF/v1/finder -H "Authorization: Bearer $TOKEN"
```

Most libraries for HTTP ask and unpack by themselves. Without `Accept-Encoding: gzip` every answer is as it always was. Live
streams, sound and video are never packed.

## Stop everything

```sh
task station:hold       # stop the receiver now, and keep it stopped
task station:release    # resume
```

Both use the local socket, so they work when the network does not.

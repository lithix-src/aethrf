# Contract

[`api/openapi.yaml`](../../api/openapi.yaml) (OpenAPI 3.1) is the contract. It references `api/paths/` and
`api/schemas/`. This file explains the semantics a schema cannot carry. See also the [authority
matrix](AUTH_MATRIX.md), the [hardware adapter](HARDWARE_ADAPTER.md) and the [scenarios](SCENARIOS.md).

## Transports

| Transport | Who | Authentication | Package |
| --- | --- | --- | --- |
| Unix socket | Owner, on the station | File permissions. An `Authorization` header is ignored | WP1 |
| TCP | Brokers, agents, standalone clients, UI | Bearer credential | WP2 |

There is no unauthenticated TCP listener, on loopback or anywhere else. Only `GET /v1/health` answers without a credential. The TCP port and the always encrypted one for [other devices](../PHONE.md) are closed until [set](../CONFIGURATION.md#network). So is the one for [links](../PEOPLE.md#the-public-port), which has a contract of its own, `api/guest.yaml`.

Every operation carries `x-aetherrf-tier` (`public`, `observe`, `operate`, `admin`) and `x-aetherrf-package`. An
`admin` operation that an owner may delegate also names the scope in `x-aetherrf-scope`; without it, the operation is for owners only. Operations owned by a later package answer `501` with code `not_implemented`. Today all are built.

## Errors

All errors are `application/problem+json` with a stable `code`. Clients branch on `code`, never on `detail`.

| Status | Code | Meaning |
| --- | --- | --- |
| 400 | `invalid_parameter` | Bad value, or a parameter the operation does not define |
| 400 | `window_too_large` | Window of coverage or positions over 7 days |
| 401 | `unauthenticated` | No credential, or an expired or unknown one |
| 403 | `forbidden`, `root_needed` | Scope, profile or policy does not allow it. This login may, once it has [unlocked root](../ROOT.md) |
| 404 | `not_found` | No such resource |
| 405 | `method_not_allowed` | Path exists, method does not |
| 409 | `idempotency_conflict` | Key reused with different parameters |
| 409 | `invalid_state` | Resource is not in a state that allows it |
| 410 | `cursor_expired` | Events after this cursor were removed by retention |
| 410 | `cursor_unknown_journal` | Cursor came from a different journal |
| 410 | `audio_expired`, `video_expired`, `audio_deleted`, `video_deleted` | The record is kept; retention removed its sound or video, or an owner [deleted](../RECORDINGS.md) it |
| 410 | `spectrum_expired`; `code_used`, `code_expired` | Observation is kept; retention removed its spectrum. A [one-time code](../CLIENTS.md#a-code-that-works-once) that somebody used, or that is over |
| 422 | `declined` | Understood and refused, with `reason` |
| 429 | `budget_exhausted`, `too_many_reports`, `too_many_attempts` | Grant has no jobs left. A login [reports](../MESH.md#from-a-program) more than 60 times a minute. Too many wrong proofs of root: wait |
| 500 | `internal` | Station failure |
| 503 | `shutting_down` | The station is stopping and did not act on the request |
| 501 | `not_implemented` | Owned by a later work package. No operation is today |

## Time

RFC 3339, UTC, millisecond precision. Windows are half-open: `[from, to)`.

## Coverage

`GET /v1/coverage` tiles the whole requested window with adjacent, non-overlapping segments. Nothing is left out and
nothing is interpolated.

| State | Meaning |
| --- | --- |
| `observed` | A physical receiver produced evidence for this span |
| `simulation` | A simulated receiver produced it; only in a simulation journal |
| `idle` | Station was running and recorded no observation, by schedule or otherwise |
| `hardware_fault` | Receiver hardware failed or disappeared |
| `receiver_unavailable` | No usable receiver software; hardware condition unknown |
| `station_offline` | The station was not running, or its clock skipped this span |
| `no_record` | Nothing is known: future, before first start, or removed by retention |

Rules:
- With [several radios](../RECEIVERS.md), a segment names its radio, and `receiver_id` asks for the timeline of one. A record without `hardware_serial` is from one that nobody could check.
- When spans overlap, the first state in this order wins: `observed`/`simulation`, `hardware_fault`,
  `receiver_unavailable`, `station_offline`, `idle`, `no_record`.
- `idle` is not "no signal". No signal is an observation whose power is at the floor.
- A fault runs from the start of the first failed attempt to the start of the next successful one.
- `reason` says why. Offline: `planned_shutdown`, `unclean_shutdown`, `time_discontinuity`. No record:
  `before_first_start`, `retention_expired`, `future`, and `receiver_not_registered` for one radio.
- When the wall clock goes back, the station starts a new session at the new time and keeps observing. It does not
  guess how long the outage was.
- An offline gap starts at the last proof of life. After a crash that is the last heartbeat, so a gap can start up
  to one heartbeat early and never late.

`freshness` on a duty is a separate fact: `never`, `fresh`, or `stale` once the last evidence is older than twice
the cadence.

## Observations

Observations are immutable. Retention may remove the per-bin spectrum first (`spectrum_state: expired`) and the record later.

Encoding `q8_linear_v1`: one byte per bin, `power_db = offset_db + scale_db * code` for codes 0 to 254. Code 255
means no data for that bin. Power is relative dB as reported by the receiver, not calibrated dBm.

`config_source` is `profile_default` or `manual_override`.
`applied_gains` is what the station set. The HackRF tools do not read gains back, so a client may call these values applied, but not confirmed by the hardware. Of an RTL-SDR it is only `tuner_gain_db`, the step that its tuner took, and its bias-tee. The bin width that was applied is the spectrum's own `bin_width_hz`,
which differs a little from the one in the profile, because the tool rounds it.
An observation of several sweeps stores the mean power of each bin. `GET /v1/spectra` returns many spectra of one profile in one call, for a waterfall.

### What a record is

`description` says it in words. `holds` lists what can still be opened: `spectrum`, `audio`, `video`, `pictures`, [`station_text`](../STATION_TEXT.md), [`alerts`](../WEATHER_ALERTS.md), `aircraft`, `ships`,
`devices`. `playback` says whether there is sound or video, and if not, why: `power_only`, `data_only`, `nothing_recorded`,
`audio_expired`, `video_expired`, `audio_deleted` or `video_deleted`. Its `listen_to` and `watch` name public broadcasts that the record shows. Asking for one is a new request.
Reading a record never uses the receiver. [Interpretations](../INTERPRETATIONS.md) of it are apart, and never in it.

`signals` are the peaks well above the noise. Each has a `type` from the [band table](../BANDS.md) and its `basis`:
`band_plan` is likely, from the frequency alone, `received` means that the station recognized the signal while
listening, and `decoded` that it read whole messages there. `receiver` is probably no signal, but a line that the
receiver makes at multiples of its own clock. No filter and no reception finds it. An empty list means that nothing
stood out. No list means that the spectrum expired before it was examined.

`capture` is `scan` or `live`. The spectrum of a `live` one is the mean of a session of any length, so leave it out
of a baseline.

### Messages

An `aviation_adsb` profile reads what aircraft broadcast on 1090 MHz, and a `maritime_ais` one what ships broadcast on 161.975 and 162.025 MHz, and nothing else. An `ism_sensors` one reads sensors and remotes around its
`frequency_hz`, one of six. `tune` is `400` for all of them. Their observations have `decoded`, also when nothing
was read. Its `kind` is also the last part of the path that lists the senders, last heard first: `GET
/v1/observations/{id}/aircraft`, `/ships` or `/devices`. The other paths are `404`.

- Every value is the last one that the sender sent. A value that was not received is absent, never zero and never
  estimated. The station cannot check whether it is true.
- `count` has at least two messages each. `heard_once` counts the rest, which are not listed.
- `count: 0` means that none was heard, not that none was there. Without `decoded`, nobody looked.
- `address_kind: other` is an address that the sender chose. It may change.
- `kind: emergency_device` is a beacon, or a test of one. It does not say that someone is in danger.
- Messages from ships to one receiver, and free text, are never read.
- `devices` have a `group`: `sensor`, `remote` or `other`, and `decoded.groups` counts them. A remote is listed
  after one press, and a sensor after one message if it is `checked`.
- The code of a remote is never in an answer, an event or the log. `withheld` says that one was left out, and why.
- What was read is kept as long as its observation, longer than the spectrum.
- `GET /v1/positions` has the last position of each aircraft and ship in a period, the last hour by default, with its record. Nothing is
  moved on. In `looked`, `records: 0` means that nobody looked, `senders: 0` that none was heard, and `with_position` how many said where.

### Remotes of the owner

An owner can register a remote of their own. Records then have its `registered_id` and `name`, and `GET
/v1/admin/devices/{id}/code` has its fixed code. No scope allows any of this to anyone else.

- `POST /v1/admin/devices/discovery` listens for up to 2 minutes, as a live job in the usual queue. It is `found`
  when one remote was pressed 3 times within 20 s, and `several` if another one was heard twice meanwhile. Then
  nothing can be registered.
- `POST /v1/admin/devices` with its `id` and a name registers the candidate. Without a search there is no way to
  register anything. The candidate has no code in it, and is forgotten after 5 minutes.
- A code that changes with every press is not kept: `409 invalid_state`.

## Diffs

`GET /v1/observations/{id}/diff` is the observation minus the baseline, in dB, over the frequencies that both cover.
If the bin widths differ, the power of the narrower bins is added up on the wider grid. Nothing is interpolated: a bin without data on either side is `null`. Without common frequencies the answer is `409 invalid_state`.

| Warning | The two differ in |
| --- | --- |
| `gain_mismatch` | The gain tuple. Levels are not directly comparable |
| `bin_width_mismatch` | Bin width. Peaks and noise floors are not directly comparable |
| `range_mismatch` | Frequency range. Only the common part is compared |
| `config_source_mismatch` | One used the profile's settings and the other an override |
| `receiver_mismatch` | The HackRF that measured them |

The station does not know which antenna was connected, so it cannot warn about that.

## Changes

`GET /v1/observations/{id}/changes` lists what stands out in a scan, compared with what is usual: the middle level
of up to 200 earlier scans of the same recipe with the same range, bins, gains and board. With `baseline_id` it
compares with that record.

| `state` | Meaning |
| --- | --- |
| `compared` | `changes` is complete. Empty means that nothing stands out |
| `too_few_scans` | Fewer than `scans_needed` earlier scans. Nothing is called unusual yet |
| `not_comparable` | A live view or a recording. Name a baseline |

A change counts from 6 dB, or 8 dB if either side averages fewer than 4 sweeps. A signal that was there before and
still is must also lie outside of 8 of 10 earlier levels. The background counts from 4 dB.

| `reason` | `explained` | Meaning |
| --- | --- | --- |
| `gain_mismatch`, `bin_width_mismatch`, `receiver_mismatch` | yes | The two were measured differently, and that accounts for it |
| `all_signals_changed` | yes | Most signals changed alike, so it is not about this one |
| `comes_and_goes` | yes | It came and went in earlier scans |
| `normal_for_band` | yes | In this band signals are not always on the air. From the band table |
| `new_signal`, `missing_signal`, `unusual_level` | no | Its signals normally stay, and this one did not |
| `stays_on` | no | The band has bursts, and this one was in every scan since it was first seen |
| `most_signals_changed` | no | Most signals became stronger or weaker at once |
| `background_changed` | no | The noise between the signals changed |

`unwatched` says that the station was blind for part of the time before `since`. It tells when a change may have
begun and is not an explanation. No answer names a cause that was not recorded, or who transmitted.

## Highlights

`GET /v1/observations/{id}/highlights` says what stands out in a record, by [fixed rules](../HIGHLIGHTS.md#the-rules) over what is stored. Changes
in it have the words and actions of `/changes`. `sources` lead to the data. `complete: false` means that something needed is gone, not that nothing else stood out.
A review covers the same thing in records of the same recipe up to 7 days away; `review.observation_id` names its own.

## Looking things up

`GET /v1/frequencies/{hz}` answers for every frequency, and `case` says how much is known: `messages`, `sound`,
`levels`, `unknown` or `out_of_range`. `…/levels` has its level over time, only from scans made like the newest one
in the window; `scans_left_out` counts the others. `gaps` names when the station could not look, and no point fills
one in. `GET /v1/observations/{id}/spectrum/outline` is a spectrum in at most 200 points that keep the highest and lowest bin,
and `null` is a hole. `…/snapshot` is a record [judged and ranked](../SNAPSHOT.md). `GET /v1/channels` has the [broadcasts that arrive here or are kept](../CHANNELS.md). `GET /v1/refresh` says [how current everything here is](../REFRESH.md), and what is `new`, `busier` than usual or `changed`: from the newest looks alone, with both numbers, and without a cause. `GET /v1/signals` ranks signals by level above the noise, each from the newest look, and `looked` names the ranges. `GET /v1/processing` has the steps behind each
record, with the numbers of the running program. [Samples](../LOOKUP.md). `GET /v1/library` has [methods](../LIBRARY.md), and `GET /v1/kinds` what to check in each kind. `GET /v1/visuals` names the [visuals](../VISUALS.md) that fit. `GET /v1/situation` says how things are, and `/v1/dashboard` [what the first page shows](../DASHBOARD.md), which the scope `arrange` may change. `/v1/place` is [where we are](../PLACE.md) and `…/around` what is near, only for the scope `locate`, like `/v1/people`, [who else shares it](../PEOPLE.md). `GET /v1/mesh` has what [other sources](../MESH.md) reported, which is never in a record, and compares it. `GET /v1/page` describes [the page](../ON_THE_PAGE.md), and `page` in a question says what is on it, which is not kept. `GET /v1/outputs` lists every [form of output](../OUTPUTS.md), with what this station can make now, and in `start` [how this login has it made](../START_FROM_A_SERVICE.md). Its `revision`, also `outputs_revision` in the status, goes up when that list changes, and `after` gives what is new.

## Connections and discussions

`GET /v1/admin/connections` lists the owner's [models](../MODELS.md); none is normal. `POST …/search` tries addresses, and `PUT …/{name}`
keeps one. A test answers `202` at once. `POST …/{name}/models` asks for the list, `PUT …/{name}/model` chooses. No `GET` connects.
`POST /v1/discussions` asks one, and `GET` follows it. With `act` a turn may have an `action`, which the caller [carries out](../DISCUSS.md#play-watch-stop-open). [What it says is no evidence](../DISCUSS.md), and has no event. A `409` has a [`reason`](../ASK_FROM_A_SERVICE.md#when-it-says-no). With `spoken` an answer has [`say`](../VOICE.md#over-the-api), which `…/questions/{number}/speech` reads aloud and nothing else. Only an owner turns on [searching the internet](../DISCUSS.md#let-it-search-the-internet), with `PUT /v1/admin/research`, and connects [tools of their own](../TOOL_SERVERS.md) under `/v1/admin/tool-servers`. `POST /v1/discussions/{id}/calls/{number}` sends a call that waits, once.

## Finder

`GET /v1/finder` lists known kinds of signals with a `recipe` each, best first. `q` takes words or a frequency. An
entry whose messages the station can read also has a `decoder`. [The finder](../FINDER.md) shows how to use it.

`reception` comes from the records of the last 7 days with the antenna in force.

| `state` | Meaning |
| --- | --- |
| `active` | Signals in the range in the newest look at it, at most 1 hour ago |
| `earlier` | Signals in an older look, or more than 1 hour ago |
| `nothing` | The whole range was looked at and nothing stood out. Not the same as nothing there |
| `not_checked` | Nobody looked at the whole range |

The recipes are not in `GET /v1/profiles`. Jobs and duties name them like any other. Only `look-closer` takes, and
needs, a `range` in the job: up to 200 whole MHz. The station picks its bins and sweeps. The station cannot recognize an
antenna: `assumed` is true until someone names it. Without `from_hz` and `to_hz` its range is not known.

## Estimates

`GET /v1/profiles/{id}/estimate` says what one scan would cost if it started now: time, storage, and by how much it
would delay the next duty. It reads the profile, the schedule and past runs, and never the receiver. `duration_basis`
is `measured` when the last finished run with the same settings supplied the time, and `modelled` when there was none.
Lists are newest first. `next_page_token` is absent on the last page.

## Events and cursors

Events are durable, ordered, and never renumbered. A cursor is opaque and names both the journal and the position.

- `after` omitted: start from the oldest retained event.
- `after` valid: events strictly after it. An empty page returns the same cursor.
- Cursor older than retention: `410 cursor_expired`, with `oldest_cursor` to resume from and `missed_events`, the
  number removed. The client records the gap.
- Cursor from another journal (replaced disk, other mode): `410 cursor_unknown_journal`.
- Replayed events are history. Consumers must not raise alerts for them again.

The station flushes each event to disk before serving it, so a power cut cannot make a cursor point at a different
event.

| Type | When | `data` |
| --- | --- | --- |
| `station.started`, `station.stopped` | Session begins, ends cleanly | `version`, `mode` |
| `coverage.gap` | Offline time was found | `reason`, `from`, `to` |
| `clock.regressed` | Wall clock went back; the outage length is unknown | `before`, `after` |
| `duty.registered`, `duty.updated`, `duty.retired` | The config or a caller changed a duty | `profile_id`, `cadence_seconds` |
| `duty.slots_missed` | A duty skipped slots | `count`, `first_slot`, `reason`: `station_offline`, `receiver_busy` or `emergency_stop` |
| `observation.recorded` | Evidence was stored | `profile_id` |
| `observation.rejected` | Evidence was refused as inconsistent | `detail` |
| `job.queued` | A commissioned job was accepted | `profile_id` |
| `job.declined`, `job.expired`, `job.failed` | A commissioned job ended that way | `reason` |
| `job.stopping`, `job.cancelled` | Any job was told to stop, or ended that way | `reason` |
| `job.interrupted` | Station stopped during a job | `reason` |
| `grant.minted`, `grant.revoked` | | `grant_id`, `scopes`, `profiles`, `max_jobs` |
| `client.enrolled`, `client.revoked`, `client.asked`, `client.trusted`, `client.searched` | The third: a [device](../DEVICES.md) shall report less, or no longer less. Then: root [trusts](../PHONE_REQUESTS.md) a phone or no longer, and a search for one began or ended | `name`, `kind`; or `asked_client_id`, the device, and `paused`, `pace_seconds`, `off`; or `trusted_client_id` and `trusted`; or `searched_client_id` and `change`: `began` or `ended`. Never where |
| `root.changed`, `root.unlocked`, `root.locked`, `root.refused` | How [root](#root) is proven changed; a login unlocked it, or locked it before its time; 5 wrong attempts in a row, and each 5 after that | `change`: `on`, `off`, `key_added`, `key_removed` or `codes_made`, and `key_id`; `way` and `until`; nothing; `attempts`. Never from where |
| `station.held`, `station.released` | Emergency stop, and its release | |
| `retention.changed`, `limits.changed` | The owner changed the policy, or the limits | the policy, or `size` and `own` |
| `recipe.saved`, `recipe.removed` | A custom recipe changed | `profile_id` |
| `ui.changed`, `refresh.changed`, `station.moved` | The page's settings changed; or how often the station [refreshes](../REFRESH.md) by itself; or someone said that it is at another place | `advanced_rf_controls`, `agent_looks_live`, `agent_name`, and `agent_voice` if someone chose one; or `every_seconds`; or `since`, and never the place |
| `dashboard.changed` | Someone [arranged the first page](../DASHBOARD.md), went back or reset it. No evidence | `action`: `set`, `back` or `reset`, `view_id` and `panels` if a view is shown |
| `place.shared`, `place.forgotten`, `people.asked`, `people.agreed`, `people.ended` | Someone began to share [where we are](../PLACE.md), or it was forgotten. A [link](../PEOPLE.md) was made, someone agreed, or it ended. Only for `locate` and `audit` | Never where or who. `person_id` for people, and `reason` when it ended: `stopped`, `ended_by_owner` or `time_over`. `reason` when forgotten: `requested` or `too_old` |
| `source.joined`, `source.left` | [Another source](../MESH.md) takes part, or it and its reports are gone | `source_id`, and `kind` when joined, `reason` when left: `requested` or `too_old`. Never where |
| `agent_access.changed`, `voice.changed` | An owner turned the [MCP endpoint](MCP.md), or [speech](../VOICE.md#turn-it-on), on or off | `mcp`, or `on` |
| `receiver.fault` | A fault began or changed, not each retry | `receiver_id`, `state`, `reason`, `detail` |
| `receiver.recovered` | First success after a fault | `receiver_id`, `hardware_serial` if it has one |
| `receiver.expected_changed` | A HackRF was accepted as the station's own | `expected_serial`, `previous_serial` if there was one |
| `hardware_defaults.changed` | The default gains for new profiles changed | the gains |
| `device.registered`, `device.removed`, `receiver.registered`, `receiver.removed`, `receiver.restarted` | Someone registered, changed or removed a remote or a [radio](../RECEIVERS.md), or restarted a HackRF | `device_id` or `receiver_id`, and `name` when registered. For a radio also `kind`, and `serial` if it has one, or `protected` on another computer |
| `connection.changed`, `research.changed` | Someone chose a model or its address, or an owner where the local agent [may search](../DISCUSS.md#let-it-search-the-internet) | `connection`, its name, and nothing else; or `services` |
| `tool_server.changed` | An owner registered, changed or removed a [tool server](../TOOL_SERVERS.md), or chose its tools | `tool_server`, its name, and `change`: `registered`, `removed` or `tools` |
| `interpretation.added`, `interpretation.removed` | Someone kept or removed an [interpretation](../INTERPRETATIONS.md) of a record | `interpretation_id`, and `author` when added. Not the text |
| `antenna.changed` | Someone named or described an antenna | `receiver_id`, `name`, and `kind`, `from_hz`, `to_hz` if known |
| `recording.deleted` | An owner deleted recorded sound or video | `kind`: `audio` or `video`, and `recording_id` or `video_id` |
| `highlight.reviewed`, `highlight.review_removed`, `channel.kept`, `channel.forgotten` | Someone marked a [highlight](#highlights), or took it back; or keeps a [channel](../CHANNELS.md) in the list, or no longer | `highlight_id`, and `kind` when reviewed, not the note; or `frequency_hz`, and `name` if it has one |
| `retention.pruned` | Retention removed records | counts per kind |

A successful commissioned job has no event of its own: `observation.recorded` names it.

An event about a commissioned job, a grant or a client carries `client_id`, `grant_id`, `agent_id`, `team_id` and `run_id` where they apply. Callers who may not see that job get the evidence and station events without these fields, and do not get its `job.*`, `grant.*`, `client.*` or `root.*` events. `missed_events` counts every removed event.

`duty.*`, `recipe.*`, `ui.changed`, `refresh.changed`, `station.moved`, `agent_access.changed`, `voice.changed`, `retention.changed`, `limits.changed`, `hardware_defaults.changed`,
`receiver.expected_changed`, `receiver.registered`, `receiver.removed`, `receiver.restarted`, `antenna.changed`, `connection.changed`, `research.changed`, `device.*`, `highlight.*`, `channel.*`, `recording.deleted`, `interpretation.*`, `tool_server.changed`, `dashboard.changed`, `place.*`, `people.*`, `source.*`, `station.held` and
`station.released` carry the `client_id` of whoever caused them over the API, or `owner` for the local socket. A
`duty.*` event without one came from the config file. A client with `audit` sees every event in full. [The log](../LOGS.md) (`/v1/logs`) is no evidence.

## Idempotency

`POST /v1/jobs` and `POST /v1/grants` require `Idempotency-Key`, scoped to the authenticated principal. Questions to a model may have one.

- Same key, same canonical request: `200` with the original resource.
- Same key, different request: `409 idempotency_conflict`.
- Same key, a request that was declined: `422` again, with the same reason.
- Keys are kept at least as long as the job, grant or discussion they created.
- Refusals that create nothing (`400`, `401`, `403`, `429`) do not use up the key.
- A repeated mint does not repeat the token. If the first reply was lost, revoke the grant and mint another under a
  new key.

## Jobs

```
queued -> running -> succeeded | failed
queued -> cancelled | expired            (expired: start_within_seconds passed)
running -> stopping -> cancelled
running | stopping -> interrupted        (station stopped or lost power)
declined                                 (never queued; carries a reason)
```

Standing duties create jobs too, with `kind: standing_duty`. Nothing preempts a running job silently. Only a step of a [refresh](../REFRESH.md), a job with a `refresh_id`, gives way to any other commissioned job: it is `cancelled` with `made_way`, keeps nothing, and is done again later.
- A radio does one reception at a time: one observation, or [public broadcasts that lie close together](../SEVERAL_BROADCASTS.md). With `make_room` it is tuned anew for the television channel beside one of the same caller. `television.interrupted` has that gap. The next is whoever has waited longest for one that is free: a duty since its slot,
  a commissioned job since its request. A tie goes to the duty, in config order, and then to the job accepted first.
- `start_within_seconds: 0` means now or not at all.
- Queued jobs survive a restart. Their deadline does not move. Jobs of another caller answer `404`, not `403`.
- Cancelling a job that is already `stopping` or `cancelled` returns it unchanged. Any other finished job answers
  `409 invalid_state`.

| Reason | On a job that is | Meaning |
| --- | --- | --- |
| `receiver_busy` | `declined` | `start_within_seconds` was 0 and no radio that may do it is free |
| `queue_full` | `declined` | As many jobs of this caller, or in total, as the [limits](../LIMITS.md) allow, normally 16 and 64, are already waiting |
| `emergency_stop` | `declined`, `cancelled` | The owner is holding the receiver |
| `follow_up_too_deep` | `declined` | Too many jobs in a row [led to it](../INTERPRETATIONS.md#how-long-a-chain-may-be). Owners may go on |
| `adapter_unavailable` | `declined` | No radio of this station, or not the named one, can run the profile's class |
| `start_deadline_passed` | `expired` | It could not start within `start_within_seconds` |
| `cancel_requested`, `made_way`, `round_ended` | `cancelled` | Someone who may cancel it did; or it was a step of a refresh that gave way, or that ended |
| `grant_revoked`, `client_revoked`, `grant_expired` | `cancelled` | The permission behind it ended |
| `profile_unavailable`, `override_not_allowed` | `cancelled` | The config changed while it waited |

## Live sessions

A job with `live: true` runs until someone ends it. Everything else about jobs applies.
- `GET /v1/jobs/{id}/live` sends one JSON object per line: `status` first and then every second, `spectrum`,
  `audio`, `video`, `aircraft`, `ships` or `devices`, and one `end`. Ignore types you do not know. It starts nothing.
- A watcher who is too slow loses messages. `skipped` counts them. Nobody else is slowed.
- `POST /v1/jobs/{id}/finish` ends it and keeps what was measured. `cancel`, a revocation and the emergency stop
  keep nothing. Finishing one that still waits cancels it.
- It also ends, and is kept, when nobody who may finish it is watching any more, at the station's limit, when its
  grant expires, and when the station stops. The job then says why.
- Duties wait, run once afterwards and report the slots they missed.

| Reason of a `succeeded` live job | It ended because |
| --- | --- |
| `live_finished` | Someone finished it |
| `live_unattended` | Its watchers left, or none came |
| `live_time_limit` | It reached the limit `live_session_seconds` |
| `grant_expired`, `station_stopping` | Its grant or the station ended |

### Sound

Only a `broadcast_audio` profile makes sound, and only of FM radio and NOAA weather radio. Every other frequency is
`400`, for the owner too. `tune` replaces its frequency for one job. A timed job records `seconds`. A live one
records while `PUT /v1/jobs/{id}/recording` is on, up to 10 minutes or the [limit](../LIMITS.md). A failed session keeps no sound.

`sound` of a type in `GET /v1/bands` says whether the station can play it, and if not, why. `station_heard: false` means
that it is probably only static. `dropouts` counts how often the receiver lost samples, and is absent if it cannot tell.
The gaps are not filled.

### Television

Only a `broadcast_tv` profile makes [video](../TELEVISION.md), and only of the channels 2 to 36. `tune` works as for sound, with any frequency of
the channel, and `program` chooses one of its programs. A live one records up to 5 minutes or the [limit](../LIMITS.md). `television` in the record says
what the channel sent; `received: false` is not “no television”. What is encrypted stays closed. An `iss_sstv` profile makes
[pictures](../PICTURES.md) of the space station on 437.55 and 145.8 MHz, and never sound. Without `pictures` in a record nobody looked.

## Recipes

`GET /v1/profiles` lists every recipe with its `source`: `config` or `api`. An `admin` operation saves and deletes
the `api` ones. A recipe that a standing duty or a waiting job uses cannot change: `409 invalid_state`. Save it
under another ID. So a baseline never changes silently, and an accepted job runs what was accepted.

`POST /v1/me/secret` swaps a [one-time code](../CLIENTS.md#a-code-that-works-once) for a secret. `GET /v1/me` tells a caller its own kind, scopes, recipes and attribution. For an agent, `grant` also says when its
access ends and how many scans it used. `ui` in the configuration only shows and hides controls. The station
enforces `policy`. `PUT /v1/admin/agent-access` turns MCP on or off at once, until `mcp.enabled` changes in the config.
`last_used_at` of a client is absent if it was not used since the station started.

## Root

`GET /v1/root` says whether an owner's rights have to be unlocked. If so, every login of an owner over the network gets `root_needed` for what is for owners only, until it sends the token of `POST /v1/root/unlock` as `AetherRF-Root`. `POST /v1/root/challenge` has what a key signs, and `POST /v1/root/lock` ends it. A login of another kind acts as an owner while it is unlocked. Under `/v1/admin/root` an unlocked login, or the socket, changes how it is proven. [Samples](../ROOT.md#over-the-api).

## Emergency stop

`POST /v1/admin/emergency-stop` stops the running job, holds every duty and waiting job, and declines new ones.
`hold` in `GET /v1/station` shows it. It survives a restart and ends only with `DELETE`. Waiting jobs keep their
deadlines, so most expire. Both calls can be repeated safely. If the journal cannot record the stop, the receiver
stops anyway and the call answers `500`.

## Duties

`source: config` duties belong to the config file, and the API cannot change them. `source: api` duties are managed
through the admin operations, survive restarts, and are retired at startup if their profile has left the config.
After an outage a duty runs once and reports how many slots it missed. It does not catch up.

## Retention and limits

Only an owner may change them. `PUT /v1/admin/retention` applies from the next cleanup, and `PUT /v1/admin/limits` to the next answer and
job. Both survive a restart, until someone changes the same in the config file: the latest change wins. Sound and video each have a limit on
their age and one on their total size. A request without these or `discussions_seconds` keeps them. `GET /v1/limits` lists every [limit](../LIMITS.md).

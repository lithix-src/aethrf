# MCP contract

How agents use the station through the Model Context Protocol. Back to the
[README](../../README.md). To connect one, follow
[Connect and run an agent](../workflows/AGENTS.md).

The files in [`api/mcp/`](../../api/mcp/shared.yaml) define every tool: its description, what
it needs, and the schemas of its input and output. The station serves exactly these files. This
document explains what a schema cannot carry.

## Transport

| | |
| --- | --- |
| Address | `/mcp` on the [network port](../CONFIGURATION.md#network), next to the API |
| Switch | [`mcp.enabled`](../CONFIGURATION.md#agents-mcp), off by default, or `PUT /v1/admin/agent-access` by an owner, at once. Off means `404`, like any unknown path |
| Protocol | Streamable HTTP, version `2026-07-28`. Clients of `2025-11-25` and earlier that send `initialize` work too |
| Sessions | None. Every request stands alone, and the station keeps nothing between two calls |
| Answers | One JSON object. There are no notifications and no `GET` stream |
| Offered | Tools. No prompts, resources, sampling or elicitation |

The owner's local socket has no MCP endpoint, because everyone who opens it is the owner.

## Who may do what

Every request needs `Authorization: Bearer <credential>`: a grant token, or the secret of an
enrolled client. These are the credentials of the API, with the rules of the
[authority matrix](AUTH_MATRIX.md). A tool sends a request to the API with the caller's
credential, inside the station. So scopes, profiles, budgets, queue, idempotency, attribution
and events are the same, and a tool cannot do what the API refuses.

- `tools/list` holds the tools that the credential's scopes allow, and may differ between two
  credentials. Calling another one gives the tool error `forbidden`.
- A missing, expired or revoked credential gets HTTP `401`, for any request.
- A request with an `Origin` header gets `403`. Web pages have no business here.
- The station does not offer the OAuth login that MCP describes as optional. Give the client the
  credential as a header. A client that can only log in through OAuth cannot connect.

## Tools

| Tool | Needs | API operation behind it |
| --- | --- | --- |
| `aetherrf_get_status` | `observe` | `GET /v1/station`, `/v1/receivers`, `/v1/me`, `/v1/jobs`, `/v1/duties` |
| `aetherrf_list_profiles` | `observe` | `GET /v1/profiles`, `/v1/duties`, `/v1/me` |
| `aetherrf_estimate_scan` | `observe` | `GET /v1/profiles/{id}/estimate` |
| `aetherrf_read_observations` | `observe` | `GET /v1/observations`, `/v1/observations/{id}`, `/v1/observations/{id}/aircraft`, `/v1/observations/{id}/ships`, `/v1/observations/{id}/devices`, `/v1/observations/{id}/highlights` |
| `aetherrf_read_changes` | `observe` | `GET /v1/observations/{id}/changes` |
| `aetherrf_read_coverage` | `observe` | `GET /v1/coverage` |
| `aetherrf_read_events` | `observe` | `GET /v1/events` |
| `aetherrf_read_jobs` | `observe` | `GET /v1/jobs`, `/v1/jobs/{id}` |
| `aetherrf_read_bands` | `observe` | `GET /v1/bands` |
| `aetherrf_find_signals` | `observe` | `GET /v1/finder` |
| `aetherrf_explain_frequency` | `observe` | `GET /v1/frequencies/{hz}` |
| `aetherrf_read_spectrum` | `observe` | `GET /v1/observations/{id}/spectrum/outline` |
| `aetherrf_list_channels` | `observe` | `GET /v1/channels` |
| `aetherrf_read_refresh` | `observe` | `GET /v1/refresh` |
| `aetherrf_read_signals` | `observe` | `GET /v1/signals` |
| `aetherrf_read_history` | `observe` | `GET /v1/frequencies/{hz}/levels` |
| `aetherrf_read_processing` | `observe` | `GET /v1/processing` |
| `aetherrf_read_limits` | `observe` | `GET /v1/limits`. Changing them is for owners, and no tool |
| `aetherrf_read_library` | `observe` | `GET /v1/library`, `/v1/library/{id}`, `/v1/kinds`, `/v1/kinds/{id}` |
| `aetherrf_read_snapshot` | `observe` | `GET /v1/observations/{id}/snapshot` |
| `aetherrf_read_interpretations` | `observe` | `GET /v1/observations/{id}/interpretations`. The station's own model does not get it |
| `aetherrf_show_visual` | `observe` | `GET /v1/visuals` |
| `aetherrf_list_outputs` | `observe` | `GET /v1/outputs` |
| `aetherrf_check_together` | `observe` | `GET /v1/together` |
| `aetherrf_read_logs` | `observe` | `GET /v1/logs/problems`, `/v1/logs` |
| `aetherrf_describe_page` | `observe` | `GET /v1/page`. What the page can show and do. Not what one person looks at |
| `aetherrf_read_surroundings` | `locate` | `GET /v1/place/around`, without coordinates. The [distance and direction](../PLACE.md#as-an-agent) of what is near |
| `aetherrf_read_mesh` | `observe` | `GET /v1/mesh`, without places. What [other sources](../MESH.md#as-an-agent) found, compared with the station, or `source_id` alone |
| `aetherrf_set_dashboard_view` | `arrange` | `PUT` and `DELETE /v1/dashboard/view`, `POST /v1/dashboard/back`. It changes the first page and starts nothing |
| `aetherrf_add_interpretation` | `submit` | `POST /v1/observations/{id}/interpretations`. It starts nothing |
| `aetherrf_submit_scan` | `submit` | `POST /v1/jobs` |
| `aetherrf_refresh` | `submit` | `POST /v1/refresh`, without `moved` |
| `aetherrf_cancel_scan` | `cancel` | `POST /v1/jobs/{id}/cancel` |
| `aetherrf_read_settings` | `audit` | `GET /v1/admin/…` |
| `aetherrf_set_duty`, `aetherrf_remove_duty` | `manage` | `/v1/admin/duties/{id}` |
| `aetherrf_save_profile`, `aetherrf_remove_profile` | `manage` | `/v1/admin/profiles/{id}` |
| `aetherrf_set_hardware_defaults` | `manage` | `PUT /v1/admin/hardware-defaults` |
| `aetherrf_accept_receiver` | `manage` | `PUT /v1/admin/receiver` |
| `aetherrf_set_page_settings` | `manage` | `PUT /v1/admin/ui-settings` |
| `aetherrf_set_antenna` | `manage` | `PUT /v1/admin/antenna` |

Only `aetherrf_submit_scan` and `aetherrf_refresh` can lead to a new observation. A new duty does so as well, on its
schedule. Every tool that needs `observe`, `locate` or `audit` only reads, and says so with `readOnlyHint`.

### Not tools, on purpose

| What | Why | Instead |
| --- | --- | --- |
| Minting and revoking grants | The token would pass through a model | The broker uses `POST /v1/grants` |
| Enrolling clients, emergency stop | Only owners may | The page, `task access:enroll`, `task station:hold` |
| Marking a highlight as reviewed | An agent could hide something from people | The page, or [`…/review`](../HIGHLIGHTS.md#over-the-api) |
| Deleting a recording | Only owners may, and it cannot be undone | The page, or [`DELETE /v1/admin/recordings/{id}`](../RECORDINGS.md#over-the-api) |
| Changing how long records are kept | Only owners may, because a shorter limit deletes evidence for good | The page, or `PUT /v1/admin/retention` |
| Registering radios | Someone has to be at the radio to connect it and its antenna | The page, or [`PUT /v1/admin/receivers/{id}`](../RECEIVERS.md) |
| Live sessions | They need an open stream | [`/v1/jobs/{id}/live`](CONTRACT.md#live-sessions), with the scope `live` |
| Whole spectra, diffs and sound | Too big for a model, or nothing that it can hear. `aetherrf_read_spectrum` has the outline | `/v1/observations/{id}/spectrum`, `/diff`, `/v1/recordings/{id}/audio` |

## Answers

`structuredContent` follows the tool's `outputSchema`. The text content is the same JSON, for
clients that read only text. Long lists are cut, and a total says how many there were.

`next_actions` lists what makes sense next: a tool, arguments that are ready to use, and why. It
names only tools that the caller may use. The station never carries them out by itself.

### Whose turn it is

`aetherrf_get_status` says in `receiver.held_by`:

| Value | The receiver is |
| --- | --- |
| `nobody` | Free. A duty or a waiting job may still start first |
| `refresh` | As good as free: a step of a [refresh](../REFRESH.md) runs, which stops at once for your scan |
| `you`, `your_run` | Busy with your scan, or with one of another agent in your run |
| `standing_duty` | Busy with a duty. Only callers with `audit` can tell this from `other` |
| `other` | Busy with someone else's work. `job_id` is there only if you may see that job |
| `owner_stop` | Stopped by the owner. Scans are declined until the owner releases it |

This is about the first radio, `main`. With [several](../RECEIVERS.md), `receivers` says for each whether it is `free`, and
`receiver_id` chooses one for a scan. Without it, the station takes the first free one that can do the scan.

`you.scans_left` and `you.access_ends_at` say how much of a grant is left.

### Waiting for a scan

`aetherrf_read_jobs` with `job_id` and `wait_seconds` answers when the job ends, or after at
most 20 seconds with the state it is in. Ending the call does not end the job.

## Errors

A refused call is a tool result with `isError: true`. Its text is JSON:

```json
{"error": {"code": "budget_exhausted", "detail": "…", "advice": "Ask whoever gave you access for a new grant.", "retry": "no"}, "next_actions": []}
```

`code` and `reason` are those of the [API](CONTRACT.md#errors), and `rate_limited`.

| `retry` | Do |
| --- | --- |
| `no` | Do not repeat the call. Something else has to change first |
| `fix_arguments` | Correct the arguments and call again |
| `same_arguments` | Call again exactly like this, with the same `idempotency_key`. Never scans twice |
| `later` | Wait, then try again. For a scan, with a new `idempotency_key` |

`cursor_expired` and `cursor_unknown_journal` add `oldest_cursor` and `missed_events`.

A credential has 120 tool calls a minute, and up to 30 at once. More are `rate_limited`.

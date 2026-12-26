# Operate a station

What the owner does, from the first start to an upgrade. Back to the [README](../../README.md).
Most of it is also in the [web page](../UI.md), under Settings and Station health.

## Start

1. Windows only: [hand the HackRF to WSL](../WINDOWS_WSL.md#each-time).
2. `task usb:check` prints the board and its firmware.
3. `task up` builds and starts the station. `task ui` prints your sign-in link.
4. `task status` says how it is. `receiver.state: ok` means that a scan has worked.

The antenna decides what you can hear. [Name yours, and check what it
receives](../FINDER.md#check-what-you-can-receive). Amplifier and antenna power stay off unless you turn
them on in a recipe.

## Look after it

| How often | Do |
| --- | --- |
| Sometimes | Look at Station health, or `task status`. `error` or `unavailable` says why, and what to do |
| Before an upgrade | `task station:backup` |
| When access changes | `task access:list`, and `task access:revoke -- cli_…` for logins that nobody uses |

To watch from a script, give it a login with the level `read`:

<!-- sample, prints "ok" -->
```sh
curl -s $AETHERRF/v1/station -H "Authorization: Bearer $TOKEN" |
  jq -r '"\(.mode) \(.receiver.state) \(.receiver.detail // "")"'
```

`GET /v1/health` answers without a login, and says only that the program runs.

## Change what it watches

Recipes and duties of `config/station.yaml` change there, followed by `task up`. Others can be
changed while it runs, in the page under Recipes, over the API, or by an agent
(`aetherrf_save_profile`, `aetherrf_set_duty`). That needs the scope `manage`:

```sh
task access:enroll -- --name helper --kind standalone --level manage
export MANAGER_SECRET=...   # the secret it printed
```

<!-- sample, prints "airband-watch" -->
```sh
curl -s -X PUT $AETHERRF/v1/admin/profiles/airband -H "Authorization: Bearer $MANAGER_SECRET" -d '{
  "title": "Aircraft voice band", "class": "spectrum_sweep", "max_duration_seconds": 30,
  "spectrum_sweep": {"start_hz": 118000000, "stop_hz": 137000000, "bin_width_hz": 25000, "sweeps": 5,
    "gains": {"lna_gain_db": 16, "vga_gain_db": 20, "amp_enabled": false, "bias_tee_enabled": false}}}' | jq -c '{id, source}'
curl -s -X PUT $AETHERRF/v1/admin/duties/airband-watch -H "Authorization: Bearer $MANAGER_SECRET" \
  -d '{"profile_id":"airband","cadence_seconds":900}' | jq '{id, profile_id, next_due_at}'
```

This sees that someone transmits, and never what they say. A recipe that a duty uses cannot
change, so that old and new scans stay comparable. Remove the duty first, or use another ID:

<!-- sample, prints "204" -->
```sh
curl -s -X DELETE $AETHERRF/v1/admin/duties/airband-watch -H "Authorization: Bearer $MANAGER_SECRET" -w '%{http_code}\n'
```

## Decide what is kept

**This deletes.** Data older than a new, shorter limit goes at the next cleanup and does not
come back. Read what is in force, change it, and send it whole:

<!-- sample, prints "15552000" -->
```sh
curl -s $AETHERRF/v1/admin/retention -H "Authorization: Bearer $MANAGER_SECRET" | jq '.events_seconds = 180*86400' > retention.json
curl -s -X PUT $AETHERRF/v1/admin/retention -H "Authorization: Bearer $MANAGER_SECRET" -d @retention.json | jq .
```

[Retention](../CONFIGURATION.md#retention) explains each limit and what it costs in space.

## Let others in

1. [Open the port](../CLIENTS.md#1-open-the-port), if it is closed.
2. Choose the lowest [level](../specs/AUTH_MATRIX.md#permission-levels) that is enough, and
   enroll the client: `task access:enroll -- --name x --kind standalone --level read`.
3. To let it scan with the [finder's](../FINDER.md#allow-it) recipes too, list every recipe it may use:
   `--profiles fm_baseline,listen,finder`.
4. For AI agents, also turn on [MCP](AGENTS.md#1-turn-mcp-on).

Who did what is in the events, for every login with `audit`:

<!-- sample, prints "helper" -->
```sh
curl -s "$AETHERRF/v1/events?limit=500" -H "Authorization: Bearer $MANAGER_SECRET" |
  jq -r '.events[] | select(.client_id) | "\(.occurred_at) \(.type) \(.client_id)"' | tail -n 5
curl -s $AETHERRF/v1/admin/clients -H "Authorization: Bearer $MANAGER_SECRET" | jq -r '.clients[] | "\(.id) \(.name) \(.state)"'
```

## Stop everything

`task station:hold` stops the receiver at once and keeps it stopped, also after a restart.
`task station:release` ends that. Both work without the network. No client or agent can do
either.

## When something is wrong

| Station health says | Usual cause |
| --- | --- |
| `device_not_found`, `usb_disconnected` | Cable or power. On Windows, [attach it again](../WINDOWS_WSL.md#each-time) |
| `device_busy`, `access_denied` | Another program has it, or the udev rule is missing |
| `device_identity_mismatch` | Another HackRF is connected. Accept it in the page, or connect the old one |
| `firmware_too_old` | [Update it](../WINDOWS_WSL.md#update-old-firmware) |

The timeline shows the gap as what it was. [All faults](../specs/HARDWARE_ADAPTER.md#pre-flight-checks).
`task station:logs` follows the log.

## Upgrade, back up, remove

See [Deployment](../DEPLOYMENT.md#data). In short: `task station:backup`, `git pull`, `task up`.

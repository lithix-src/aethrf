# Operate a station

What the owner does, from the first start to an upgrade. Back to the [README](../../README.md).
Most of it is also in the [web page](../UI.md), under Settings and Station health.

## Start

The [install script](../INSTALL.md) does all of this, and also updates. By hand, with [Task](../TASKS.md):

1. Windows only: [hand the HackRF to WSL](../WINDOWS_WSL.md#each-time).
2. `task usb:check` prints the board and its firmware.
3. `task up` builds and starts the station. `task ui` prints your sign-in link.
4. `task status` says how it is. Wait for `receiver.state: ok`: it means that a scan has worked.
   Anything else: [find the reason](#when-something-is-wrong).

The antenna decides what you can hear. [Name yours, and check what it
receives](../FINDER.md#check-what-you-can-receive). Amplifier and antenna power stay off unless you turn
them on in a recipe.

## Look after it

| How often | Do |
| --- | --- |
| Sometimes | Look at Station health, or `task status`. `error` or `unavailable` says why, and what to do |
| When you want to keep the records whatever happens | `task station:backup`. Nothing copies them [by itself](../DEPLOYMENT.md#data) |
| When access changes | `task access:list`, and `task access:revoke -- cli_…` for logins that nobody uses. The page shows under Agents when each was last used |

To watch from a script, give it a login that can only read:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name watcher --kind standalone --level read
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...            # the secret it printed
```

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

<!-- login, sets MANAGER_SECRET -->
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
come back. So only you can change the limits, not an agent or a login with the level `manage` or
`full`. Use the page, under Settings, or the API with a login of your own:

<!-- login, sets OWNER_SECRET -->
```sh
task access:enroll -- --name me --kind owner
export OWNER_SECRET=...     # the secret it printed
```

Read what is in force, change it, and send it whole:

<!-- sample, prints "15552000" -->
```sh
curl -s $AETHERRF/v1/admin/retention -H "Authorization: Bearer $OWNER_SECRET" | jq '.events_seconds = 180*86400' > retention.json
curl -s -X PUT $AETHERRF/v1/admin/retention -H "Authorization: Bearer $OWNER_SECRET" -d @retention.json | jq .
```

[Retention](../CONFIGURATION.md#retention) explains each limit and what it costs in space.

## Let others in

1. [Open the port](../CLIENTS.md#1-open-the-port), if it is closed.
2. Choose the lowest [level](../specs/AUTH_MATRIX.md#permission-levels) that is enough, and
   enroll the client: `task access:enroll -- --name x --kind standalone --level read`.
3. To let it scan with the [finder's](../FINDER.md#allow-it) recipes too, list every recipe it may use:
   `--profiles fm_baseline,listen,finder`.
4. For AI agents, open **Agents** on the page instead. It turns agent access on, makes the login and gives
   you the [setup to paste](../UI.md#agents). Without the page: [turn MCP on](AGENTS.md#1-turn-mcp-on).

[Manage agents and your own model](MANAGE.md) has the rest: change what someone may do, pause agents, or end access.
A model of your own is not a login. [Set it up](../MODELS.md) under Settings, Models. Only you can say where it is.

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

Run `task status`, or open Station health. Look up `receiver.reason`:

| Reason | Do |
| --- | --- |
| `device_not_found`, `usb_disconnected` | Check cable and power. On Windows, [attach it again](../WINDOWS_WSL.md#each-time). With a PortaPack, choose HackRF mode |
| `device_busy` | Close the other program that uses the HackRF |
| `access_denied` | Without Docker: install the udev rule (`sudo apt install hackrf`), add the service's user to `plugdev`, and plug the board in again. In the container this should not happen: run `task down`, then `task usb:check` |
| `device_identity_mismatch` | Connect the old board, or accept the new one in Station health |
| `device_ambiguous` | Unplug all but the one that the station should use |
| `firmware_too_old` | [Update it](../WINDOWS_WSL.md#update-old-firmware) |
| `tool_missing`, `adapter_unavailable` | Run `task up` to build the image again. Without Docker, install the program that `detail` names |
| `source_unreachable`, `network_too_slow`, `address_not_private` | Only of a radio [on another computer](../RECEIVERS.md#on-another-computer): check `rtl_tcp` there, and the network |
| `source_not_trusted` | Something else answers at the address of a radio with a key: check that `share-radio` runs there, and [its key](../RECEIVERS.md#on-another-computer) |
| Any other | Read `detail`, then `task station:problems`. [Restart the HackRF](../RECEIVERS.md#restart-a-hackrf), or unplug it and plug it in again |
| None, but everything is noise | [Restart the HackRF](../RECEIVERS.md#restart-a-hackrf), then check the antenna |

For anything else, such as a missing record, a login or the model, `task station:problems` lists what went wrong in the last 24 hours
with what to do. Your agents and the local agent can [read the same](../LOGS.md).

The station keeps trying, so it needs no restart afterwards. The timeline shows the gap as what
it was. [What each fault means](../specs/HARDWARE_ADAPTER.md#receiver-interface).

## Upgrade, back up, remove

1. Read “Upgrading” in the [changelog](../../CHANGELOG.md), and in the [notes](../../changes/README.md) if you
   run `main`.
2. Get the new version and start it. The records stay where they are, and are copied first only
   [if you asked for it](../DEPLOYMENT.md#data). Both ways [remove the image and build cache of the version before](../DEPLOYMENT.md#disk-space). Choose one:

   | You want | Run |
   | --- | --- |
   | A released version | The commands in [Run a certain version](../RELEASES.md#run-a-certain-version) |
   | The newest state of `main` | `task update` ([what it does](../DEPLOYMENT.md#upgrade)) |

3. `task status` shows the new `version`, and `receiver.state: ok` after the first scan.

If it went wrong and you have a copy, [go back](../DEPLOYMENT.md#restore-a-backup). `task down` stops the station and
keeps its data. [Deployment](../DEPLOYMENT.md#data) says how to delete that too.

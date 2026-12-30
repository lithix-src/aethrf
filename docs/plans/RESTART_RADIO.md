# Plan: restart a HackRF without unplugging it

Part of [work package 14](WP14.md). Back to the [README](../../README.md).

On 2026-12-30 a real HackRF lost every signal below 2 GHz twice. Restarting it brought them back the first time. Until now that
meant unplugging it. The [likely cause](../specs/HARDWARE_ADAPTER.md#hackrf_sweep-facts) is avoided, but it is not proven,
and other faults may need a restart too.

## What it does

`POST /v1/admin/receivers/{receiver_id}/restart`, and a button under Settings, Radios.

| Question | Decision | Why |
| --- | --- | --- |
| Who may? | Owners, and logins with `manage`. No agent | It is like changing a radio, and can end what others wait for |
| When? | Only while the radio does nothing, else `409` | Nothing that runs is ended silently |
| During an emergency stop? | No, `409` | Nothing starts then, whatever it is |
| Which radios? | A HackRF whose serial the station knows. No RTL-SDR, none on another computer | `hackrf_reset()` is the only such command that we have, and it must reach the right board |
| How long? | The answer comes when the board is back, at most after 15 s | Browsers and the station's port wait for 20 s and 30 s |
| And if it does not come back? | `came_back: false` with the fault's own words, such as the command for usbipd | The next observation reports the fault as always |
| Automatically? | Not yet | A scan cannot tell a deaf radio from a loose antenna |

Jobs and duties wait meanwhile. The event `receiver.restarted` names who did it. No migration, no new form of output.

## How

`aetherrf-rx -d SERIAL -r` calls `hackrf_reset()` and nothing else. The adapter then watches the list of USB devices, without
opening any, until the board left it and came back, and checks it with `hackrf_info` as before its first observation.

On Windows, the board leaves WSL for a moment. `usbipd attach --auto-attach` uses
[a helper](https://github.com/andrewleech/usbip-auto-attach) that attaches it again, if its window is still open. That is
read in its description, and **not tried**.

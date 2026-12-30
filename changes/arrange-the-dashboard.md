# Agents arrange the dashboard

## Added

- **[Arrange the dashboard](../docs/DASHBOARD.md).** The first page can show one to three panels in place of the usual ones: a spectrum,
  a waterfall, a player, a map, what lives at a frequency, or the situation board. You choose them with **Situation board** or by asking
  the local agent, such as “put the planes next to the FM band”. **Previous view** and **Reset view** lead back, and so do these words.
- **Situation board**: warnings, the usual signals, aircraft and ships, the receiver and outages in five lines. “Not known” is said where
  nobody looked. Also as `GET /v1/situation`.
- Connected agents get the tool `aetherrf_set_dashboard_view`, if an owner gives them the new scope `arrange`. No permission level has it.
  An agent only points at what the station has, and cannot send a value or a text.
- `GET /v1/dashboard`, `PUT` and `DELETE /v1/dashboard/view`, `POST /v1/dashboard/back` and `GET /v1/dashboard/changes`, which has every
  change with who made it. The event `dashboard.changed`, and `dashboard_view_id` in the status.

## Changed

- On the first page the bar with **Emergency stop** stays in sight. On a wide screen the card **Receiver** does too. It also says what
  plays, and has a switch for whether the local agent may start scans, the same as the box at the chat.

## Upgrading

- The journal gets a new format at the first start.
- Logins do not have `arrange` yet. An owner always has it.

## Handoff

Passed on the final code: lint without a finding, every test with the race detector (466 of them in `tests/scenario`), the
configuration check, and all 190 browser tests. The radio and the model were scripted. No HackRF was connected.

- Scenario BN has its tests in `tests/scenario/bn_*_test.go` and `tests/ui/specs/dashboard.spec.js`.
- Changed earlier tests: the authority matrices have the new operations and callers. `tests/docs/outputs_test.go` lists the new operations
  as no outputs, with the reasons.

### Not verified

- Which panels qwen3.5:9b chooses. The smaller qwen3.5:4b was asked five questions, each once, outside of a station and with its rules and
  tools: three views fit, a question about a waterfall got a waterfall, and a plain question left the page alone.
- Anything of it with data from a radio.

### Open edge cases

- There is one view for the whole station, so two people cannot have different ones, except that each page can leave it.
- The station cannot measure its power supply. The situation board only says when it went off without a shutdown.
- Talking with the station is a work package of its own. The card **Receiver** has an empty place for it.

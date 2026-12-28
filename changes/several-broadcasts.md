# Several broadcasts at once

## Added

- **At the same time** on the **Live** page: more FM stations that lie close to the one you hear, or more programs of the television
  channel that you watch. They play small and silent, and one click lets one change places with the main one. Each can be stopped by
  itself and has a record of its own. [What fits](../docs/SEVERAL_BROADCASTS.md).
- `GET /v1/together` and the tool `aetherrf_check_together`: which broadcasts can play at the same time now, in which order, on which
  radio, and why not.
- `reception_id` in jobs and records that one radio received together, and as a filter of `GET /v1/observations` and
  `aetherrf_read_observations`.
- `receiving` for a radio in the status and in `GET /v1/receivers`: the range in which others can join. The
  [list of outputs](../docs/OUTPUTS.md) has a new revision that points to all of this.

## Changed

- A requested broadcast that lies close to one that plays now starts at once, where it used to wait until the radio was free.
- The limit `decoders_at_once` counts each broadcast, also of one radio. With the size **Small** nothing plays beside another.
- `dropouts` is absent for a broadcast that joined others or ended before them, because the station cannot know it then.

## Upgrading

- The journal gets a new format when the station starts, so an earlier version cannot open it afterwards. Run `task station:backup`
  first. Nothing else is needed.

## Handoff

Scenario BE in `tests/scenario/be_*_test.go`, `tests/ui/specs/beside.spec.js`, and `internal/receiver/hackrf/reception_test.go`, where a
stand-in for `aetherrf-rx` sends made-up samples to several broadcasts at once. All tests passed with the race detector on Linux x86-64, as did the 162 page tests and lint. No radio was connected.
`tools/race/run.sh` gives a package 20 minutes, because reading made-up television takes almost 10. One sample of `docs/OUTPUTS.md` could
stop early and was mended.

Two earlier tests know one more tool now: the number of tools in `o_mcp_clients_test.go`, and arguments for it in `o_mcp_test.go`.
No other earlier test was changed.

### Not verified

- Anything with a radio: whether two real stations play cleanly side by side, and how many broadcasts a computer can decode at once.
- The owner measured on 2026-12-28 that USB through WSL lost nothing at 8, 16 and 20 million samples a second, ten seconds each.

### Open edge cases

- If one video program hangs without ending, the other broadcasts of that radio wait for it until its job is stopped.
- Two people who watch the same program get two videos of it, which costs twice the work.
- Stopping the main broadcast in the page moves the next one to its place, and does not show the card with the saved record.

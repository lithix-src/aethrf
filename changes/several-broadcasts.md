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

The journal gets a new format when the station starts, so an earlier version cannot open it afterwards. Run `task station:backup` first.
Nothing else is needed.

## Handoff

HANDOFF-TEXT

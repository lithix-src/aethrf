# Find a recording at once, and delete it

## Added

- **Stop, save and open it** appears after **Stop recording**, for sound and television. Before, a recording could be seen only after
  the whole live session ended, and the page did not lead there. See [Recordings](../docs/RECORDINGS.md).
- **Delete** beside every recording in its record, for owners. The sound or video is gone for good, and the record stays.
  Over the API: `DELETE /v1/admin/recordings/{recording_id}` and `DELETE /v1/admin/videos/{video_id}`.
- The event `recording.deleted`, so that a service can delete its copy. The [list of outputs](../docs/OUTPUTS.md) has revision 12.

## Changed

- `state` of a recording can be `deleted`, and `playback.reason` and the `410` of its file `audio_deleted` or `video_deleted`.
  `expired` still means that retention removed it.

## Upgrading

- The journal gets two new columns at the first start. Run `task station:backup` first.
- A client that knows only `available` and `expired` should treat every other state as not available.

## Handoff

[Plan](../docs/plans/WP15.md#finding-and-deleting-recordings-how), scenario BI in `tests/scenario/bi_delete_test.go` and
`tests/ui/specs/recording.spec.js`. On Linux x86-64, 2026-12-30, with
no radio connected: lint, all 451 scenarios with the race detector, the samples in the documents and all 180 browser tests pass.

`TestTogether_TheRadioMovesForASecondChannel` failed there with the race detector, also alone: the computer was too slow to read two
channels in time (`TooSlow`). It passes without the race detector, and nothing that it uses was changed. All other tests pass.
The scenarios now run in eight parts, because one of four reached the 10 minutes on that computer.

No earlier test was changed.

### Not verified

- A recording from a radio.

### Open edge cases

- Pictures of the space station and whole records cannot be deleted one by one.
- The file of the journal gets smaller step by step, and copies in backups stay.

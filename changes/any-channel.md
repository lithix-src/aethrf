# Any channel by hand, and who detected it

## Added

- **Type any channel**: on **Live**, a field on top of each list takes a television channel, a frequency, what a television shows such as 9.1, or the name of a
  station. What cannot be played says why. The panel **Player** takes the same words. See [Channels](../docs/CHANNELS.md#type-any-other-channel).
- The lists for watching and listening also have [what your phone or another source detected](../docs/CHANNELS.md#what-your-phone-and-other-devices-detect),
  with its name. Below them are the cell towers, Wi-Fi networks and Bluetooth devices that it counted.
- `GET /v1/channels` and `aetherrf_list_channels` have `detected_by` with each channel, `played_by` with each type, and `asked` for an entry in `q`.

## Changed

- `GET /v1/channels` can now also return channels in the states `gone` and `not_checked` that nobody keeps, if another source found them.
- A button **… more** shows the rest of a long list of channels.

## Handoff

- No migration and no new setting. What can become sound or picture is the same as before, and `internal/bands` alone decides it.
- Scenario CD, in `tests/scenario/cd_any_channel_test.go` and `tests/ui/specs/anychannel.spec.js`. No earlier test changed.
- Passed on Linux x86-64: the linter, all tests with the race detector, the tests of the page, and the container. After joining `main` with v0.2.0-beta.1 the race
  detector and the container were not run again, and everything else was.
- `/v1/channels` only reads what sources reported, and never says where.

### Not verified

- With a radio, a real phone, the Android app, or a browser other than Chromium.

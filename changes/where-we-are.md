# Where we are

## Added

- **Where we are** on the Map: share your location once or while the page is open, or point at it. The map then says how far away
  towns, airports, ports, aircraft and ships are and in which direction, and hands the way there over to Google Maps on a click. Nothing
  is shared before you press a button, and **Forget it** removes it. See [Show where we are](../docs/PLACE.md).
- The local agent answers “where are we?” and “how far is it to the nearest airport?” from the built-in map, without the internet.
- `GET`, `PUT` and `DELETE /v1/place`, `GET /v1/place/around`, and the tool `aetherrf_read_surroundings`, which gives no coordinates.
- The scope `locate`, which no level has, with a box for it when a login is added. The events `place.shared` and `place.forgotten`, which
  never say where.

## Handoff

The linter, all tests with the race detector, the check of the configuration and the tests of the page passed on Linux x86-64. No radio
was connected, and every location in them is made up or a public landmark.

- Scenario BR is new: `tests/scenario/br_place_test.go`, `br_agent_test.go` and `tests/ui/specs/place.spec.js`.
- Earlier tests that got more to check, and lost nothing: `tests/contract/authority_test.go` and `mcp_test.go` know the scope `locate`, and
  `tests/docs/outputs_test.go` the new operations.
- The journal has no new format.

### Not verified

- A real phone, its location and how often it moves the place while the page is open.
- A real model with these questions, and Google Maps after the click.

### Open edge cases

- The built-in map has larger towns only, so the nearest one that it names may not be the nearest one there is.
- While someone keeps sharing from two devices, the last one to report wins.
- Other people's phones are [planned](../docs/plans/WP22.md#part-2-other-peoples-phones).

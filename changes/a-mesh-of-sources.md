# A mesh of sources

## Added

- **Other sources** on the Map: a phone or computer takes part with one press and reports where it reaches the station and where there is
  no network, and you can add what you receive there. It works while the page is in sight, the bar on top says that it is on, and one press
  ends it and deletes what it reported. See [Other sources](../docs/MESH.md).
- Any program can report in the same way: `PUT` and `DELETE /v1/mesh/sources/{source_id}` and `POST …/reports`. Reports have counts and
  levels, and no field for the name or number of anybody's phone, network or device. Places are rounded to about 1 km.
- `GET /v1/mesh`, and the tool `aetherrf_read_mesh`, with what each source found and whether the station's own radio says the same.
- The scope `report`, which no level has, with a box for it when a login is added. The events `source.joined` and `source.left`.

## Handoff

The linter, all tests with the race detector and all 241 tests of the page passed on Linux x86-64. No radio and no real phone was connected,
and every location in them is a public landmark.

- Scenario BT is new: `tests/scenario/bt_mesh_test.go` and `tests/ui/specs/mesh.spec.js`.
- Earlier tests that got more to check, and lost nothing: `tests/contract/authority_test.go` knows the scope `report`, and
  `tests/docs/outputs_test.go` the new operations.
  `o_mcp_clients_test.go` counts one tool more, 29 instead of 28, as after every new tool.
- The journal has no new format. Reports are in the directory `mesh` beside it.

### Not verified

- A real phone: how often its browser gives a location, what it says about its network, and how much battery it needs.
- A real model with the new tool.

### Open edge cases

- A browser stops the page when it is out of sight, so a walk with a locked phone leaves no findings.
- The browser's word for “no network” is taken as it is. Some phones say so late.
- What only an app or a script on the phone can sense is [planned](../docs/plans/WP23.md#parts).

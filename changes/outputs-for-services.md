# Services keep up with the outputs by themselves

## Added

- **[A list of every output](../docs/OUTPUTS.md)**, for services such as Mycelis: `GET /v1/outputs` names each text, picture, sound and
  list that the station has, where its data is, how to show it, and whether this station can make new ones now. For one that a
  service cannot draw yet, there is a page to link to.
- **What is new since you last looked:** the list has a `revision`, which is also `outputs_revision` in the station's status, and
  `after` gives only the changes that came later.
- Agents get the same from the tool `aetherrf_list_outputs`, and `outputs_revision` from `aetherrf_get_status`.
- A [brief to paste](../docs/workflows/SERVICE_BRIEF.md) to the agent that builds the connection in Mycelis or another system.

## Upgrading

- Nothing to do. A service that checks answers strictly will see the new field `outputs_revision` in `GET /v1/station`.

## Handoff

What `task check` runs passed on Linux x86-64: lint with 0 issues, all tests with the race detector, and the example configuration.
No radio was connected, and no model.

- Scenario BA has its tests in `tests/scenario/ba_outputs_test.go`. `tests/docs/outputs_test.go` fails if something that can be read
  belongs to no output, if an output has no working sample in the guide, or if the brief names what is not there.
- Changed earlier tests: the official MCP client now counts 21 tools instead of 20, because there is one more.

### Not verified

- Mycelis, or any other real service, reading the list.
- Television and other new forms. The list has none of them yet.

### Open edge cases

- `available` follows the classes of the receivers and a chosen model, not whether the radio works at this moment. That is in
  `GET /v1/station`.
- `available` says nothing about the caller's rights: `needs` names the scopes for reading, and making new ones takes `submit`.

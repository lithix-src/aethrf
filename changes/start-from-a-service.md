# Start from a service

## Added

- **[Start from a service](../docs/START_FROM_A_SERVICE.md)**: how a system of agents such as Mycelis has the station make sound, television,
  pictures, messages and scans, live or not, and finds out why something did not work. With samples that go through a grant.
- `start` in `GET /v1/outputs`: the recipes and frequencies for each kind of output, and whether your login may start it itself, through a
  grant, or not at all. Agents get it from `aetherrf_list_outputs` with a `name`. The list is now revision 5.
- [The brief](../docs/workflows/SERVICE_BRIEF.md) for the agent that builds the connection knows television, station text, pictures from space,
  live sessions, actions, limits, the log and several radios.

## Fixed

- The local agent told a login of the kind `broker` that it may not scan or go live, also when an agent with its grant may. With
  `act` such a login now gets the `action`, and has an agent carry it out.
- The authority matrix said that a broker cannot finish or record in a live session of its grants. With `live` it always could.

## Upgrading

- Nothing to do. A broker that wants actions for sound and live views needs `submit` and `live`.

## Handoff

Passed on Linux x86-64, without a radio: lint, the example configuration, all Go tests with the race detector, and the samples of
all documents against the simulated station. In the full run, with everything at once on a busy computer, one television test of
`internal/receiver/hackrf`, one sample and the time limit of half of the scenarios failed. Each passed when it ran by itself.

- [Scenario BF](../docs/specs/SCENARIOS_MORE.md#bf-a-service-starts-what-it-shows) is new. No earlier scenario or contract test changed.
- The sample for pictures in `docs/OUTPUTS.md` could end its shell when `head` closed early. It uses `grep -m 1` now.
- New checks: the brief lists exactly the outputs that there are, and the guide says how to start each.

### Not verified

- Mycelis with any of it, a radio, and a real model that gives a broker an action. The browser tests did not run, because the page
  did not change.

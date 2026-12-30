# Look at another station

## Added

- **Look at another station**: with AetherRF on two computers, one page shows what the other one recorded, always under its name. Choose it at the top in
  place of the station's name, or put the aircraft and ships of all your stations on one map. Nothing is copied. See
  [Look at another station](../docs/OTHER_STATIONS.md).
- **Settings, Other stations**, where an owner adds one with its address, the fingerprint of its certificate and a login that may only read.
- `GET /v1/stations`, `/v1/stations/{id}/read` and `/v1/stations/{id}/file`, and `PUT` and `DELETE /v1/admin/stations/{id}` for owners. Agents have
  `aetherrf_read_other_station`, and the local agent uses it when someone asks about another station.
- The code `station_unreachable` with status 502, `from_station` in refusals that another station gave, the events `other_station.added`,
  `other_station.changed` and `other_station.removed`, and `journal.id` in `GET /v1/station`.

## Upgrading

- The journal keeps its format. It now holds the logins for your other stations, and so do the copies that `task station:backup` makes.

## Handoff

Lint, `go vet`, all Go tests with the race detector (463 of them in `tests/scenario`), and the page tests passed on Linux x86-64, 2026-12-30, after a merge with
`main`. Two failures were in the tests themselves and were fixed: a race in the test network of scenario BJ, and a page test that asked for the certificate of
its second station before that had made it, once in 188 tests. Each was then repeated without a failure. No radio was connected.

Earlier tests that changed: `tests/scenario/o_mcp_clients_test.go` counts one more tool, as with every new one.

### Not verified

- **Two real computers.** Every test uses stations on one computer with made-up radios. How it feels over Wi-Fi or Tailscale, and the firewall of a real
  second computer, are not known.
- A real model with the new tool. The model in the tests is scripted.

### Open edge cases

- If the other station is much older or newer, its answers are passed on unchecked, and a screen may lack something.
- The certificate of a station is made anew after 5 years or when its addresses change. The new fingerprint has to be entered by hand.
- What the local agent read from another station stays with the discussion, for as long as discussions are kept.

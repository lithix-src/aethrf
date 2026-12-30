# A first page of panels

## Added

- **Change this page** on the first page: pick a [layout](../docs/DASHBOARD.md#change-it-by-hand), and swap, move, add or remove panels by
  hand, also on a phone. Until now it took the local agent or the API.
- `usual` in `GET /v1/dashboard`: what the page shows while nobody arranged it, and why.

## Changed

- The [usual first page](../docs/DASHBOARD.md#the-usual-page) opens with three things next to each other: the newest scan with its waterfall,
  the situation in five lines, and what is worth a look now. That is the map if aircraft or ships said where they are in the last hour,
  else a player for the strongest station. **Reset view** leads there. What changed and what lives there are further down, as before.
- When a view changes, panels that are in both stay as they are, so a player goes on.

## Handoff

The linter, all tests with the race detector, the check of the configuration and 205 tests of the page passed on Linux x86-64. No radio
was connected.

- Scenario BN has two more tests: `tests/scenario/bn_usual_test.go` and `tests/ui/specs/usual.spec.js`. No earlier check changed: `bn_dashboard_test.go`
  only reads the new field.

### Not verified

- Anything of it with data from a radio.

### Open edge cases

- Television channels are not offered as the thing worth a look, because a lone peak does not prove a channel.

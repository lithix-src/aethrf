# A map whose updates stay in sight

## Changed

- **Map**: the list of who was heard is beside the map now, and whoever is new comes in at the top. On a computer nothing on the page has
  to be scrolled to see it. Where we are, other people, other sources and the key are tabs of the same panel, and a tab says when something
  in it needs an answer. Who you pick is shown on the map while the list goes on, and the buttons to read live are at the top. See
  [the map](../docs/MAP.md#beside-the-map).

## Handoff

All 288 browser tests, all Go tests with the race detector and the linter passed on Linux x86-64, with made-up aircraft and ships. No radio was connected.

The tests of scenarios BR, BT, BU and BV open the tab of their part first (`part` in `tests/ui/fixture.js`), because their cards are not all in
sight at once any more. What they check is unchanged. Scenario BW is new, in `tests/ui/specs/mapside.spec.js`.

### Not verified

- A real phone, a radio, and a browser other than Chromium.
- How the list feels with more than 16 in the air at once.

# Did the station come along?

## Added

- When you share where you are and the station was more than about 10 km from there, the Map asks whether it came along. A yes starts the
  lists of channels and stations anew at this place, and a no leaves everything as it is. See
  [Did the station come along?](../docs/PLACE.md#did-the-station-come-along).

## Fixed

- **Update it** on the Map asks the device for its location anew, instead of taking one that is up to 30 seconds old.

## Handoff

The linter, all tests with the race detector and the tests of the page passed on Linux x86-64. No radio was connected, and every location in
them is a public landmark. Scenario BU is new: `tests/ui/specs/along.spec.js`. Nothing changed in the API.

### Not verified

- A real journey with a real phone and radio.

### Open edge cases

- Where the station was is remembered on each device by itself. Someone who first shares while away from the station is asked at home.

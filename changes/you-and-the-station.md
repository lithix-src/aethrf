# You and the station on the map

## Added

- **Show where I am** above the Map, made for a phone first: you and the station in sight at once, with the distance and direction
  between them, which keep up while you move. Where you are never leaves the page. See
  [You and the station](../docs/PLACE.md#you-and-the-station).
- **Where is the station?** is asked once, right there. The station keeps it, to about 100 m unless you choose otherwise, until someone
  changes or removes it or says that the station moved.
- `GET`, `PUT` and `DELETE /v1/station/place` for logins with `locate`, and the events `place.station_set` and `place.station_forgotten`,
  which never say where. `GET /v1/place/around` and `aetherrf_read_surroundings` know the kind `station`.

## Changed

- A phone or other source that only says in which square of about 1 km it was is drawn as that square with its name, and not as a point.
- The map can be zoomed in much closer. It still has no streets.

## Handoff

The linter, all tests with the race detector, the check of the configuration, the samples of the documents and the tests of the page passed
on Linux x86-64. No radio was connected, and every location is made up or a public landmark.

- Scenario CC is new: `tests/scenario/cc_station_place_test.go` and `tests/ui/specs/whereami.spec.js`.
- An earlier test that got more to check, and lost nothing: `tests/contract/authority_test.go` knows the three new operations.
- `Source` of `internal/api` moved to a file of its own, unchanged. The journal has no new format.

### Not verified

- A real phone: how exact it is, how often it moves the place, and how the page looks in the Android app.

### Open edge cases

- Near home the map is an empty area with the two markers and a scale, because the built-in map has no streets.
- A browser gives a location only to an encrypted page, or on the station's own computer. The line links to how to open one.

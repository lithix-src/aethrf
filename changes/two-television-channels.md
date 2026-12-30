# Two television channels side by side

## Added

- Under **At the same time** on the **Live** page: the television channel right beside the one that you watch. Both play, one of them
  small and silent, and each has a record of its own. The first one stops for about a second while the radio is tuned to the border
  between the two, and the page says so before you press. [How it works](../docs/SEVERAL_BROADCASTS.md#two-television-channels).
- `make_room` in `POST /v1/jobs` and `aetherrf_submit_scan`: the radio may be tuned anew for this television channel. It never
  touches a broadcast of another login or grant. `GET /v1/together` and `aetherrf_check_together` take it too, and say when it is needed.
- `television.interrupted` in the live view and in the record: from when to when nothing came.
- The page says when the computer cannot keep up with several, names the one that was added last, and offers to stop it.
- `task image:speed` also measures two channels at once.

## Changed

- A HackRF receives 20 million samples a second while two channels play, where one channel needs 12 million. One channel by itself,
  FM radio and everything else stay as they were.

## Fixed

- The tests of `aetherrf-rx` with a stand-in for the radio's library had refused the sample rate of television since it changed to
  12 million. They pass again, and know the new one.

## Handoff

Five more tests of scenario BE in `tests/scenario/be_room_test.go`, `tests/ui/specs/beside.spec.js`, `TestTwoStationsSideBySide` in
`internal/atsc`, and `internal/receiver/hackrf/pair_test.go`, where a stand-in for `aetherrf-rx` sends two made-up channels at once. No
radio was connected. One earlier test, `TestTogether_TwoStationsFromOneRun`, depended on how busy the computer was: it now waits for
what it checks. [Why it is built this way](../docs/plans/WP18.md#decisions).

### Not verified

- Anything with a radio: whether two real channels come through side by side with their real neighbors, how long the first one
  really stops, and whether samples are lost at 20 million a second for longer than ten seconds.
- Whether the owner's computer reads two channels and makes both videos at once. Its reading was measured, the rest was not.

### Open edge cases

- The spectrum in the record of a channel that was interrupted is only from after the radio moved.
- Two logins of the same person count as two callers, so neither can make room beside the other.
- The two channels get their samples one after the other. If the reading of one hangs, the other waits.
- When the second channel ends, the radio stays where it is, because moving back would interrupt the first one again.
- The simulated receiver takes in everything, so there nothing is ever interrupted.

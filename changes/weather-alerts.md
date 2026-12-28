# Warnings of NOAA weather radio, as text

## Added

- **[Warnings as text](../docs/WEATHER_ALERTS.md).** While someone listens to NOAA weather radio, the page shows each warning, watch,
  statement and test that is sent: what it is, for which counties, from whom and until when. The record keeps them. It is **no
  substitute for a weather radio with an alarm**: only what is sent while the station listens is seen.
- `alerts` in an observation and in the live `status`, `holds=alerts` for records, and the same for agents in
  `aetherrf_read_observations`.
- `alerts` in the [list of outputs](../docs/OUTPUTS.md), so that services find it by themselves.
- Two highlights: a warning, and apart from it a test.

## Changed

- The simulated receiver has weather radio on the air. It sends a practice message after 5 seconds, and never a warning.
- The plan has weather warnings before the pictures of the Meteor satellites. The satellites need another antenna, and one of the two
  has sent no readable picture since 25 December 2026.

## Fixed

- A recording that was started in the first moment of a live session was paused again, and the live sound came back.

## Upgrading

- The journal gets a new column at the first start. Run `task station:backup` first. Older records say nothing about warnings,
  because nobody listened for any.

## Handoff

[Plan](../docs/plans/WP15.md#part-5-how), scenario AV in `tests/scenario/av_alerts_test.go` and `tests/ui/specs/alerts.spec.js`.
On Linux x86-64, 2026-12-28, with no radio connected, joined with television that goes on: lint, all Go tests with the race
detector, all scenarios, the samples in the documents and all 161 browser tests pass, and the whole image was built.

- The decoder reads messages that were made here by the published rule, with noise, a clock that is off by 2 in 1,000, copies that
  differ, and 31 areas. One test goes the whole way from the samples of a HackRF, beside a much stronger station.
- The names of the counties are in `internal/same/areas.txt`, one line for each state.

### Not verified

- A real message, and how strong a station must be for it. The weekly test is the way to try it.
- Whether the weather service still uses each number in the table. Connecticut has its old counties there.

### Open edge cases

- Zones at sea have only their number and the name of the water.
- The time for which a view shows “Time is over” comes from the clock of the browser.

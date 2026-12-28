# Read what FM stations say about themselves

## Added

- **[Station text](../docs/STATION_TEXT.md).** While you listen to an FM station, the page shows its name, its kind of program and
  what is playing, if the station sends it. The record keeps every text with its times.
- `station_text` in an observation and in the live `status`, `holds=station_text` for records, and the same for agents in
  `aetherrf_read_observations`.
- A highlight says what a station calls itself.
- [A plan](../docs/plans/WP15.md) says what each kind of signal can become, television included, and which radio it needs.

## Upgrading

- The journal gets a new column at the first start. Run `task station:backup` first. Older records say nothing about text,
  because nobody looked for any.

## Handoff

HANDOFF_TEXT

- Scenario AK has its tests in `tests/scenario/ak_station_text_test.go` and `tests/ui/specs/stationtext.spec.js`.
- Two earlier tests got a method, because a watcher of the receiver now also hears of station text. What they check is unchanged.

### Not verified

- Text of a real station. How strong one has to be for its text to be read is not known.
- Whether the call signs are right for the stations here.

### Open edge cases

- Three-letter call signs are not worked out. They have a list of their own.
- A station that marks title and artist before it sends the whole text gets the marks a few seconds later.

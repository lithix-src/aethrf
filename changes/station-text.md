# A player for sound, and what FM stations say about themselves

## Added

- **[Station text](../docs/STATION_TEXT.md).** While you listen to an FM station, the page shows its name, its kind of program and
  what is playing, if the station sends it. The record keeps every text with its times.
- **One player for sound.** A recording has play and pause, a timeline, the volume and **Save**. Live sound has the same round
  button, and says that it is live. Where the browser supports it, a phone shows the station and the song on its lock screen.
- The visual `sound` opens that player for a frequency or a record: what is live, or else the newest recording, or a button
  **Listen live**. So an agent has one link for all three.
- `station_text` in an observation and in the live `status`, `holds=station_text` for records, and the same for agents in
  `aetherrf_read_observations`.
- `station_text` in the [list of outputs](../docs/OUTPUTS.md), revision 2, so that services find it by themselves.
- A highlight says what a station calls itself.
- [A plan](../docs/plans/WP15.md) says what each kind of signal can become, television included, and which radio it needs.

## Changed

- One thing plays at a time: a recording silences live sound, and the station goes on listening.
- What the local agent plays opens in the same player.

## Fixed

- While a live session was recorded, the volume could slip out of your hand every second.

## Upgrading

- The journal gets a new column at the first start. Run `task station:backup` first. Older records say nothing about text,
  because nobody looked for any.

## Handoff

[Plan](../docs/plans/WP15.md). On Linux x86-64, 2026-12-28, with no radio connected, after joining it with the live look, the list of
outputs and the local agent that uses the page: lint has no findings, all Go tests pass with the race detector, all samples in the
documents work, and all 135 browser tests pass. The scenarios ran in two halves, because all at once took longer than the limit of
the machine. The example configuration was not changed.

- Scenario AS has its tests in `tests/scenario/as_station_text_test.go` and `tests/ui/specs/stationtext.spec.js`. The player has its own in
  `tests/ui/specs/player.spec.js`.
- Two earlier tests got a method, because a watcher of the receiver now also hears of station text. What they check is unchanged.
- The browser test for “play the last recording” now looks for the play button of the new player. It looked for the browser's own
  controls, which the new player replaces. That the sound plays is still checked.
- The list of lines without an output lost `status`, because that line carries the text.

### Not verified

- Text of a real station. How strong one has to be for its text to be read is not known.
- Whether the call signs are right for the stations here.
- The lock screen of a real phone, and sound that goes on while the phone is locked.

### Open edge cases

- Three-letter call signs are not worked out. They have a list of their own.
- A station that marks title and artist before it sends the whole text gets the marks a few seconds later.

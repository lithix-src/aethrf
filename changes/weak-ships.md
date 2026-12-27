# Read weaker ships

## Changed

- **Reading ships** works with weaker signals: about 5 dB weaker in tests with made-up ones. That is
  worth most for ships far away, or with a short antenna. Not yet tested with a radio. See
  [Read ship messages](../docs/SHIPS.md).

## Handoff

`internal/ais/wave.go` follows the phase of the wave, next to the slicers that were there before. No
earlier test changed. `TestReadsWeakMessages` is new. No radio was connected.

### Not verified

- Real ships. Echoes, and transmitters that are less exact than the made-up ones, may make the gain smaller.
- Whether a slow computer keeps up. Reading ships takes about 1.7 times the processor time it took.

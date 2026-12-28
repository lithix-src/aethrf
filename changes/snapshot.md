# Snapshot of the signals

## Added

- **Snapshot**: a record that the station has measured, judged and ranked. It says what is strongest, how wide it is, whether
  it looks like its kind, what may be a false signal and why, and up to 5 places to look closer. An empty result names its
  range. Agents get `aetherrf_read_snapshot`, and programs `GET /v1/observations/{id}/snapshot`. See
  [the snapshot](../docs/SNAPSHOT.md).
- **What to check in 23 kinds of signals**, from FM radio to radar: what to look for, what good, weak and false ones look
  like, what they are confused with, and what to do next. Every limit has its source, or says that it is our judgement.
  In `aetherrf_read_library` with `kind_id`, and in `GET /v1/kinds`. See [kinds of signals](../docs/KINDS.md).

## Changed

- The methods for a general scan, for finding a kind of signal and for naming one use the snapshot, so a model does not have
  to compare lists of numbers.

## Handoff

[Plan](../docs/plans/WP5-SNAPSHOT.md), and [scenario AE](../docs/specs/SCENARIOS_MORE.md#ae-a-look-that-comes-judged).

On Linux x86-64, 2026-12-28, with no radio connected: lint has no findings, all Go tests pass with the race detector, all
samples in the documents work, the example configuration is valid, and all 103 browser tests pass.

### Changes to tests

The count of tools for one login went from 17 to 18, and the test that calls every tool has arguments for the new one.

### Not verified

- With a radio: every limit that is marked as judgement, and widths of real signals.
- With a real model: `qwen3.5:9b` was tried once per question, before the texts about empty results were rewritten. It read the
  snapshot well when it was given it, and did not open it by itself in the local agent. See the plan.
- What comes and goes: tested with made-up spectra only. Records cannot show it, so nobody sees it until the live look
  uses this package.

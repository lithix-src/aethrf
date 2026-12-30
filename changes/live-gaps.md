# Gaps stay empty in the live picture

## Fixed

- **The last seconds** on the live page leaves the time in which nothing arrived empty. It showed a stretched copy of
  an older line there, which looked like stripes. See [the live page](../docs/UI.md).

## Handoff

The new test in `tests/ui/specs/honesty.spec.js` failed before the change. No earlier test changed.
No radio was connected.

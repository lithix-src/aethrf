# Scan library

## Added

- **Scan library**: 18 methods that tell an agent how to do a task well, such as reading ships, finding out why a level
  dropped, or saving scans. Each has steps with ready arguments, how long to listen, when everything was read, what weak
  and empty results mean, and what was tried with a radio. Agents get `aetherrf_read_library`, and programs
  `GET /v1/library`. See [the scan library](../docs/LIBRARY.md) and [all methods](../docs/METHODS.md).
- **Methods of your own** in the configuration, under `scan_library`. They can also replace a built-in one.

## Handoff

[Plan](../docs/plans/WP5-LIBRARY.md), and [scenario Z](../docs/specs/SCENARIOS.md#z-the-scan-library). Next is a scan of any
range that an agent or a person chooses.

On Linux x86-64, 2026-12-27: RESULTS

### Changes to tests

The count of tools for one login went from 16 to 17. The reader of `api/mcp` in `internal/testkit` knows the new file.

### Not verified

- A real model that follows a method. A test follows every step, and a test does not misread.
- With a radio: only what each method says under “Tried with a radio”. For ships and sensors the settings are a starting point.

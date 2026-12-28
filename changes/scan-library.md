# Scan library

## Added

- **Scan library**: 18 methods that tell an agent how to do a task well, such as reading ships, finding out why a level
  dropped, or saving scans. Each has steps with ready arguments, how long to listen, when everything was read, what weak
  and empty results mean, and what was tried with a radio. Agents get `aetherrf_read_library`, and programs
  `GET /v1/library`. See [the scan library](../docs/LIBRARY.md) and [all methods](../docs/METHODS.md).
- **Methods of your own** in the configuration, under `scan_library`. They can also replace a built-in one.
- **A general scan**: an agent looks at everything from 1 MHz to 6 GHz once, decides itself what stands out, also where
  no known kind of signal is, and looks closer there. For that there is a new recipe, `look-closer`, which takes any range up to 200 MHz
  wide. On the page it is under Find, **Look closer, anywhere**. See
  [the finder](../docs/FINDER.md#look-closer-anywhere).
- **The local agent on the Station page** uses the library too. Asked for a general scan, it proposes where to look closer, and
  you start each look.

## Changed

- `finder` in the recipes of a login now also allows `look-closer`. It already allowed looking at everything, more coarsely.
- `GET /v1/frequencies/{hz}` names `look-closer` with a range where no recipe is made for a frequency.

## Handoff

[Plan](../docs/plans/WP5-LIBRARY.md), and [scenario Z](../docs/specs/SCENARIOS.md#z-the-scan-library). The general scan: [plan](../docs/plans/WP5-GENERAL.md) and
[scenario AB](../docs/specs/SCENARIOS.md#ab-a-general-scan).

On Linux x86-64, 2026-12-28, with no radio connected: lint has no findings, all Go tests pass with the race
detector (244 of them scenarios), all samples in the documents work, and all 86 browser tests pass.

### Changes to tests

The count of tools for one login went from 16 to 17. The reader of `api/mcp` in `internal/testkit` knows the new file, and
`Problem` there has its `detail`.

### Not verified

- With a radio: how long a check and a closer look take, and whether the chosen bins and sweeps suit real signals.
- A real model that follows a method. A test follows every step, and a test does not misread.
- With a radio: only what each method says under “Tried with a radio”. For ships and sensors the settings are a starting point.

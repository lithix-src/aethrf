# WP3 plan: the receiver

Back to the [README](../../README.md). Builds on [WP2](WP2.md). The rules it implements are
in the [hardware adapter](../specs/HARDWARE_ADAPTER.md).

## Outcome

The station scans with a real HackRF through `hackrf_sweep`, or with a clearly separate
simulated receiver. It says what is wrong when it cannot, and it runs in a container on
Linux and on Windows with WSL and Rancher Desktop.

## Scope

In: the `hackrf_sweep` adapter, pre-flight checks, device identity, simulation mode, diffs,
estimates, spectra in bulk, hardware defaults, and Rancher Desktop.

Out: everything in the operator UI, custom recipes and the list of grants (WP4, built at the
same time), and every profile class other than `spectrum_sweep`.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Which HackRF is "ours"? | The first one that works. Its serial is kept in the journal, and an owner can name another | No serial to type in, and a swapped board is noticed |
| Two boards and no expected serial? | Fault `device_ambiguous` | Guessing would mix two receivers in one history |
| When do pre-flight checks run? | Before the first observation, after any fault, and after a scan that failed | A healthy station should not open the board twice each time |
| When did a scan succeed? | When the tool reports every sweep that was asked for | It exits with 0 even if the board was unplugged half way |
| Several sweeps in one scan? | The mean power of each bin | One stored spectrum per observation |
| Amplifier or bias-tee on? | One extra sweep first, which is thrown away | The tool switches them on after sweeping began |
| Diff of two bin widths? | Add up the narrow bins to the wider grid, and warn | Adding is exact for power. Interpolating would invent data |
| How does configuration reach the container? | It is copied into the image by `task up` | Rancher Desktop undoes bind mounts from a WSL distribution once the container runs, so a restart would lose the file |
| How does USB reach the container? | A volume that names `/dev/bus/usb` on the engine's side | The same reason |

## Files

| Path | Purpose |
| --- | --- |
| `internal/receiver/hackrf` | The adapter: `preflight`, `sweep`, `parse`, `process` |
| `internal/receiver/simulated` | The simulated receiver |
| `internal/spectrum` | Pure: bins, quantizing, averaging, diffs, estimates |
| `internal/station`, `internal/journal` | Expected serial, progress, hardware defaults |
| `internal/api/{diff,estimate,receiver}.go` | The new operations |
| `compose*.yaml`, `Dockerfile`, `taskfiles/` | Rancher Desktop, `task demo` |

## Edge cases

1. Unplugged during a sweep: `usb_disconnected`, nothing recorded, no simulated fallback.
2. Another board comes back: `device_identity_mismatch` with the serial that was found.
3. The board is there but another program has it, or access is denied, or its firmware is
   too old: each has its own reason, and none is called a hardware fault.
4. The tool hangs: it gets a signal, then is killed, within the station's grace period.
5. Rows arrive out of order, are cut short, or are missing: a missing bin is code 255.
6. The requested range is not a multiple of 20 MHz: the extra is trimmed.
7. A serial, title or any other text can never become a command-line option.
8. The program's environment is empty except for `TZ=UTC`.

## Verification

```sh
task check
task image:check
task demo          # simulation, no radio needed
task usb:check     # with a HackRF attached
```

Nothing here may be called hardware-verified until it ran on a machine with a HackRF.

# Handoff

Where the project stands after work package 1, for whoever starts the next one. Back to
the [README](README.md).

## Done

Work package 1, core station and journal, as [planned](docs/plans/WP1.md), plus the
container, the task runner and the operator documentation.

## Verified

On Linux x86-64, 2026-12-24.

```
$ task check
golangci-lint run                 0 issues
go test -race -count=1 ./...
ok  internal/config     1.029s
ok  internal/coverage   1.055s
ok  tests/arch          1.682s
ok  tests/contract      1.889s
ok  tests/scenario     11.666s
config/station.yaml is valid: station roof-station, mode hackrf, 2 duties
```

- Scenario A in full, B except the analyst's login, and the station's side of D, G and H.
  Scenario tests check every API response against `api/openapi.yaml`.
- A real process survives `kill -9` during an observation: nothing it had served is lost,
  the job is `interrupted`, and one `unclean_shutdown` gap covers the outage.
- The container runs with no capabilities, no network and a read-only system. When its
  process was killed, Docker restarted it, and the journal recorded this gap:

```
coverage.gap  20:07:41.399Z to 20:07:47.128Z  unclean_shutdown
```

The tests were committed before the code (`6a9dfbe`, then `0b543b0`). No assertion changed
since. The test harness changed twice: its fake clock became atomic after the race
detector caught it, and its receiver gained the `Classes` method.

## Not verified

- **No HackRF was attached to any machine used here.** USB passthrough is configured from
  documentation and source code. The container starts without a USB bus, and
  `hackrf_info` in it reports `No HackRF boards found`, as it should.
- The container was not run on WSL, Docker Desktop or ARM64. The ARM64 binary compiles.
- The systemd unit passes `systemd-analyze verify` but was not run as a service.

## Open edge cases

- Time that the station spent in simulation mode shows as `station_offline` in the live
  journal. That is true of live observing, but it does not say why.
- A clock that jumps far into the future makes retention remove real history. A Raspberry
  Pi without a clock battery normally errs into the past, which is handled.
- After a receiver hangs, the station waits for it to return and does not kill it. Work
  package 3 must end the process itself when the deadline passes.
- `/v1/coverage` accepts at most 7 days. The UI timeline may need a summarized form.
- The spec's UI has one amber state for faults. The contract has two, `hardware_fault`
  and `receiver_unavailable`, because a missing program is not broken hardware.
- The spec lists sample rate and filter bandwidth as controls. `hackrf_sweep` fixes both,
  so they apply only to `narrowband_iq`.

## Next: work package 2

Auth, grants and contention: [authority matrix](docs/specs/AUTH_MATRIX.md) and scenarios
C, D, E, F and I in [scenarios](docs/specs/SCENARIOS.md).

- Grants, clients and idempotency keys need tables: add
  `internal/journal/migrations/0002_*.sql`. The `jobs` table already allows every state.
- Operations that answer `501` are marked `later("WP2")` in `internal/api/api.go`.
- The network listener belongs in `internal/daemon`. Then change `network_mode` in
  `compose.yaml`.
- `station.nextDuty` is where commissioned jobs join standing duties.

## For work package 3

- Choose the adapter in `serve` in `cmd/aetherrf/main.go`.
- Build the [pre-flight checks](docs/specs/HARDWARE_ADAPTER.md#pre-flight-checks-wp3).
- Prove `task usb:check`, unplugging and replugging on real hardware, on Linux and WSL.
- The board's firmware must be 2021.03.1 or newer before any sweep can work.

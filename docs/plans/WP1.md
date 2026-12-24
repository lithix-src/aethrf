# WP1 plan: core station and journal

## Outcome

A daemon that starts with no network, runs standing duties on schedule, writes
evidence to a crash-safe journal, accounts for every moment it was not observing,
and picks up again after a crash, reboot or power cut.

## Language: Go

- Mycelis core is Go (`core/internal/exchange/capability_gate.go`), so WP5 shares
  a toolchain and types.
- One static binary, cross-compiled to linux/arm64 with no C compiler, because the
  SQLite driver (`modernc.org/sqlite`) is pure Go.
- `testing/synctest` gives fake time, so hours of schedule run in milliseconds.

## Scope

In: daemon lifecycle, SQLite WAL schema, duty scheduler, coverage tracker, restart
recovery, retention, and the read API over an owner-only Unix socket.

Out, by package:
- WP2: TCP listener, credentials, grants, `POST /v1/jobs`, cancel, admin writes.
- WP3: simulation receiver, `hackrf_sweep`, device identity, observation diffs.
- WP4: UI. WP5: Mycelis.

Contract operations that belong to a later package answer `501 not_implemented`.

WP1 has no way to reach a radio. The shipped binary therefore records
`receiver_unavailable`, which is a different fact from `hardware_fault`. The tests
drive the station with a scripted receiver that lives only in test code.

## Files

| Path | Purpose |
| --- | --- |
| `CLAUDE.md`, `docs/specs/*.md`, `api/openapi.yaml` | Invariants, specs, contract |
| `cmd/aetherrf/main.go` | `serve`, `check-config`, `version` |
| `internal/config` | Strict YAML plus `AETHERRF_*` overrides |
| `internal/profile` | Typed profiles and HackRF bounds |
| `internal/receiver` | `Receiver` interface, fault types, `Unavailable` |
| `internal/journal` | SQLite, migrations, every read and write |
| `internal/coverage` | Pure function that tiles a time window |
| `internal/station` | Scheduler, heartbeat, recovery, retention |
| `internal/api` | HTTP handlers over a read-only journal view |
| `internal/daemon` | Data lock, socket, signals, shutdown order |
| `tests/contract` | OpenAPI validity, tiers, response conformance |
| `tests/scenario` | Scenarios A, B, and the station side of G and H; `kill -9` |
| `tests/arch` | Import boundaries, naming, process execution |
| `deploy/` | systemd unit and example config |

## Edge cases

1. Killed or power cut mid-observation: job becomes `interrupted`, no evidence kept,
   gap starts at the last proof of life, not at the restart.
2. Clean stop versus crash: both are `station_offline`, with different reasons.
3. Outage longer than many cadences: run once, count the missed slots, no catch-up burst.
4. Host suspended or clock stepped forward: a gap, although the process never exited.
5. Clock steps back (a Pi has no RTC): duties continue, the regression is an event.
6. Fault across several attempts: one open interval, one event, not one per retry.
7. Fault of a new kind while one is open: the first closes, the second opens.
8. Receiver ignores its deadline: reported, late result discarded, never two at once.
9. Receiver returns evidence with the wrong mode or no serial: rejected, not stored.
10. Query over pruned time: `no_record`, never `idle`.
11. Query beyond now: `no_record`, never `idle`.
12. Event cursor older than retention, or from another journal: `410`, with the gap.
13. Second daemon on the same data directory: refuses to start.
14. Data directory opened in the other mode: separate journals, and a journal refuses
    to open as the other kind.
15. Journal written by a newer version: refuses to open.
16. Duty changed or removed in config: history stays, schedule follows the config.
17. Two duties due together: earliest due first, then config order. Deterministic.
18. Journal write fails: logged and surfaced in `/v1/station`; nothing claims success.

## Added during the work, at Erik's request

- A container that needs nothing but Docker and reaches the HackRF without `privileged`.
- Windows through WSL 2 and usbipd as a supported way to run it.
- [Task](../TASKS.md) as the one runner, split by what each file manages.
- A README that links every document, and a 400-line limit for every file.

## Verification

```sh
task check
task image:check
systemd-analyze verify deploy/aetherrf.service
task code:build code:build-pi && file bin/*
# Container: task up, kill -9 the process, see it restart, read the gap.
```

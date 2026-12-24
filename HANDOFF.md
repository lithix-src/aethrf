# Handoff

Where the project stands after work package 2, for whoever starts the next one. Back to
the [README](README.md).

## Done

- [Work package 1](docs/plans/WP1.md): core station and journal, container, task runner.
- [Work package 2](docs/plans/WP2.md): logins, grants, commissioned scans, the queue,
  retries, cancellation, revocation, emergency stop, API-managed duties and retention, and
  a network port that is closed unless configured. Trusted clients can be given detailed
  reading and station management, by scope or by permission level.

## Verified

On Linux x86-64, 2026-12-24.

```
$ task check
golangci-lint run                 0 issues
go test -race -count=1 ./...
ok  internal/config     1.035s
ok  internal/coverage   1.084s
ok  tests/arch          2.349s
ok  tests/contract      4.166s
ok  tests/scenario     38.999s
deploy/aetherrf.example.yaml is valid: station roof-station, mode hackrf, 2 duties
```

- Scenarios A, B, D, E and I in full, C without the diff, F without a real receiver
  process, and the station's side of G and H.
- Every operation in the contract, for thirteen kinds of caller, against the
  [authority matrix](docs/specs/AUTH_MATRIX.md).
- The real binary, by hand: enrolled a broker, minted a grant over TCP, got `declined` /
  `adapter_unavailable` for a scan, `401` without a login, then held and released.
- A journal from work package 1's schema upgrades and keeps its history and cursors.

Tests were committed before the code (`dc85ecc`). No test from work package 1 changed;
one was added next to them in `b_history_test.go`. Two mistakes in the new tests were
fixed while implementing: a wait in `TestAdmin_RetentionLatestChangeWins` ended 20 minutes
after the cleanup it measures, and one YAML value in `network_test.go` lacked quotes.

## Not verified

- **No HackRF was attached to any machine used here**, and the shipped binary still has no
  receiver. The scans in the tests use a scripted one.
- Docker was not running here. `compose.network.yaml` was only checked with
  `docker compose config`, and the `access:` tasks were not run.
- TLS on the network port has no automated test. By hand it served HTTPS with a
  self-signed certificate and refused plain HTTP.
- The systemd unit was not run as a service.

## Open edge cases

New in work package 2:

- A follow-up names its parent job, but nothing limits how deep a chain goes. The grant's
  budget is the only bound until work package 5 (scenario J).
- A client with `manage` can shorten retention, which deletes evidence at the next cleanup.
  The change is an event with the client's ID, but the evidence is gone.
- A client enrolled with a level gets the profiles of that moment, not later ones.
- A standalone client has no job budget. It can fill the journal with requests, up to 16
  waiting at a time. Only the owner can enroll one.
- Time under an emergency stop reads as `idle` in coverage. The `station.held` and
  `station.released` events say why.
- If the clock is set forward, grants and waiting jobs can end early. They never last longer.
- A renewed TLS certificate is read only at restart.

From work package 1:

- Time that the station spent in simulation mode shows as `station_offline` in the live
  journal. That is true of live observing, but it does not say why.
- A clock that jumps far into the future makes retention remove real history.
- `/v1/coverage` accepts at most 7 days. The UI timeline may need a summarized form.
- The contract has two fault states where the spec's UI has one amber state.
- `hackrf_sweep` fixes sample rate and filter bandwidth, so those controls apply only to
  `narrowband_iq`.

## Next: work package 3

The receiver: [hardware adapter](docs/specs/HARDWARE_ADAPTER.md).

- Choose the adapter in `serve` in `cmd/aetherrf/main.go`.
- Its `Classes` decide whether scans are accepted or `declined`.
- `Observe` must end its process when the context ends. The station waits 5 s, then calls
  the receiver `unresponsive`, and starts nothing until it returns. Whatever it returns
  after a stop is ignored.
- `Request.Profile` already includes overrides. Report the gains that were applied.
- Build the [pre-flight checks](docs/specs/HARDWARE_ADAPTER.md#pre-flight-checks-wp3), the
  simulation receiver and the diff (`later("WP3")` in `internal/api/api.go`).
- Prove `task usb:check`, unplugging and replugging on real hardware, on Linux and WSL.
- The board's firmware must be 2021.03.1 or newer before any sweep can work.

## For work package 4

- A browser needs the network port and an `owner` or narrower credential.
- Offer the permission levels from `GET /v1/capabilities` as one choice.
- The app must be complete with [no agent connection](docs/specs/CONNECTIONS.md).

## For work package 5

- Connections are optional and go beyond Mycelis: [the target](docs/specs/CONNECTIONS.md).

# Handoff

Where the project stands after work package 3, for whoever starts the next one. Back to
the [README](README.md).

## Done

- [Work package 1](docs/plans/WP1.md): core station and journal, container, task runner.
- [Work package 2](docs/plans/WP2.md): logins, grants, commissioned scans, the queue,
  retries, cancellation, revocation, emergency stop, API-managed duties and retention.
- [Work package 3](docs/plans/WP3.md): the `hackrf_sweep` receiver with pre-flight checks,
  device identity, simulation mode, diffs, scan estimates, many spectra in one call,
  hardware defaults, and a container made for Rancher Desktop as well.

## Verified

### With a radio

Windows with WSL 2 and Rancher Desktop, HackRF One, firmware 2026.01.3, commit `1ed10b4`,
2026-12-24. The owner ran `task up` and sent the output of `task status` 26 seconds after the
station started: mode `hackrf`, receiver `ok`, journal `ok`, and the board's own serial
remembered as the expected one.

The station says that only after a complete sweep was accepted and written to the journal.
So the container reached the board, and at least one real sweep was stored. The output does
not show which of the two example duties it was, or what was measured.

### Without a radio

On Linux x86-64, 2026-12-24.

```
$ task check
golangci-lint run    0 issues
go test -race -count=1 ./...
ok  internal/config             1.045s
ok  internal/coverage           1.076s
ok  internal/receiver/hackrf    4.054s
ok  internal/spectrum           1.023s
ok  tests/arch                  2.785s
ok  tests/contract              3.952s
ok  tests/scenario              40.771s
deploy/aetherrf.example.yaml is valid: station roof-station, mode hackrf, 2 duties
```

- The receiver's tests read output recorded from Ubuntu's real `hackrf_info` and
  `hackrf_sweep` 2026.01.3, which ran against a stand-in for `libhackrf`
  ([how](tests/hackrf-tools/capture.sh)). That confirmed that `hackrf_sweep` exits with 0
  after an unplugging, so the station does not trust the exit code.
- The shipped image with its real tools and the same stand-in: both example duties recorded
  observations, and the station remembered the board's serial.
- The container without a radio: it says `device_not_found`, restarts by itself after
  `kill -9` with its configuration, takes over an edited configuration with `task up`, and
  refuses a wrong one without touching the running station.
- `task up`, `status`, `down`, `demo`, `demo:down`, `station:backup`, `usb:check` (which
  reported no board) and `image:check` on Docker Engine.

Tests were committed before the code, and no test from an earlier work package changed. One
of the new tests set the scripted receiver's board without a lock, which the race detector
caught. It now goes through `testkit.Receiver.Connect`, and what it asserts is the same.

## Not verified

- **Whether the measurements are right.** No spectrum from the radio has been looked at yet.
- **Faults on a real board:** unplugging, replugging, a busy board, a different board.
- **Restarting** Rancher Desktop, WSL or Windows with the board attached.
- `task usb:check` with a board: its output was not sent.
- The ARM64 image, TLS on the network port in an automated test, and the systemd unit.

## Still to try with a radio

1. Compare `fm_baseline` with a strong local FM station: the peak should be at its frequency.
2. Unplug during a scan. Expect one `receiver.fault` and a `hardware_fault` gap. Plug it in
   and attach it again. Expect `receiver.recovered`.
3. Restart Rancher Desktop with the board attached. The station should come back by itself.

Keep the amplifier and the bias-tee off unless you know what is on the antenna port.

## Open edge cases

New in work package 3:

- The station does not know which antenna is connected, so a diff cannot warn about it.
- `hackrf_sweep` neither reads gains back nor reports a failure to set them.
  `applied_gains` is what was passed to it.
- Levels are relative dB, not calibrated dBm.
- A container cannot start while `/dev/bus/usb` does not exist, which can happen after a
  WSL restart with nothing attached. `task up` creates it.
- The image contains the station's configuration, so do not publish an image you built.

From earlier packages:

- A follow-up names its parent job, but nothing limits how deep a chain goes until work
  package 5 (scenario J).
- A client with `manage` can shorten retention, which deletes evidence at the next cleanup.
- A client enrolled with a level gets the profiles of that moment, not later ones.
- A standalone client has no job budget, only a limit of 16 waiting jobs.
- Time under an emergency stop reads as `idle`. The `station.held` events say why.
- If the clock is set forward, grants and waiting jobs can end early, and retention can
  remove real history.
- Time spent in simulation mode is `station_offline` in the live journal.
- `/v1/coverage` accepts at most 7 days.

## Next

- Work package 4, the operator UI. It needs the network port and a login. Permission levels
  come from `GET /v1/capabilities`. It must be complete with
  [no agent connection](docs/specs/CONNECTIONS.md).
- Work package 5, optional connections, which go beyond Mycelis.

# Handoff

Where the project stands after work packages 3 and 4, for whoever starts the next one. Back to
the [README](README.md).

## Done

- [Work package 1](docs/plans/WP1.md): core station and journal, container, task runner.
- [Work package 2](docs/plans/WP2.md): logins, grants, commissioned scans, the queue,
  retries, cancellation, revocation, emergency stop, API-managed duties and retention.
- [Work package 3](docs/plans/WP3.md): the `hackrf_sweep` receiver with pre-flight checks,
  device identity, simulation mode, diffs, scan estimates, many spectra in one call,
  hardware defaults, and a container made for Rancher Desktop as well.
- [Work package 4](docs/plans/WP4.md): the [web page](docs/UI.md) in the same binary, sign-in
  links, custom recipes, the grant list, and the switch for advanced controls.

## Verified

### With a radio

Windows with WSL 2 and Rancher Desktop, HackRF One, firmware 2026.01.3, commit `1ed10b4`,
2026-12-24. That commit is the receiver without the web page. The owner ran `task up` and sent the output of `task status` 26 seconds after the
station started: mode `hackrf`, receiver `ok`, journal `ok`, and the board's own serial
remembered as the expected one.

The station says that only after a complete sweep was accepted and written to the journal.
So the container reached the board, and at least one real sweep was stored. The output does
not show which of the two example duties it was, or what was measured.

### Without a radio

On Linux x86-64, 2026-12-24, on a fresh clone with both work packages. Each command
that a task runs was run by itself.

```
$ task check
golangci-lint run    0 issues
go test -race -count=1 ./...
ok  internal/config             1.036s
ok  internal/coverage           1.064s
ok  internal/receiver/hackrf    3.985s
ok  internal/spectrum           1.013s
ok  tests/arch                  2.387s
ok  tests/contract              4.635s
ok  tests/scenario              45.351s
deploy/aetherrf.example.yaml is valid: station roof-station, mode hackrf, 4 duties

$ task ui:test
19 passed (19.4s)
$ task ui:shots
5 passed (15.8s)
```

- The page's tests run in Chromium against the real API with a scripted receiver. They check
  that reading never starts a scan, that advanced controls are absent unless enabled, that
  scans are attributed and stopping works, and that everything works with no outside network.
- The combined image, on Docker Engine: `aetherrf sign-in` gave a link in the simulated
  station and in one without a radio. The first showed simulated readings marked as such, the
  second the fault and how to fix it.
- Changing a running station from commit `1ed10b4` to this version, with its old `.env` plus
  the network line, in simulation mode: the earlier observations were still there.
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

### Changes to tests

Tests were committed before the code, and no test from work package 1 or 2 changed. These
new ones were corrected after they were first committed:

- The scripted receiver's board was set without a lock, which the race detector caught. It
  now goes through `testkit.Receiver.Connect`. The assertions are the same.
- In the recipe tests, the scripted receiver's speed is now set before the station starts,
  also because of a race. A helper no longer returns an unclosed response.
- A page test expected 400 bins. The right number is 404, because `hackrf_sweep` rounds bins.
- The page test for agents now waits until the receiver is idle before it slows it down, and
  its clients have names that the station accepts.
- The test of a custom recipe expected exactly one observation, but the schedule also adds
  its own. It now looks for the one from that recipe.

## Not verified

- **Whether the measurements are right.** No spectrum from the radio has been looked at yet.
- **Faults on a real board:** unplugging, replugging, a busy board, a different board.
- **Restarting** Rancher Desktop, WSL or Windows with the board attached.
- **The web page on Rancher Desktop**, or on any station with a radio.
- Browsers other than Chromium.
- `task usb:check` with a board: its output was not sent.
- The ARM64 image, TLS on the network port in an automated test, and the systemd unit.

## Still to try with a radio

1. Compare `fm_baseline` with a strong local FM station: the peak should be at its frequency.
2. Unplug during a scan. Expect one `receiver.fault` and a `hardware_fault` gap. Plug it in
   and attach it again. Expect `receiver.recovered`.
3. Restart Rancher Desktop with the board attached. The station should come back by itself.

Keep the amplifier and the bias-tee off unless you know what is on the antenna port.

## Open edge cases

New in work package 4:

- Stopping a scan throws away its partial reading. A partial sweep is not evidence.
- For a sweep, the page shows sample rate and filter as fixed, because `hackrf_sweep` fixes
  them. The number of sweeps comes from the recipe.
- A sign-in link is an owner credential. It works until it is revoked under Settings.
- Agent connections and stored interpretations are not there yet. The page says so.
- A `.env` or `config/station.yaml` from before this package keeps working, but the first
  does not open the port and the second lacks the new recipes. See [the page](docs/UI.md).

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

Work package 5, [optional connections](docs/specs/CONNECTIONS.md) to agent systems and
self-hosted models, which go beyond Mycelis. It also brings stored interpretations and the
follow-up limit of scenario J.

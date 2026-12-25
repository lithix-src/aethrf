# Handoff

Where the project stands after work package 7, for whoever starts the next one. Back to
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
- [Work package 6](docs/plans/WP6.md): live view until Stop, listening to FM and
  NOAA weather radio, recordings, a type for every signal, records that say what they are, changes that are explained
  or marked as unexplained, and a guide to each type of signal.
- [Work package 7](docs/plans/WP7.md): the [finder](docs/FINDER.md) with 62 known kinds of
  signals from 1 MHz to 6 GHz, search, the reception check, and the antenna setting.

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

#### Work package 7

On Linux x86-64, 2026-12-25. Each command that a task runs was run by itself.

```
$ task check
golangci-lint run    0 issues
go test -race ./...  all packages ok (finder 1.0s, signals 4.5s, contract 6.7s, scenario 108.2s)
deploy/aetherrf.example.yaml is valid: station roof-station, mode hackrf, 4 duties

$ task ui:test
33 passed (48.5s)
$ task ui:shots
10 passed
```

- The shipped image with its real `hackrf_sweep` and the stand-in for `libhackrf`: a reception
  check over 1 MHz to 6 GHz finished in about 10 s, found the stand-in's one carrier at
  98.5 MHz, marked FM radio as active, and marked nothing else but recipes over that range.
- The page's tests check that opening and searching the finder never start a scan.

#### Work package 6

On Linux x86-64, 2026-12-24. Each command that a task runs was run by itself, and the Go
tests in two parts, because this machine limits how long a command may take.

```
$ task check
golangci-lint run    0 issues
go test -race -count=1 ./...
ok  internal/bands              1.203s
ok  internal/changes            1.046s
ok  internal/config             1.037s
ok  internal/coverage           1.115s
ok  internal/demod              56.598s
ok  internal/live               1.022s
ok  internal/receiver/hackrf    26.551s
ok  internal/signals            2.090s
ok  internal/spectrum           1.013s
ok  tests/arch                  3.440s
ok  tests/contract              5.810s
ok  tests/scenario              94.736s
deploy/aetherrf.example.yaml is valid: station roof-station, mode hackrf, 4 duties

$ task ui:test
28 passed (46.4s)
$ task ui:shots
8 passed (25.8s)
$ task image:rx
15 cases ok, exit 0
```

- The shipped image with its real `hackrf_sweep` and `aetherrf-rx`, and the stand-in for
  `libhackrf`: a live sweep and a live listening session with a recording both ran until they
  were finished, and were stored. Listening took about a third of one processor core.
- A simulated station streamed a session for 41 s, longer than the server's usual limit for an
  answer, and its recording came back as a WAV file.
- The image contains no program that can transmit. `aetherrf-rx` refused six frequencies
  outside of FM and weather radio.
- Sound quality was checked only with made-up FM signals: tones, noise and a stereo pilot.

#### Work packages 3 and 4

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

In work package 7 no earlier test changed. An earlier one expects exactly 15 signal types, so
the finder's new kinds, such as shortwave and radar, still have the type `unknown` in records.
The finder names them all the same. The owner was asked whether that test may change.

In work package 6 no earlier test was weakened. The stand-in programs learned to run without
an end, and `authority_test.go` gained the new operations. One line of a new test was
corrected after it was committed: it expected no FM channel for a peak at 107.98 MHz. A peak
that close belongs to 107.9 MHz, so that line now uses 107.97 MHz and expects that channel.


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

- **The finder with a radio.** How long a real check takes, what it finds with an ANT500, and
  whether 20 sweeps are enough. How easy each kind is to receive is a judgement.
- **Live view and listening with a radio.** `aetherrf-rx` has never talked to a real HackRF.
  Whether USB in WSL keeps up with 16 MB per second is unknown: the page shows lost samples.
- **How a real station sounds**, and whether 10 dB is the right limit for “a station was heard”.
- **Whether changes between real scans are judged well.** The limits, 6 or 8 dB and 8 of 10
  earlier levels, were chosen with made-up signals. Real bands may need others.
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

4. Press **Go live** on the FM band, then listen to a strong station. Expect clear sound, and
   “Lost samples: Never” in its record. Record a few seconds and play them from Records.
5. While live, unplug the board. Expect a fault on the Live screen, and no record of the session.
6. Close the page while live. The receiver should be free about 20 seconds later.

7. Open **Find** and press **Check what I can receive**. Expect it to end in under a minute, and
   FM radio under “On the air now”. Then unscrew the antenna, check again, and compare.

Keep the amplifier and the bias-tee off unless you know what is on the antenna port.

## Open edge cases

New in work package 7:

- A strong transmitter can show up in other bands, and then counts as reception there.
- A range counts as looked at only if one record covers all of it.
- Nobody but an owner can use the finder's recipes until `finder` is among their profiles.
- The strongest FM peak of a wide check is off by up to one bin (100 kHz). The page rounds it
  to the nearest channel.

New in work package 6:

- A new signal that stays becomes usual once more than half of the last 200 scans have it.
- `most_signals_changed` needs at least 4 signals, so a loose antenna in a quiet band shows as single
  changes.
- A change of station while live is a new session, so a waiting duty may run in between.
- Unplugging the board during a session loses its recording.
- A duty that is due waits for a live session, for up to an hour by default.
- A type comes from the frequency for the United States. Other countries use some bands
  differently, and a strong false signal inside the receiver gets a type like any other.
- Peaks closer together than the bins allow are found as one signal.
- A `config/station.yaml` from before this package has no listening recipe. The page offers
  to add one.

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

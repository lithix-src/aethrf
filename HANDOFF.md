# Handoff

Where the project stands after work package 10, for whoever starts the next one. Back to the
[README](README.md).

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
- [Work package 5, MCP](docs/plans/WP5-MCP.md): agents connect to the station through
  [22 tools](docs/specs/MCP.md#tools), off by default, and [workflows](README.md#documentation)
  for using, operating, connecting agents and developing, with samples that the tests run.
- [Work package 7](docs/plans/WP7.md): the [finder](docs/FINDER.md) with 66 known kinds of
  signals from 1 MHz to 6 GHz, search, the reception check, and the antenna setting.
- [Work package 8](docs/plans/WP8.md): a **Listen** button wherever a signal is shown, and the
  reason where there is none.
- [Work package 9](docs/plans/WP9.md): reading [aircraft](docs/DECODERS.md), [ships](docs/SHIPS.md)
  and [sensors and remotes](docs/SENSORS.md), once, live or on a schedule, and registering a
  remote of the owner.
- [Work package 10](docs/plans/WP10.md): a [map](docs/MAP.md) of aircraft and ships that needs no
  internet, and `GET /v1/positions`.

## Verified

### With a radio

Windows with WSL 2 and Rancher Desktop, HackRF One, firmware 2026.01.3, commit `1ed10b4`,
2026-12-24, without the web page. The owner sent the output of `task status` 26 seconds after the start: mode `hackrf`, receiver `ok`, journal `ok`, and the board's own serial
remembered as the expected one.

The station says that only after a complete sweep was accepted and written to the journal.
So the container reached the board, and at least one real sweep was stored. The output does
not show which of the two example duties it was, or what was measured.

On 2026-12-26, after work package 8 was merged, the owner wrote about that station: “listening
works”. So `aetherrf-rx` works with the board, and its sound could be heard. Nothing else was
reported: not the station heard, how it sounded, whether samples were lost, or whether anything
was recorded.

On 2026-12-27 the owner sent a picture of the **Map** during a live reading of aircraft: one aircraft with
its callsign and a current position, and an older one. So reading aircraft and the map work with the
board. Lost samples and range were not reported. A record of ships put none on the map.

### Without a radio

#### Work package 10, the map

On Linux x86-64, 2026-12-27, each command by itself and the scenarios in four parts: `golangci-lint run`
(0 issues), all packages and all 175 scenario tests with the race detector, the document samples and
`tests/arch` without it, and the page tests (54 passed). The traffic was made up. `tools/basemap` gave
the committed files again. A query over 160,000 made-up sightings in 7 days took half a second.

#### Work package 9, sensors and remotes

On Linux x86-64, 2026-12-27, each command by itself, because `task` was not installed there:
`golangci-lint run` (0 issues), `go vet ./...`, `go test -race ./...` without the document samples,
those samples without the race detector, and the page tests (50 passed).

- The image was built, with changes only for that machine's proxy. `rtl_433` in it is 25.12, and it
  has no `hackrf_transfer`. `task image:rx`'s test passed in Docker, with all cases of all decoders.
- Recordings of real devices from rtl_433's own tests were mixed into made-up samples of a HackRF and
  read through the whole adapter with rtl_433 23.11: a thermometer, a tire, an alarm sensor and two kinds of
  remotes. All 242 recordings gave the same kinds with 23.11 and 25.12, but for three oddities.
- No code of a remote was in any answer, in the log or in the journal of the scenario tests.

#### Work package 9, aircraft and ships

On Linux x86-64, 2026-12-26, in the same way. The decoders read published example messages of
aircraft, and those that gpsd publishes for ships, from made-up samples with noise and, for ships, a
frequency error. They read none from noise alone.

#### Work package 8

On Linux x86-64, 2026-12-26, with made-up signals: `task check` and `task ui:test` (41 passed),
each command by itself. Eight new page tests cover playing from the finder, from the list of
records and from one signal in a record, finding a station first, finding none, leaving while it
looks, a station without a listening recipe, an emergency stop, a login that may not listen, and
listening again after a fault.

#### The finder's MCP tools

On Linux x86-64, 2026-12-26. Everything that `task check` runs passed, with the race detector and in
parts: all packages, all 137 scenario tests, lint and the example configuration. `task ui:test` did
not run again, because neither the page nor the API changed.

An agent with a grant for `finder` found the FM station of a scripted radio: it searched, asked for
a reception check, read what was active, and scanned one kind. The test of the official MCP client
now expects 12 tools instead of 11, because there is one more for that login.

#### Work package 7

On Linux x86-64, 2026-12-26. Each command that a task runs was run by itself.

```
$ task check
golangci-lint run    0 issues
go test -race ./...  all packages ok (finder 1.0s, signals 4.3s, contract 5.9s, scenario 90.6s)
deploy/aetherrf.example.yaml is valid: station roof-station, mode hackrf, 4 duties

$ task ui:test
33 passed (50.0s)
$ task ui:shots
10 passed
```

- The shipped image with its real `hackrf_sweep` and the stand-in for `libhackrf`: a reception
  check over 1 MHz to 6 GHz finished in about 10 s, found the stand-in's one carrier at
  98.5 MHz, marked FM radio as active, and marked nothing else but recipes over that range.
- The page's tests check that opening and searching the finder never start a scan.
- After the merge with the MCP part, everything above but the image and the screenshots ran
  again and passed. The samples in the [finder](docs/FINDER.md) now run in the tests as well.

#### Work package 5, MCP

On Linux x86-64, 2026-12-25, with simulated and scripted receivers only. Each command that a
task runs was run by itself, and the Go tests in parts.

```
$ task check
golangci-lint run    0 issues
go test -race -count=1 ./...    all packages ok, all 126 scenario tests

$ task ui:test
28 passed (51.5s)
```

- Claude Code 2.1.358 connected with the header login: `claude mcp list` says `Connected`. No
  model has used the tools yet.
- The official Go client (1.9.1, in the tests) and Python client (2.4.1, by hand) listed the
  tools and called one. Clients that still send `initialize`, back to `2025-03-26`, are answered.
- The shipped image as the demo station: a tool call worked, no login gave `401`, a request from
  a web page `403`, and with MCP off `/mcp` was `404`.
- Running the samples found two that did not work: watching a live session before its turn, now
  corrected in [Connecting clients](docs/CLIENTS.md), and a missing field in a new one.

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

In work package 9 one line of an earlier page test changed: a 433 MHz signal said “cannot be read yet”,
and now says that the station can read its messages. The document tests know the new column and text,
and the stand-in programs learned to send aircraft, ships and sensors. In the
page tests' made-up FM band, the strongest station became 4 dB stronger: its random noise sometimes
let the second one win.

In work package 7 one earlier test changed, with the owner's approval: the band table has 19
signal types instead of 15. New are shortwave, time signals, radar and satellite navigation.

In the MCP part no earlier test was weakened. `boot` in `network_test.go` now calls a more
general `bootWith`, with the same assertions.

In work package 6 no earlier test was weakened. The stand-in programs learned to run without
an end, and `authority_test.go` gained the new operations. One line of a new test was
corrected after it was committed: it expected no FM channel for a peak at 107.98 MHz. A peak
that close belongs to 107.9 MHz, so that line now uses 107.97 MHz and expects that channel.

In work packages 3 and 4 no test from work package 1 or 2 changed. Of the new ones, three were
corrected after their first commit without weakening an assertion: two races in the scripted
receiver, and page tests that expected 400 bins where `hackrf_sweep` makes 404, or exactly one
observation while the schedule adds its own.

## Not verified

- **Reading ships, sensors and remotes with a radio**, how many aircraft are missed, the gains of all
  these recipes, which are a guess, and whether WSL keeps up without losing samples.
- **The map with real ships**, and on browsers other than Chromium or by touch on a real phone.
- **The finder with a radio.** How long a real check takes, what it finds with an ANT500, and
  whether 20 sweeps are enough. How easy each kind is to receive is a judgement.
- **An agent doing real work over MCP**, whether models understand the tools well, and Soma or
  any other agent system.
- **MCP on Rancher Desktop** or on a station with a radio.
- **Whether listening loses samples** on WSL, where USB must keep up with 16 MB per second. The
  page shows it.
- **Recordings, NOAA weather radio, and the live view of the spectrum alone** with a radio.
- **How well a real station sounds**, and whether 10 dB is the right limit for “a station was heard”.
- **Whether changes between real scans are judged well.** The limits, 6 or 8 dB and 8 of 10
  earlier levels, were chosen with made-up signals. Real bands may need others.
- **Whether the measurements are right.** No spectrum from the radio has been compared with a known
  signal yet.
- **Faults on a real board:** unplugging, replugging, a busy board, a different board.
- **Restarting** Rancher Desktop, WSL or Windows with the board attached.
- **The rest of the web page** on a station with a radio. Only listening was reported.
- Browsers other than Chromium.
- `task usb:check` with a board: its output was not sent.
- The ARM64 image, TLS on the network port in an automated test, and the systemd unit.

## Still to try with a radio

1. Compare `fm_baseline` with a strong local FM station: the peak should be at its frequency.
2. Unplug during a scan. Expect one `receiver.fault` and a `hardware_fault` gap. Plug it in
   and attach it again. Expect `receiver.recovered`.
3. Restart Rancher Desktop with the board attached. The station should come back by itself.

4. Press **Go live** on the FM band. Then listen to a strong station, record a few seconds, and
   play them from Records. Expect clear sound, and “Lost samples: Never” in the record.
5. While live, unplug the board. Expect a fault on the Live screen, and no record of the session.
6. Close the page while live. The receiver should be free about 20 seconds later.

7. Open **Find** and press **Check what I can receive**. Expect it to end in under a minute, and
   FM radio under “On the air now”. Then unscrew the antenna, check again, and compare.

8. Open **Find**, then “Aircraft positions, 1090 MHz”, and press **Read aircraft for 30 s** with the
   antenna at a window, pushed together. Expect aircraft, and “Lost samples: Never” in the record.
   [If nothing is heard](docs/DECODERS.md#if-nothing-is-heard) says what to try.
9. Near water, the same with “Ship positions (AIS)” and **Read ships live** for 10 minutes.
10. Find “Sensors at home, 433 MHz” and press **Read sensors and remotes live**. Then register a remote
    of your own under **Settings**, **My remotes**.

11. Open **Map** and press **Read ships live**. Expect ships on the water.

Keep the amplifier and the bias-tee off unless you know what is on the antenna port.

## Open edge cases

New in work package 10:

- The map shows the last position in a period and no path. It does not know where the station is.
- An aircraft that changes its address is there twice, until the older one leaves the period.

New in work package 9:

- The journal is upgraded at the first start, and older versions cannot open it any more.
- Messages that overlap are lost, and near a busy airport many do.
- A record keeps the last position of an aircraft, not its path.
- One AIS message that spans a lost sample is lost. Two ships that send at once hide each other.
- Models that rtl_433 leaves off by default are not read, such as Honda keys and Nice gate remotes: it
  takes too much else for them.
- Two remotes without a number of their own count as one, and cannot be registered.
- Pressing two buttons of one remote counts as two remotes in a search if the button is part of its number.
- A backup contains the codes of registered remotes.
- Heights in steps of 100 feet, positions on the ground and airspeed are not read.

New in work package 8:

- “Listen now” plays what is on the air at that moment. The scan it stands next to has no sound.
- AM, shortwave and time signals cannot be played. [The plan](docs/plans/WP8.md#not-in-this-package)
  says what that would take.

New in work package 7:

- A strong transmitter can show up in other bands, and then counts as reception there.
- A range counts as looked at only if one record covers all of it.
- Nobody but an owner can use the finder's recipes until `finder` is among their profiles.
- The strongest FM peak of a wide check is off by up to one bin (100 kHz). The page rounds it
  to the nearest channel.

New in the MCP part:

- MCP clients that can only log in through OAuth cannot connect.
- A client enrolled before a recipe was saved cannot scan with it, also if it saved the recipe.
- The limit of 120 calls a minute starts again when the station restarts.
- Work of others shows as `held_by: other`, so an agent cannot tell a standing duty from another
  caller's scan unless it has `audit`.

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
- A `config/station.yaml` from before this package has no listening recipe. The first
  click on Listen adds one.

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

[Work package 11](docs/plans/WP11.md) is planned and not started: highlights in each record, and a
self-hosted model that can discuss them. It takes over the model half of work package 5.

A try of all three decoders with a radio. Then the rest of work package 5:
[optional connections](docs/specs/CONNECTIONS.md) from the station to agent systems and self-hosted
models, which go beyond Mycelis, stored interpretations, and the follow-up limit of scenario J. The
Mycelis side needs its repository.

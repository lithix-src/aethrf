# What was verified in work packages 3 to 8

Moved here from the [handoff](../HANDOFF.md#verified), which has the newer ones and everything that was
tried with a radio. All of this was without one. Back to the [README](../README.md).

## Work package 8

On Linux x86-64, 2026-12-26, with made-up signals: `task check` and `task ui:test` (41 passed),
each command by itself. Eight new page tests cover playing from the finder, from the list of
records and from one signal in a record, finding a station first, finding none, leaving while it
looks, a station without a listening recipe, an emergency stop, a login that may not listen, and
listening again after a fault.

## The finder's MCP tools

On Linux x86-64, 2026-12-26. Everything that `task check` runs passed, with the race detector and in
parts: all packages, all 137 scenario tests, lint and the example configuration. `task ui:test` did
not run again, because neither the page nor the API changed.

An agent with a grant for `finder` found the FM station of a scripted radio: it searched, asked for
a reception check, read what was active, and scanned one kind. The test of the official MCP client
now expects 12 tools instead of 11, because there is one more for that login.

## Work package 7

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
  again and passed. The samples in the [finder](FINDER.md) now run in the tests as well.

## Work package 5, MCP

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
  corrected in [Connecting clients](CLIENTS.md), and a missing field in a new one.

## Work package 6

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

## Work packages 3 and 4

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
  ([how](../tests/hackrf-tools/capture.sh)). That confirmed that `hackrf_sweep` exits with 0
  after an unplugging, so the station does not trust the exit code.
- The shipped image with its real tools and the same stand-in: both example duties recorded
  observations, and the station remembered the board's serial.
- The container without a radio: it says `device_not_found`, restarts by itself after
  `kill -9` with its configuration, takes over an edited configuration with `task up`, and
  refuses a wrong one without touching the running station.
- `task up`, `status`, `down`, `demo`, `demo:down`, `station:backup`, `usb:check` (which
  reported no board) and `image:check` on Docker Engine.

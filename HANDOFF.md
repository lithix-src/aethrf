# Handoff

Where the project stands with `v0.2.0-beta.1`, for whoever works on it next. Back to the
[README](README.md).

What a pull request checked and left open is in its [note](changes/README.md), until a version is made.
This page is brought up to date then.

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
  [26 tools](docs/specs/MCP.md#tools), off by default, and [workflows](README.md#documentation)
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
- [Work package 11, part 1](docs/plans/WP11.md#part-1-highlights): [highlights](docs/HIGHLIGHTS.md) in every
  record with their sources, reviews, and levels that jump, on the page, over the API and for agents.
- [Work package 11, part 2](docs/plans/WP11.md#part-2-everything-a-model-can-look-up): [lookups](docs/LOOKUP.md) of a
  frequency, its levels, the outline of a spectrum and [the processing](docs/PROCESSING.md), over the API and for agents.
- [Work package 11, the rest](docs/plans/WP11.md): a [model of your own](docs/MODELS.md), [asking it](docs/DISCUSS.md), letting it scan and
  search, [tools of your own](docs/TOOL_SERVERS.md), and [kept answers](docs/INTERPRETATIONS.md) with follow-ups that end.
- The rest of work package 5: [connecting an agent](docs/UI.md#agents) on the page, the [scan library](docs/LIBRARY.md),
  [snapshots](docs/SNAPSHOT.md), [logs](docs/LOGS.md), and [services that ask](docs/ASK_FROM_A_SERVICE.md) and
  [start things](docs/START_FROM_A_SERVICE.md).
- [Work package 12](docs/plans/WP12.md), every screen size and [phones](docs/PHONE.md). [Work package 13](docs/plans/WP13.md),
  [visuals](docs/VISUALS.md).
- [Work package 14](docs/plans/WP14.md): [several radios](docs/RECEIVERS.md), RTL-SDRs, and one on another computer.
- [Work package 15](docs/plans/WP15.md): [station text](docs/STATION_TEXT.md), [television](docs/TELEVISION.md),
  [pictures](docs/PICTURES.md) and [warnings](docs/WEATHER_ALERTS.md). [Work package 18](docs/plans/WP18.md):
  [several broadcasts at once](docs/SEVERAL_BROADCASTS.md).
- Work packages [16](docs/plans/WP16.md) and [21](docs/plans/WP21.md), the local agent and [the page](docs/ON_THE_PAGE.md),
  [17](docs/plans/WP17.md), [limits](docs/LIMITS.md), and [19](docs/plans/WP19.md), the [dashboard](docs/DASHBOARD.md).
- [Work package 20, parts 1 and 2](docs/plans/WP20.md): [talking](docs/VOICE.md), with a press and hands free.
- [Work package 22, parts 1 to 3](docs/plans/WP22.md): [where we are](docs/PLACE.md) and [other people](docs/PEOPLE.md).
  [Work package 23, parts 1 and 2](docs/plans/WP23.md): [other sources](docs/MESH.md).
- [Root](docs/ROOT.md), the first part of [work package 24](docs/plans/WP24.md), and [one refresh](docs/plans/REFRESH.md).

## Verified

### With a radio

Windows with WSL 2 and Rancher Desktop, HackRF One, firmware 2026.01.3, commit `1ed10b4`,
2026-12-24, without the web page. The owner sent the output of `task status` 26 seconds after the start: mode `hackrf`, receiver `ok`, journal `ok`, and the board's own serial
remembered as the expected one.

The station says that only after a complete sweep was accepted and written to the journal.
So the container reached the board, and at least one real sweep was stored. The output does
not show which of the two example duties it was, or what was measured.

On 2026-12-26, after work package 8 was merged, the owner wrote about that station: “listening
works”. So `aetherrf-rx` works with the board. Quality, lost samples and recordings were not reported.

On 2026-12-27 the owner sent a picture of the **Map** during a live reading of aircraft: one aircraft with
its callsign and a current position, and an older one. So reading aircraft and the map work with the
board. A record of 26 s had 2 aircraft in 34 messages and no lost samples. Far more were due, so the gain
and the decoder [were changed](docs/plans/WP9.md#sources), not yet tried. No ship was on the map.

On 2026-12-28 the owner watched a real television channel, commit `54f0bd3`: picture and sound came, so the way from the board to the
video works. It stopped after a few seconds each time, and a recording had no video. The record of 3 minutes had 6577 losses of
samples, and 209,327 of 318,136 packets were damaged. Reading [was too slow](docs/plans/WP15.md#keeping-up).

On 2026-12-30, after [reading became quicker](docs/plans/SPEED.md), the owner wrote “tv works”. How long it plays on, and whether a recording has
its video now, was not said.

On 2026-12-30 the radio received only noise twice, on FM and television, until it was restarted. A likely cause was found in the
firmware's source and [avoided since](docs/specs/HARDWARE_ADAPTER.md#hackrf_sweep-facts). Whether the signal stays is not known.

### On the owner's computer and phone

- 2026-12-28: a station on Rancher Desktop found Ollama on Windows and its 11 models, and a model answered on the page. Some of its first answers
  were empty or wrong, and [what was done](docs/handoff/v0.2.0-beta.1-agent.md#better-answers-from-the-local-agent) was tried with made-up signals only.
- 2026-12-29: reading a second of television took 0.40 s there, or 0.61 s if the signal is weak. On 2026-12-30, with the faster
  reading, 0.19 and 0.25 s. No radio took part.
- 2026-12-30: a real phone opened the page over Tailscale. 2026-12-31: speaking to the station from it worked. The wake word was
  not reported.

### Without a radio

`v0.2.0-beta.1` on Linux x86-64, 2026-12-31: the linter (0 issues), all tests with the race detector, among them all
570 scenario tests, the check of the example configuration, and the 308 tests of the page in Chromium. In the first run one test of the
documents failed, because its station could get the same free port twice. The test now takes two that differ, and passed again. The last change, panels that fit, was joined
after that: with it all tests of the page ran, those of the documents and the contract, and those that it touches, not every scenario again. No radio
was connected. The image was not built again: how it is built last changed on 2026-12-30, and it was built then.

What each change was checked with is in the [notes of the version](docs/handoff/v0.2.0-beta.1.md). Earlier work packages are on
[a page of their own](docs/VERIFIED.md).

## Not verified

With a radio:

- **Whether the signal stays** with the new way to start scans, and **Restart HackRF** on a real board.
- **Ships, sensors and remotes**, how many aircraft are missed, and the gains for each, which are a guess.
- **Warnings of weather radio, station text, pictures from the space station, and recordings** of sound and video.
- **Several broadcasts at once**, and **any second radio**: another HackRF, an RTL-SDR, or one on another computer. The owner has one HackRF.
- **Refresh**: how long a real round takes, and how often it calls something new or busier that is not.
- **The finder and the reception check**, and how easy each kind is to receive, which is a judgement.
- **Whether the rules for changes, highlights and snapshots suit real bands.** Their limits were chosen with made-up signals.
- **Whether the measurements are right.** No spectrum has been compared with a known signal yet.
- **Whether listening loses samples** on WSL. The page shows it.
- **Faults on a real board:** unplugging, replugging, a busy board, a different board. And restarting Rancher Desktop, WSL or Windows with
  the board attached.

With real models, agents and people:

- **How well a real model uses all of its tools**, and arranges the page. Qwen3.5 9B answered sample questions on simulated data.
- **Searching the internet** with the real services, and tool servers beyond MCP's own example.
- **An agent doing real work over MCP**, and Mycelis or any other agent system.
- **Hands free**, a headset, and voices other than made-up ones.
- **Sharing a location, links for other people, other sources and root** on a real phone, and Tailscale's public addresses.

On other systems:

- `install.cmd` on a real Windows, home Wi-Fi and a router's VPN from a phone, and MCP on Rancher Desktop.
- Browsers other than Chromium, the ARM64 image, and the systemd unit.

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
12. Watch a television channel for some minutes, record 30 seconds of it and play them. Expect “Stop, save and open it” to lead there.
13. Leave the station running for some days. If everything is noise, press **Restart HackRF** under Settings, Radios, and tell whether that helps.
14. Press **Refresh** and note how long it takes, and what it calls new.

Keep the amplifier and the bias-tee off unless you know what is on the antenna port.

## Open edge cases

Those of the changes since `v0.1.0-beta.2` are in the [notes of the version](docs/handoff/v0.2.0-beta.1.md). The ones below are older.

From part 1 of work package 11:

- The journal is upgraded again at the first start, and older versions cannot open it any more.
- A warning that comes back within 7 days of its review stays reviewed.
- A station that is off the air every night, or a real change of its power, reads as a level that jumps.
- Signals closer together than about 100 kHz are one thing in the list of what to review.
- Highlights are worked out at each read. For 50 records that took 0.4 s on the development machine.

From work package 10:

- The map shows the last position in a period and no path. It does not know where the station is.
- An aircraft that changes its address is there twice, until the older one leaves the period.

From work package 9:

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

From work package 8:

- “Listen now” plays what is on the air at that moment. The scan it stands next to has no sound.
- AM, shortwave and time signals cannot be played. [The plan](docs/plans/WP8.md#not-in-this-package)
  says what that would take.

From work package 7:

- A strong transmitter can show up in other bands, and then counts as reception there.
- A range counts as looked at only if one record covers all of it.
- Nobody but an owner can use the finder's recipes until `finder` is among their profiles.
- The strongest FM peak of a wide check is off by up to one bin (100 kHz). The page rounds it
  to the nearest channel.

From the MCP part:

- MCP clients that can only log in through OAuth cannot connect.
- A client enrolled before a recipe was saved cannot scan with it, also if it saved the recipe.
- The limit of 120 calls a minute starts again when the station restarts.
- Work of others shows as `held_by: other`, so an agent cannot tell a standing duty from another
  caller's scan unless it has `audit`.

From work package 6:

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

From work package 4:

- Stopping a scan throws away its partial reading. A partial sweep is not evidence.
- For a sweep, the page shows sample rate and filter as fixed, because `hackrf_sweep` fixes
  them. The number of sweeps comes from the recipe.
- A sign-in link is an owner credential. It works until it is revoked under Settings.
- A `.env` or `config/station.yaml` from before this package keeps working, but the first
  does not open the port and the second lacks the new recipes. See [the page](docs/UI.md).

From work package 3:

- The station cannot recognize the antenna, so a diff cannot warn about it. The advice for it is a rule of thumb.
- `hackrf_sweep` neither reads gains back nor reports a failure to set them.
  `applied_gains` is what was passed to it.
- Levels are relative dB, not calibrated dBm.
- A container cannot start while `/dev/bus/usb` does not exist, which can happen after a
  WSL restart with nothing attached. `task up` creates it.
- The image contains the station's configuration, so do not publish an image you built.

From earlier packages:

- A client enrolled with a level gets the profiles of that moment, not later ones.
- A standalone client has no job budget, only a limit of 16 waiting jobs.
- Time under an emergency stop reads as `idle`. The `station.held` events say why.
- If the clock is set forward, grants and waiting jobs can end early, and retention can
  remove real history.
- Time spent in simulation mode is `station_offline` in the live journal.
- `/v1/coverage` accepts at most 7 days.

## Notes of each version

What each pull request in a version checked, newest version first. They
start with the version after `v0.1.0-beta.2`.

- [v0.2.0-beta.1](docs/handoff/v0.2.0-beta.1.md)

## Next

- The rest of [work package 24](docs/plans/WP24.md): a list of the owner's devices.
- [Work package 23](docs/plans/WP23.md): networks that several stations share.
- [Work package 14](docs/plans/WP14.md): what a second station recorded. [Work package 20](docs/plans/WP20.md): a radio as the microphone.
- A warning when the usual signals are gone, which no scan alone can tell from a quiet band.
- The connection to Mycelis, whose side needs its repository.
- A try of everything above with a radio, before a release candidate.

# Changelog

What each version brings to whoever runs or uses a station. Newest first. How versions are
numbered and released: [Releases](docs/RELEASES.md). Back to the [README](README.md).

What is on `main` and in no version yet is also in the [notes](changes/README.md), one file for each
pull request. `task release:notes` prints all of it. Do not add lines here.

## [Unreleased]

### Added

- **Read aircraft**: which aircraft are near, how high, how fast and where, from the messages they
  broadcast on 1090 MHz. Once, live or on a schedule, on the page, over the API
  (`GET /v1/observations/{id}/aircraft`) and through the agents' tools. It has read real
  aircraft with a HackRF One. See [Read messages](docs/DECODERS.md).
- **Read ships**, boats and buoys in the same ways, from their AIS messages
  (`GET /v1/observations/{id}/ships`): name, kind, where, how fast and where to. Not yet tested
  with a radio. See [Read ship messages](docs/SHIPS.md).
- **Map**: where the aircraft and ships were, live or from the records of up to 7 days, with the age of
  each position. The map is part of the station and needs no internet. Programs get the same from
  `GET /v1/positions`. It has shown real aircraft, and not yet a real ship. See
  [the map](docs/MAP.md).
- **Highlights**: every record starts with what stands out in it, in plain or technical words, with how it is
  known, where the data is and what does not follow from it. **To review** on the Records screen lists what
  is unusual, until someone marks it as reviewed. Over the API (`GET /v1/observations/{id}/highlights`,
  `GET /v1/highlights`) and in the agents' `aetherrf_read_observations`. See [Highlights](docs/HIGHLIGHTS.md).
- **Levels that jump**: a steady signal that becomes much weaker and stronger again and again is highlighted.
  History lists each jump, and how many other signals jumped with it.
- **Look things up**: what a frequency is and what can be done there (`GET /v1/frequencies/{hz}`), how strong it was
  over time (`…/levels`), a spectrum in at most 200 points (`GET /v1/observations/{id}/spectrum/outline`), and the
  steps from the antenna to a record (`GET /v1/processing`). Agents get four more tools for it, 26 in all. See
  [Look things up](docs/LOOKUP.md) and [how the station gets its results](docs/PROCESSING.md).
- **Read sensors and remotes** on six frequencies from 315 to 915 MHz: what thermometers, weather
  stations, tires, doors, alarm systems and meters say, and that a car key, garage remote or doorbell
  was pressed (`GET /v1/observations/{id}/devices`). The code of a remote is never kept or shown. Also
  not yet tested with a radio. See [Read sensors and remotes](docs/SENSORS.md).
- **My remotes**, under Settings: an owner registers a remote of their own by pressing it three
  times. Records then call it by name, and its fixed code can be shown there. No other login and no
  agent can do this.
- The antenna setting knows short, coiled antennas of fixed length, and a range that nobody knows. Each
  kind of signal says what your antenna means for it, and how far to pull out a telescopic one.
  Programs: `from_hz` and `to_hz` of the antenna can now be absent in `GET /v1/finder`, and
  `antenna` of an entry can be `unknown`.
- Three more kinds in the finder: garage doors on 390 MHz, and alarm sensors on 319.5 and 345 MHz.
- A thin line that the receiver makes itself, at a multiple of its clock, is marked as such in records of
  messages and in the list of records, and no longer called an aircraft or an unknown signal
  (`basis: receiver`).
- Everything that was read is shown in the same way: a badge with its kind, what each value means,
  when it was received and how sure it is.
- The profile classes `aviation_adsb`, `maritime_ais` and `ism_sensors`, and the recipes
  `find-aircraft-messages`, `find-ship-messages` and `find-devices-…`, which need no configuration.
- Records can be filtered by what was read in them: `holds=aircraft`, `holds=ships` or `holds=devices`.
  The page then shows the newest reading above the list.

### Fixed

- History said “Nothing to explain” next to a level far from the typical one, because the two compare with
  different sweeps. It now says which.

### Upgrading

- The journal gets a new format at the first start, and older versions cannot open it any more.
  Run `task station:backup` first.
- The image has `rtl_433` in it. A station outside of the image needs the package `rtl-433` to read
  sensors and remotes.
- A backup contains the codes of the remotes that are registered. Keep it like a key.
- Lists of allowed values grew: `aircraft`, `ships` and `devices` in `holds`, `data_only` in
  `playback.reason`, `decoded` and `receiver` in a signal's `basis`, and `messages` in the `output`
  of a type. A program that expects only the old ones needs a change.
- A login that may use `finder` may also read aircraft, ships, sensors and remotes.

## [0.1.0-beta.2]

Listening works with a HackRF One, as the owner of one reported. The finder, the reception check
and recordings have not been confirmed with a radio yet, and no measurement has been compared with
a known signal: see the [handoff](HANDOFF.md#not-verified).

### Added

- **Listen** from wherever a signal is shown: the finder's list, the list of records, and each
  signal in a record. If no station is known yet, the finder looks for one and plays it.
- Every type of signal says whether it can be played, and if not, why: on the page, in the
  [band table](docs/BANDS.md) and as `sound` in `GET /v1/bands`.
- **Find**: pick a known kind of signal or search by name or frequency, from 1 MHz to 6 GHz.
  Each says what to expect, and scans, goes live or shows its records. See the
  [finder](docs/FINDER.md).
- A **reception check** that shows what your antenna really picks up, and a setting for which
  antenna that is. It starts as the ANT500.
- Four more signal types: AM or shortwave radio, time signals, radar and satellite navigation.
  The [band table](docs/BANDS.md) now covers shortwave, and more above 1 GHz. Older
  records are named by the new table too.
- Records can be filtered by a frequency range (`signal_from_hz`, `signal_to_hz`).
- AI agents can use the station through [MCP](docs/workflows/AGENTS.md): 22 tools at `/mcp`, with
  the logins and permissions of the API. They can search the finder too. Off until `AETHERRF_MCP=true` or `mcp.enabled` is set.
- `GET /v1/me` tells an agent when its access ends and how many scans it used.
- Workflows for using, operating, connecting agents and developing. Their samples are tested.

### Changed

- A scan wider than 200 MHz is judged piece by piece, and names up to 8 signals per band.

### Fixed

- Listen is never a grey button without a reason. It adds the listening recipe that a
  `config/station.yaml` from an early build lacks, tries again after a receiver fault, and
  otherwise says what is in the way and what to do.
- The sample for watching a live session in [Connecting clients](docs/CLIENTS.md) waits until the
  session has started.
- `task check` and `task release:tag` fetch the linter by themselves, and `release:tag` tries
  write access before the tests.

### Upgrading

- The journal format is the same as in `v0.1.0-beta.1`.
- Other logins cannot use the finder's recipes until the owner allows it: enroll them with
  `finder` among their recipes.
- Recipes in the config file may not be called `finder`, `reception-check` or `find-…` any
  more. The station refuses to start and says which one to rename.

## [0.1.0-beta.1]

The first version. A HackRF One recorded a real sweep with an early build of it. Live view
and listening have not been tried with a radio yet, and no measurement has been compared with
a known signal: see the [handoff](HANDOFF.md#not-verified).

### Added

- A receive-only station that sweeps bands on a schedule, survives power cuts, and accounts
  for every moment in which it was not watching.
- A web page: station, live view, history, queue, records, recipes and settings.
- **Go live**, listening to FM radio and NOAA weather radio, and recordings.
- A likely type for every signal, a guide to each band, and changes that are explained or
  marked as not explained.
- An API with logins, grants, permission levels, an emergency stop and optional agents.
- A container for Linux, and for Windows with WSL 2 and Rancher Desktop. A simulated station
  to try it without a radio.

### Not there yet

- Decoding ships, aircraft and sensors.
- Connections from the station to agent systems and models.

### Upgrading

- From a build before this version: run `task station:backup` first. The journal is upgraded
  at the first start, and older builds cannot open it any more.

# Changelog

What each version brings to whoever runs or uses a station. Newest first. How versions are
numbered and released: [Releases](docs/RELEASES.md). Back to the [README](README.md).

What is on `main` and in no version yet is also in the [notes](changes/README.md), one file for each
pull request. `task release:notes` prints all of it. Do not add lines here.

## [0.2.0-beta.1]

From a scanner of levels to a station that reads, plays, shows and explains what arrives, on a phone too, with a model of your own if you want one.

**Proven with a HackRF One**, as the owner of one reported: listening, reading aircraft, the map of them, and television. Using the page from a
phone over Tailscale, and speaking to the station from it, worked too. **Not yet proven**: ships, sensors, warnings of weather radio,
pictures from space, several broadcasts at once, a second radio of any kind, and whether the signal now stays. It was lost twice on
2026-12-30, until the HackRF was restarted. [All of it](HANDOFF.md#not-verified).

This is the short list. Every change, with its settings, API and tools, by subject:
[receive and play](docs/changelog/v0.2.0-beta.1-receive.md), [what arrives here](docs/changelog/v0.2.0-beta.1-find.md),
[agent, models and voice](docs/changelog/v0.2.0-beta.1-agent.md), [page, map and phones](docs/changelog/v0.2.0-beta.1-page.md),
[install and develop](docs/changelog/v0.2.0-beta.1-run.md).

### Added

- **Read messages** of [aircraft](docs/DECODERS.md), [ships](docs/SHIPS.md) and [sensors and remotes](docs/SENSORS.md), once, live or on a
  schedule, and see aircraft and ships on a [map](docs/MAP.md) that needs no internet. The code of a remote is never shown.
- **[Television](docs/TELEVISION.md)** with picture and sound, live and recorded. [What FM stations say](docs/STATION_TEXT.md) about
  themselves, [warnings of weather radio](docs/WEATHER_ALERTS.md) as text, and [pictures from the space station](docs/PICTURES.md).
- **[Several broadcasts at once](docs/SEVERAL_BROADCASTS.md)** from one radio, and **[several radios](docs/RECEIVERS.md)**: HackRFs and
  RTL-SDRs, also on another computer of the home network, over a link that only your station can use.
- **[Refresh](docs/REFRESH.md)** looks again at everything that arrives here, by itself or when you press it, and says what is new or
  busier than usual. The [list of channels](docs/CHANNELS.md) follows it.
- **[Highlights](docs/HIGHLIGHTS.md)** say what matters in a record and how that is known. [Lookups](docs/LOOKUP.md),
  [snapshots](docs/SNAPSHOT.md) and the [scan library](docs/LIBRARY.md) give programs and agents the same.
- **[Ask a model of your own](docs/DISCUSS.md)**, such as one in Ollama, on the first page. It answers with sources, looks at what is on the
  air, plays stations and works the page. An owner can let it [search the internet](docs/DISCUSS.md#let-it-search-the-internet) or use
  [their own tools](docs/TOOL_SERVERS.md). None is needed. [Set one up](docs/MODELS.md) on the page.
- **[Talk with the station](docs/VOICE.md)**, with a press or a wake word, in 28 voices. All of it runs on your computer.
- **A first page that you arrange** by [dragging panels](docs/DASHBOARD.md), or have an agent arrange.
- **[From a phone](docs/PHONE.md)**, at home and away. [Where we are](docs/PLACE.md), [where other people are](docs/PEOPLE.md) if they
  agree, and [other sources](docs/MESH.md) that report what they find. All of it is off until you turn it on.
- **[Root](docs/ROOT.md)**: a login does everyday work, and what only an owner may do waits for a fingerprint. Off until you turn it on.
- **[Connect an agent](docs/UI.md#agents)** on one screen, and let [another service](docs/ASK_FROM_A_SERVICE.md) ask the local agent.
  `GET /v1/outputs` tells services [everything that the station can give](docs/OUTPUTS.md).
- **[Install with one script](docs/INSTALL.md)** on Linux and Windows, and update with `task update`.
- **[Limits](docs/LIMITS.md)** for the size of your computer, and a [log](docs/LOGS.md) that says why something failed and what to do.
- For those who work on the code: `task branch:list`, `task branch:clean` and `task release:protect`. A published version is
  [locked](docs/RELEASES.md#a-version-never-changes).

### Changed

- AetherRF belongs to Makeintellex, LLC, and is under the [GNU Affero General Public License 3.0](LICENSE).
  [What that means for you](docs/LICENSING.md).
- The first page begins with the chat, with what is detected now beside it. Every page fits every screen from 360 pixels.
- **Scans** switch the amplifier and the antenna's supply off before they start, and no longer right after. The old way could disturb
  the chip that receives everything below 2.17 GHz. That is a likely cause of a HackRF that receives only noise until it is restarted,
  and not proven. **[Restart HackRF](docs/RECEIVERS.md#restart-a-hackrf)** under Settings, Radios, does that without unplugging.
- Only an owner changes how long data is kept. The MCP tool `aetherrf_set_retention` is gone.
- The code that signs a phone in works once, for 15 minutes.
- `task update` and the installer do not copy the records first, unless `.env` has `AETHERRF_COPY_RECORDS=true`.
- `finder` in the recipes of a login also allows reading messages and `look-closer`.

### Fixed

- The page became slower with every day of records. With a made-up year of them its start took 25 seconds, and now less than a tenth.
- History said “Nothing to explain” next to a level far from the typical one. It now says why the two differ.
- **The last seconds** on the live page leaves the time in which nothing arrived empty.
- After choosing another recipe on the Station screen, **Go live** still started the first one.
- **Here now** and every other card fit the width that they have, also beside the chat. Buttons no longer lie on the text.

### Upgrading

- **There is no way back without a copy.** The journal gets a new format at the first start, and older versions cannot open it any more. If
  you may want to go back, [copy the records](docs/DEPLOYMENT.md#data) first, with `task station:backup`. The copy holds logins and the codes
  of registered remotes, so keep it like a key.
- From `v0.1.0-beta.2`, get this version once by hand, because `task update` arrives with it: `git switch main && git pull --ff-only`, then
  `task up`. The first build takes some minutes longer. It has to be `task up` and not a restart.
- The station now looks by itself, about 3 minutes in every 30, and stores about 5 MB a day for it. **Never** on the page, or
  `refresh.every: 0s`, turns it off.
- Settings files of earlier versions mean the same as before. No port opens by itself.
- Outside of the image a station needs the package `rtl-433` to read sensors and remotes.
- Scripts that change how long data is kept with a `manage` login get `403`. Give them an owner's login.
- **Programs**: lists of allowed values grew, such as `aircraft`, `ships`, `devices`, `video` and `pictures` in `holds`, and `data_only` and `audio_deleted` in
  `playback.reason`. Records of an RTL-SDR have `tuner_gain_db` and no `lna_gain_db`. `dropouts` and `hardware_serial` can be absent.
  `receiver.fault`, `receiver.recovered` and `antenna.changed` carry `receiver_id`. Each page above has its own list.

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

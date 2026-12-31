# AetherRF

AetherRF is a receive-only radio observation station for one or several HackRF Ones. It watches the
bands you choose on a schedule, remembers what it measured, and is explicit about every
moment it was not watching. People, agents and other authorized programs can ask
it what happened and, within limits you set, ask it to look again.

It never transmits.

## Contents

- [Status](#status): what works today and what does not yet
- [Quick start](#quick-start)
- [How it works](#how-it-works)
- [Asking the station](#asking-the-station)
- [Rules that never change](#rules-that-never-change)
- [Repository map](#repository-map)
- [Documentation](#documentation): every document, and who it is for
- [For coding agents](#for-coding-agents)
- [License](#license)

## Status

The current version is a **beta**: [Releases](docs/RELEASES.md#delivery-levels) says what that
promises, and the [changelog](CHANGELOG.md) what is in it.

| Part | State |
| --- | --- |
| Schedule, journal, coverage timeline, restart recovery, retention | Works |
| API on a local socket, and on a network port if you open it | Works |
| Logins, grants, requested scans, queue, emergency stop | Works |
| Simulation mode, diffs, scan estimates, spectra for a waterfall | Works |
| Sweeps with a HackRF, recognizing the board | Works: a HackRF One recorded its first sweep on 2026-12-24. Its measurements have not been compared with a known signal yet |
| [Several radios](docs/RECEIVERS.md) at the same time, HackRFs and RTL-SDRs, here or on another computer of the home network, each with its antenna, faults and records | Built, and tested with made-up radios. **Neither two real HackRFs nor a real RTL-SDR has been tried.** Other kinds, and showing what a second station recorded, are [planned](docs/plans/WP14.md) |
| Fault messages, such as for an unplugged or busy board | Built, and tested with the real HackRF programs but **not yet with a radio** |
| [Live view](docs/UI.md#go-live), listening to FM and NOAA weather radio, recordings | Listening **works with a HackRF One**, as the owner reported on 2026-12-26. A live view of the spectrum alone and recordings are tested with simulated and made-up signals |
| [What FM stations say about themselves](docs/STATION_TEXT.md): name, kind of program, song | Built, and tested with made-up signals but **not yet with a radio** |
| [Warnings of NOAA weather radio](docs/WEATHER_ALERTS.md) as text | Built, and tested with made-up signals but **not yet with a radio** |
| [Television](docs/TELEVISION.md) with picture and sound, live and recorded | Watching **works with a HackRF One**, as the owner reported on 2026-12-30. A recording with a radio is not confirmed yet |
| [A short list of the channels that arrive here](docs/CHANNELS.md), renewed with every scan, for the page, the API and agents | Built, and tested with made-up signals but **not yet with a radio** |
| [Refresh](docs/REFRESH.md): look again at everything that arrives here, with one press or by itself, and see what is new or busier than usual | Built, and tested with made-up signals but **not yet with a radio** |
| [Several broadcasts at once](docs/SEVERAL_BROADCASTS.md) from one radio: FM stations close to each other, the programs of a television channel, or two channels side by side | Built, and tested with made-up samples but **not yet with a radio**. Three channels are [planned](docs/plans/WP18.md) |
| [Pictures from the space station](docs/PICTURES.md), line by line and in records | Built, and tested from the samples to the picture with made-up signals but **not yet with a radio** |
| AM and shortwave radio | Not built. [Planned](docs/plans/WP15.md) |
| [Finder](docs/FINDER.md): pick a known kind of signal from 1 MHz to 6 GHz, or search, and check what your antenna picks up | Reading aircraft from it **works with a HackRF One**. The reception check and the other entries are tested with made-up signals but **not yet with a radio** |
| Every signal marked with its likely type, records filtered by it | Works. The type comes from the frequency: see [the bands](docs/BANDS.md) |
| [What changed](docs/UI.md#what-changed-and-what-it-means) in a scan, explained or marked as unexplained, and a guide to each band | Works, tested with made-up signals. Real ones may need other limits |
| [Reading the messages of aircraft](docs/DECODERS.md): who, where and how fast | **Works with a HackRF One**, as the owner showed on 2026-12-27. How many are missed is not known yet |
| [Reading the messages of ships](docs/SHIPS.md), in the same way | Built, and tested with made-up signals. **No real ship has been read yet** |
| [Map](docs/MAP.md) of those aircraft and ships, live or from records, without the internet | Works: it showed real aircraft on 2026-12-27. **No real ship yet** |
| [Where we are](docs/PLACE.md): share your location from the map, and see or ask how far away things are and in which direction | Works, off until you press a button. Tested in a browser with a made-up location, **not yet** with a real phone or a real model |
| [Where other people are](docs/PEOPLE.md): send a link from your phone, and whoever opens it shares their location if they agree, until they stop | Off until it is set up. Tested in a browser with a stand-in for Tailscale, **not yet** with a real phone or over the internet |
| [Root](docs/ROOT.md): a login does everyday work, and what only an owner may do waits for a fingerprint or a code | Works, off until you turn it on. Tested with a made-up fingerprint reader, **not yet with a real phone** |
| [Your devices](docs/DEVICES.md) in one list: what each may do and reports, asking one for less, and ending a lost one | Works. Tested in a browser and over the API, **not yet** with an app or a real phone |
| [Asking a phone](docs/PHONE_REQUESTS.md) to look again or to ask you, also through the local agent, and finding a lost one | The station's side is built and tested with made-up phones. **No app answers yet** |
| [Other sources](docs/MESH.md): a phone or a program takes part, and reports where there is a network and what comes in there. Your agent knows it by its name | Works, off until you press a button. Tested in a browser with a made-up location, **not yet** with a real phone. More than a web page can sense is [planned](docs/plans/WP23.md) |
| [Reading wireless sensors](docs/SENSORS.md), and recognizing car keys and garage remotes without ever showing their codes, except of remotes that an owner registers as their own | Built, and tested with recordings of real devices but **not yet with a radio** |
| Container that restarts itself and is given the USB bus | Works on Linux, and on WSL with Rancher Desktop and a HackRF attached. Restarting and replugging there are not yet tried |
| [Installing with one script](docs/INSTALL.md) | Works on Linux. The Windows part is tested with stand-ins but **not yet on a real Windows** |
| [Web page](docs/UI.md) | Works, tested in a browser against simulated and made-up data, and used by the owner with a HackRF to listen, read aircraft and see them on the map |
| [From a phone](docs/PHONE.md): every page fits every screen, over Tailscale, home Wi-Fi or a VPN of the router | Built, off until you turn a way in on. A real phone reached it over Tailscale on 2026-12-30. Home Wi-Fi and a router's VPN are **not yet tried** |
| [AI agents through MCP](docs/workflows/AGENTS.md), with the same logins and limits as every program, [set up on one screen](docs/UI.md#agents) | Works, off until you turn it on. Tried with Claude Code and the official Go and Python clients on simulated data |
| [Highlights](docs/HIGHLIGHTS.md) in each record, with their sources, and reviews | Works. Tested with made-up signals |
| [Looking things up](docs/LOOKUP.md): which signals are strongest, what a frequency is, how strong it was over time, the shape of a spectrum, and how each value comes about, for programs and agents | Works. Tested with made-up signals. The page does not use it yet |
| [Visuals](docs/VISUALS.md) that an agent shows: a map for what says where it is, and charts, timelines or sound for other signals | Works. Tested with made-up signals and a scripted model, **not yet** with a real one |
| [Arranging the dashboard](docs/DASHBOARD.md): drag, size and add up to eight panels on the first page, or have the local agent or a connected agent arrange them, and one click brings the usual page back | Works. Tested with made-up signals and a scripted model, **not yet** with a real one. Doing it by voice is planned |
| [Talking about what is on the page](docs/ON_THE_PAGE.md): ask for a station by name, a picture of a signal, “louder”, or what you are looking at | Works. Tested with a scripted model and made-up signals, **not yet** with a real model or a radio. Sending is not part of it |
| [Scan library](docs/LIBRARY.md): for each task the steps, how long to listen, and how to read the result, for agents and programs | Works. Every step is tested with a scripted radio, and each method says what was tried with a real one |
| [Snapshot](docs/SNAPSHOT.md): what is strongest in a record, whether it looks like its [kind](docs/KINDS.md), and where to look closer, for agents, small models and programs | Works. Tested with made-up signals, **not yet with a radio**. Made from records, and by the local agent from a live view |
| [Connecting a model of your own](docs/MODELS.md), with Ollama, LM Studio or vLLM, and testing it | Works with Ollama on Linux. A station in a container also found Ollama on Windows and its models. llama.cpp's server passed the station's test. LM Studio and vLLM are **not tried yet**. No model is needed for anything |
| [Limits that you set](docs/LIMITS.md) for the size of your computer: what the local agent and the station may do | Works. The usual values are those from before. Tested with a scripted model, **not yet** with a real one that gets more context |
| [Asking that model](docs/DISCUSS.md) on the first page about records and frequencies, with sources | Works. Asked about now, it [looks first](docs/DISCUSS.md#what-is-on-the-air-now), live or with a scan, unless you turn that off. [Sample questions](docs/ASK_SAMPLES.md) were tried once each with Qwen3.5 9B on simulated data. Most answers were right, and some were not. An owner can let it [search the internet](docs/DISCUSS.md#let-it-search-the-internet), which is off at first and **not tried** with the real services yet |
| [Tools of your own](docs/TOOL_SERVERS.md) for that model: MCP servers and other programs, each tool off until you turn it on | Works. Tested with made-up servers and MCP's own example server, and **not tried** with a real model yet |
| [Talking with the station](docs/VOICE.md): ask with your voice and hear a short answer, on a phone or a computer, without the internet | Built, off until you turn it on under Settings, Voice, also from a phone. Speaking to it from a real phone worked on 2026-12-31. **Not yet tried** with a headset. Also [hands free](docs/VOICE.md#without-a-hand), with a wake word. Radios as a microphone are [planned](docs/plans/WP20.md) |
| [Keeping an answer](docs/INTERPRETATIONS.md) with its record, apart from the evidence, and approving the scan that it recommends | Works. Tested with a scripted model and receiver |
| Connections from the station to agent systems (such as Mycelis) | Not yet: the rest of work package 5. [Planned](docs/specs/CONNECTIONS.md); the app never needs one |

The [handoff](HANDOFF.md#verified) says exactly what was verified on a physical HackRF.
Without one, the station keeps running and its timeline shows a `hardware_fault` with what to check, never invented data.

## Quick start

**To host a station** on Linux, get one file and run it. It asks before it changes anything, gets the rest, and ends at your
station's web page. On Windows, [unpack the ZIP](docs/INSTALL.md#get-the-files) and double-click `install.cmd`. [Install](docs/INSTALL.md) has the details.

```sh
curl -fsSLO https://raw.githubusercontent.com/lithix-src/aethrf/main/install.sh
bash install.sh
```

To work with the parts yourself, you need Docker with Compose and [Task](docs/TASKS.md#install-it). On Windows, work inside
WSL 2 and [set up usbipd](docs/WINDOWS_WSL.md) to hand over the HackRF.

```sh
task demo        # no radio yet? Prints a link to a simulated station
task usb:check   # can the container see the HackRF?
task up          # build the image and start the station
task status      # ask it how it is
task ui          # print the link that opens the web page, signed in as the owner
                 # then press “Go live”, or “Find” to pick what to receive
task phone:tailscale   # or phone:direct for home Wi-Fi: use it from your phone, docs/PHONE.md
task update      # later: get the newest version and start it
```

Without Task, `docker compose up -d --build` starts a station with the example
configuration. To change yours, edit `config/station.yaml`
([Configuration](docs/CONFIGURATION.md)) and run `task up` again.

To work on the code you also need Go 1.27. `task check` runs every test and linter.

## How it works

```
 config file ──> station ──> receiver ──> each HackRF One, or simulated ones
                    │
                    └─ writes ──> journal (SQLite) <── reads ── API <── web page, programs, agents
```

- The **station** runs standing duties, such as "sweep the FM band every 5 minutes".
- The **receiver** is the only part that may touch hardware.
- The **journal** keeps evidence, gaps, jobs and events on disk. It survives a power cut.
- The **API** can read the journal and has no path to the receiver, so a question can
  never cause a scan. Only an explicit, authorized request can.
- The station connects to nothing by itself. The one exception is a
  [model of your own](docs/MODELS.md), if you set one up.

[Architecture](docs/ARCHITECTURE.md) explains the parts and why they are split this way.

## Asking the station

The API answers on a Unix socket that only the station's owner can open. Other programs
use a network port, which is closed until you open it, and each needs its own login:
[Connecting clients](docs/CLIENTS.md) shows how. AI agents
connect [through MCP](docs/workflows/AGENTS.md).

`task status` uses it for you. To send requests yourself, run the station without Docker:

```sh
task code:build
export AETHERRF_CONFIG=deploy/aetherrf.example.yaml
export AETHERRF_DATA_DIR=$PWD/data AETHERRF_SOCKET=$PWD/data/aetherrf.sock
bin/aetherrf serve &

S=data/aetherrf.sock
curl --unix-socket $S http://localhost/v1/station
curl --unix-socket $S http://localhost/v1/events
curl --unix-socket $S "http://localhost/v1/coverage?from=2026-12-24T00:00:00Z&to=2026-12-25T00:00:00Z"
```

Coverage accounts for the whole window you ask about. Each moment is one of `observed`,
`simulation`, `idle`, `hardware_fault`, `receiver_unavailable`, `station_offline` or
`no_record`. The [contract](docs/specs/CONTRACT.md) says exactly what each one claims.

## Rules that never change

1. Receive only. No transmitting, replaying, jamming or intercepting private messages.
2. The station works alone: no cloud, no agent system, no model and no desktop session needed.
3. No signal, no coverage, stale data, simulation and faults are never confused.
4. Only public broadcasts can be listened to. Everything else is marked and never played.
5. Simulated data has its own directory and never mixes with real observations.
6. Reading never uses the hardware.
7. The RF amplifier and antenna power stay off unless a profile turns them on.

## Repository map

| Path | What is there |
| --- | --- |
| [`api/openapi.yaml`](api/openapi.yaml) | The API contract, split into `api/paths` and `api/schemas` |
| [`api/mcp/`](api/mcp/shared.yaml) | The tools for AI agents, as the station serves them |
| `cmd/aetherrf` | The command: `serve`, and the owner's `status`, `enroll`, `hold` and others; see `aetherrf help` |
| `internal/` | The station itself; [Architecture](docs/ARCHITECTURE.md) describes each package |
| `tests/scenario` | Acceptance scenarios run against a whole station |
| `tests/contract` | Checks of the server against the API contract |
| `tests/docs` | Runs the samples in these documents, and checks that they name what is built |
| `tests/phone` | Runs the commands that lead a phone to the station, with stand-ins for Tailscale and Windows |
| `tests/ui` | Browser tests of the web page, and the station with made-up data that they use |
| `tools/aetherrf-rx` | The receive-only program that listening and reading messages use |
| `tools/basemap` | Makes the page's map from the files of Natural Earth |
| `tools/notes` | Checks and joins the notes in `changes/` |
| [`changes/`](changes/README.md) | One note for each change that is in no version yet |
| `tests/hackrf-tools` | Records what the real HackRF programs print, for the receiver's tests, and tests `aetherrf-rx` |
| `tests/install` | Tests of the install scripts, against stand-ins for Docker and Windows |
| `tests/arch` | Checks of the rules above, file sizes and these documents |
| `Taskfile.yml`, `taskfiles/` | Every chore, grouped by what it manages; see [Tasks](docs/TASKS.md) |
| `Dockerfile`, `compose.yaml`, `compose.network.yaml`, `compose.phone.yaml`, `compose.demo.yaml` | The container; see [Deployment](docs/DEPLOYMENT.md) |
| `install.sh`, `install.cmd` | [Install](docs/INSTALL.md) or update a station. Their parts are in `deploy/` |
| [`deploy/`](deploy/aetherrf.example.yaml) | Example configuration, a systemd unit and parts of the install scripts |

## Documentation

Start with what you want to do:

| Workflow | For |
| --- | --- |
| [Use the station](docs/workflows/USE.md): see a band and what is worth a look, find changes, scan, listen, read aircraft, ships and sensors, ask your own model | Everyone |
| [Operate a station](docs/workflows/OPERATE.md): start, look after, change, share, fix | Operators |
| [Connect and run an agent](docs/workflows/AGENTS.md): set up on the page or by hand, work through a task, run many | Operators, agents, client authors |
| [Manage agents and your own model](docs/workflows/MANAGE.md): see who has access, change it, end it | Operators |
| [Develop AetherRF](docs/workflows/DEVELOP.md): the way of a change, and recipes for common ones | Developers, coding agents |
| [Use GitHub with several accounts](docs/workflows/GITHUB.md): a login for each account, pull requests, and an SSH key for this repository | Developers, coding agents |

The samples in them that ask a station are run by the tests. Everything else, by subject:

| Document | Read it to | For |
| --- | --- | --- |
| [Install](docs/INSTALL.md) | Host a station with one script, and update it | Everyone |
| [Configuration](docs/CONFIGURATION.md) | Find where a setting lives, change the settings file, and see what a mistake in it looks like | Operators |
| [Recipes and schedules](docs/PROFILES.md) | Choose in that file what the station watches, and how often | Operators |
| [Web page](docs/UI.md) | Open the page, use each screen, and see what it cannot do yet | Everyone |
| [Use the station from a phone](docs/PHONE.md) | Open a way in for your phone, sign it in, and end it | Operators |
| [Finder](docs/FINDER.md) | Pick what to receive, check your reception, and do both from a program. With samples | Everyone, agents |
| [Several radios](docs/RECEIVERS.md) | Add a second HackRF, an RTL-SDR or one on another computer, choose which one scans, and see which other receivers are planned. With samples | Everyone, agents |
| [Highlights](docs/HIGHLIGHTS.md) | See what stands out in a record, by which rules, and mark it as reviewed. With samples | Everyone, agents |
| [Look things up](docs/LOOKUP.md) | Ask what a frequency is, how it behaved and how a value came about, from a program or as an agent. With samples | Everyone, agents |
| [Show a signal](docs/VISUALS.md) | See which picture fits which signal, and have an agent show it to you. With samples | Everyone, agents |
| [Arrange the dashboard](docs/DASHBOARD.md) | Choose what the first page shows, by hand, by asking, over the API or as an agent, and get the station in five lines. With samples | Everyone, client authors, agents |
| [Talk about what is on the page](docs/ON_THE_PAGE.md) | Ask for stations by name, change what plays, see a signal, and have another agent know the page. With samples | Everyone, client authors, agents |
| [Scan library](docs/LIBRARY.md) | Have an agent do a task well, and add what you know about your place. With samples | Everyone, agents |
| [Find out why something failed](docs/LOGS.md) | Read the log on the computer, over the API or as an agent, and look up each code. With samples | Everyone, agents |
| [Methods](docs/METHODS.md) | Read each method in the scan library | Everyone, agents |
| [Snapshot](docs/SNAPSHOT.md) | Read a record that is already measured, judged and ranked, and see by which rules. With samples | Everyone, agents |
| [Kinds of signals](docs/KINDS.md) | See for 24 kinds what to check first, what good, weak and false ones look like, and what they are confused with | Everyone, agents |
| [How the station gets its results](docs/PROCESSING.md) | Follow each step from the antenna to a record, with its numbers and what it loses | Everyone, agents |
| [Warnings of NOAA weather radio, as text](docs/WEATHER_ALERTS.md) | See what was sent while someone listened, for which counties and until when. With samples | Everyone, agents |
| [Listen, and read what a station sends](docs/STATION_TEXT.md) | See the name and the song of an FM station, on the page, over the API or as an agent. With samples | Everyone, agents |
| [Refresh](docs/REFRESH.md) | See what arrives here now, what is new or busier than usual, and look again, on the page, over the API or as an agent. With samples | Everyone, agents |
| [Channels](docs/CHANNELS.md) | What can be watched and heard here now, how that list is made, kept and renewed. With samples | Everyone, agents |
| [Several broadcasts at once](docs/SEVERAL_BROADCASTS.md) | Play and record more than one at a time, and see what fits, on the page, over the API or as an agent. With samples | Everyone, agents |
| [Watch television](docs/TELEVISION.md) | See and record a television channel, on the page, over the API or as an agent, and what it needs. With samples | Everyone, agents |
| [Recordings](docs/RECORDINGS.md) | Find, play and save what you recorded, and delete it, on the page or over the API. With samples | Everyone, owners |
| [Pictures from the space station](docs/PICTURES.md) | Receive the pictures that it sends on a few days a year, know when to look, and get them over the API or as an agent. With samples | Everyone, agents |
| [Read messages](docs/DECODERS.md) | See what can be read and how it is shown, and which aircraft are near, on the page, over the API or as an agent. With samples | Everyone, agents |
| [Read ship messages](docs/SHIPS.md) | See which ships are near, in the same ways. With samples | Everyone, agents |
| [See aircraft and ships on a map](docs/MAP.md) | See where they were, what each marker means, and get the positions into your own program. With samples | Everyone, agents |
| [Show where we are](docs/PLACE.md) | Share your location, see and ask how far away things are, and know who learns it and who does not. With samples | Everyone, agents |
| [See where other people are](docs/PEOPLE.md) | Send someone a link with which they share where they are, know what they see, and set up the one public page for it. With samples | Owners |
| [Other sources](docs/MESH.md) | Let a phone or a program of yours take part, read what they found together, and know what is kept. With samples | Everyone, agents |
| [Root](docs/ROOT.md) | Let what only owners may do wait for your fingerprint, for 15 minutes at a time, and what to do when the phone is lost. With samples | Owners, client authors |
| [Your devices](docs/DEVICES.md) | See every phone, browser and receiver that has a login, ask one to report less, and end a lost one. With samples, and what an app has to do | Owners, client authors |
| [What a phone does for you](docs/PHONE_REQUESTS.md) | Ask your own phone to look again or to ask you, and find it when it is lost. With samples, and what an app has to do | Owners, client authors |
| [Read sensors and remotes](docs/SENSORS.md) | See what sensors near you measure and which remotes are pressed, what is never shown, and how to register a remote of your own. With samples | Everyone, agents |
| [Connect a model](docs/MODELS.md) | Connect a model that you run yourself, test it, and see what can leave the station. With samples | Operators, agents |
| [Set up a model server](docs/MODEL_SERVERS.md) | Set up Ollama on Windows or Linux, LM Studio, vLLM or another server for the station, check it, and fix the connection | Operators |
| [Try a model](docs/MODEL_TRIAL.md) | Find out with one command how well a model answers the station's questions, on simulated data | Operators |
| [Limits](docs/LIMITS.md) | Let a large computer do more and a small one less, and see what each limit does. With samples | Operators, agents |
| [Ask the local agent](docs/DISCUSS.md) | Ask your model about what was recorded, check its sources, and do it from a program. With samples | Everyone, client authors |
| [Tools of your own](docs/TOOL_SERVERS.md) | Connect MCP servers and other programs that the local agent works with, and decide what may be sent. With samples | Owners |
| [Talk with the station](docs/VOICE.md) | Turn speech on, choose a microphone and a voice, and do it from a program. With samples | Everyone, client authors |
| [Keep what someone made of a record](docs/INTERPRETATIONS.md) | Keep an answer or a text of an agent next to its record, and approve the scan that it recommends. With samples | Everyone, client authors, agents |
| [Sample questions](docs/ASK_SAMPLES.md) | Ask what works, know what a good answer has in it, and send the same from a program. With samples | Everyone, client authors |
| [Ask from a service](docs/ASK_FROM_A_SERVICE.md) | Let Mycelis or another program use the local agent over the API. With samples | Client authors |
| [Outputs for services](docs/OUTPUTS.md) | Show the station's texts, pictures, sound and lists in your own program, and notice new kinds by itself. With samples | Client authors, agents |
| [Start from a service](docs/START_FROM_A_SERVICE.md) | Have the station make sound, television, pictures, messages and scans from your own system, live or not, and find out why not. With samples | Client authors, agents |
| [Brief for a service](docs/workflows/SERVICE_BRIEF.md) | Paste it to the agent that builds the connection in Mycelis or another system | Client authors, agents |
| [What you can look for](docs/SIGNALS.md) | See every kind of signal the finder knows, and how easy it is to receive | Everyone |
| [Bands](docs/BANDS.md) | See what is on each frequency, how to read it, and what the station can do with it | Everyone |
| [Changelog](CHANGELOG.md) | See what each version brings, and what to do when upgrading | Everyone |
| [Notes](changes/README.md) | See what is on `main` and in no version yet, and write the note of a change | Everyone, agents |
| [License](docs/LICENSING.md) | See what you may do with AetherRF, what to do if you change it, and which parts belong to others | Everyone |
| [Releases](docs/RELEASES.md) | See what a version number promises, and how to publish or run one | Operators, developers |
| [Deployment](docs/DEPLOYMENT.md) | Run, back up and upgrade a station | Operators |
| [Windows and WSL](docs/WINDOWS_WSL.md) | Connect a HackRF through usbipd, update its firmware, fix problems | Operators |
| [Connecting clients](docs/CLIENTS.md) | Log in, mint grants, request scans and handle refusals | Client authors, agents, operators |
| [Tasks](docs/TASKS.md) | Install and use the task runner | Everyone |
| [Architecture](docs/ARCHITECTURE.md) | Understand the parts before changing them | Developers, agents |
| [Contract](docs/specs/CONTRACT.md) | Call the API, or interpret what it returns | Client authors, agents |
| [MCP contract](docs/specs/MCP.md) | See the tools that agents get, their answers and errors | Agents, client authors |
| [Authority matrix](docs/specs/AUTH_MATRIX.md) | See who may do what | Client authors, agents |
| [Hardware adapter](docs/specs/HARDWARE_ADAPTER.md) | See profile limits, HackRF facts and fault meanings | Developers, agents |
| [Agent connections](docs/specs/CONNECTIONS.md) | See the rules for optional models and agent systems, and what is planned | Everyone |
| [Scenarios](docs/specs/SCENARIOS.md) | See what has to be proven, and by which work package | Developers, agents |
| [Install plan](docs/plans/INSTALL.md) | See why the install scripts work the way they do | Developers, agents |
| [Work package 1 plan](docs/plans/WP1.md) | See why the core station is built the way it is | Developers, agents |
| [Work package 2 plan](docs/plans/WP2.md) | See why logins, grants and the queue work the way they do | Developers, agents |
| [Work package 3 plan](docs/plans/WP3.md) | See why the receiver works the way it does | Developers, agents |
| [Work package 4 plan](docs/plans/WP4.md) | See why the web UI works the way it does | Developers, agents |
| [Work package 5 plan, connecting an agent](docs/plans/WP5-CONNECT.md) | See why the Agents screen works the way it does | Developers, agents |
| [Work package 5 plan, logs](docs/plans/WP5-LOGS.md) | See why the log has the form it has, and who may read it | Developers, agents |
| [Work package 5 plan, MCP](docs/plans/WP5-MCP.md) | See why the MCP endpoint works the way it does | Developers, agents |
| [Work package 5 plan, scan library](docs/plans/WP5-LIBRARY.md) | See why the scan library works the way it does | Developers, agents |
| [Work package 5 plan, snapshot](docs/plans/WP5-SNAPSHOT.md) | See why the snapshot and the kinds of signals work the way they do | Developers, agents |
| [Work package 5 plan, outputs](docs/plans/WP5-OUTPUTS.md) | See why services read one list of outputs, and what keeps it complete | Developers, agents |
| [Work package 6 plan](docs/plans/WP6.md) | See why live view, listening and labels work the way they do | Developers, agents |
| [Work package 5 plan, general scan](docs/plans/WP5-GENERAL.md) | See why a scan of any range works the way it does | Developers, agents |
| [Work package 7 plan](docs/plans/WP7.md) | See why the finder works the way it does, and its sources | Developers, agents |
| [Work package 8 plan](docs/plans/WP8.md) | See how a signal is played from where it is shown, and what cannot be played | Developers, agents |
| [Work package 9 plan](docs/plans/WP9.md) | See why the messages of aircraft, ships, sensors and remotes are read the way they are, and what stays unread | Developers, agents |
| [Work package 10 plan](docs/plans/WP10.md) | See why the map works the way it does, and where its coasts come from | Developers, agents |
| [Work package 11 plan](docs/plans/WP11.md) | See why highlights, lookups and the local agent work the way they do, and what is planned | Everyone |
| [Work package 12 plan](docs/plans/WP12.md) | See why the page adapts to a phone the way it does, and how a phone gets in | Developers, agents |
| [Work package 13 plan](docs/plans/WP13.md) | See why agents point at visuals and the station draws them | Developers, agents |
| [Work package 14 plan](docs/plans/WP14.md) | See why several radios work the way they do, and what other receivers need | Developers, agents |
| [Work package 15 plan](docs/plans/WP15.md) | See what each kind of signal can become, which radio it needs, and what comes next, such as weather satellites | Everyone |
| [Work package 16 plan](docs/plans/WP16.md) | See why the page does what the local agent is asked, and the model gets a list | Developers, agents |
| [Work package 17 plan](docs/plans/WP17.md) | See why limits are settings, which are not, and who may change them | Developers, agents |
| [Work package 18 plan](docs/plans/WP18.md) | See how one radio could play several broadcasts at once, what was measured, and what a service gets. Parts 1 and 2 are built | Everyone |
| [Work package 19 plan](docs/plans/WP19.md) | See why agents arrange the first page with pointers, and what they can never move | Developers, agents |
| [Work package 20 plan](docs/plans/WP20.md) | See how talking with the station works, which programs were measured, and what each radio service allows | Everyone |
| [Work package 21 plan](docs/plans/WP21.md) | See how the local agent knows the page and the stations, and why it never guesses a name | Developers, agents |
| [Work package 22 plan](docs/plans/WP22.md) | See how the station learns where people are only from them, and how other phones will share it | Everyone |
| [Work package 24 plan](docs/plans/WP24.md) | See how the owner will administer the station from away, and what a phone offers the local agent. The station's side is built | Everyone |
| [Speed plan](docs/plans/SPEED.md) | See what was measured, what became faster and why, and what was left alone | Developers, agents |
| [Quick on a phone, plan](docs/plans/QUICK_ON_A_PHONE.md) | See what a phone waited for, what became faster, and how an update still shows at once | Developers, agents |
| [Handoff](HANDOFF.md) | See what was verified, what was not, and what comes next | Developers, agents |
| [What was verified before](docs/VERIFIED.md) | See the checks of work packages 3 to 11 | Developers, agents |
| [CLAUDE.md](CLAUDE.md) | Follow the rules for changing this repository | Agents |

## For coding agents

1. Read [CLAUDE.md](CLAUDE.md). Its invariants outrank convenience.
2. Check [Status](#status) above, the [handoff](HANDOFF.md) and the newer [notes](changes/README.md). Documents under `docs/specs` describe the target, and
   each says what is not built yet.
3. Follow [Develop AetherRF](docs/workflows/DEVELOP.md) for the steps of a change.
4. Look up the behavior in the [contract](docs/specs/CONTRACT.md) before you read code.
5. Change the document in the same commit as the behavior. `tests/arch` fails if a link
   breaks, if a document cannot be reached from this page, or if a file passes 400 lines.

## License

Copyright (C) 2026 Makeintellex, LLC

[GNU Affero General Public License 3.0](LICENSE), and no other version. You may use, change and share AetherRF, also for money. If you
pass a changed version on, or let others use one over a network, you have to offer them its source under the same license.
[What that means for you, and what is not ours](docs/LICENSING.md).

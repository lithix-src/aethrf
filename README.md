# AetherRF

AetherRF is a receive-only radio observation station for the HackRF One. It watches the
bands you choose on a schedule, remembers what it measured, and is explicit about every
moment it was not watching. People, Mycelis agents and other authorized programs can ask
it what happened, and later, within limits you set, ask it to look again.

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

## Status

| Part | State |
| --- | --- |
| Schedule, journal, coverage timeline, restart recovery, retention | Works |
| Read API on a local socket | Works |
| Observing with a real HackRF, and simulation mode | Not yet: work package 3 |
| Network API, logins, grants, requested scans, emergency stop | Not yet: work package 2 |
| Web UI | Not yet: work package 4 |
| Mycelis and Soma integration | Not yet: work package 5 |

Until work package 3, a running station has no way to use the radio. It says so: its
timeline shows `receiver_unavailable`, never invented data and never a hardware fault.
Nothing has been verified on a physical HackRF yet.

## Quick start

You need Linux, or WSL 2 on Windows, and Go 1.27.

```sh
go build -o bin/aetherrf ./cmd/aetherrf

# Run it as yourself, with its files in ./data
export AETHERRF_CONFIG=deploy/aetherrf.example.yaml
export AETHERRF_DATA_DIR=$PWD/data AETHERRF_SOCKET=$PWD/data/aetherrf.sock
bin/aetherrf check-config
bin/aetherrf serve
```

In a second terminal, with the same exports, run `bin/aetherrf status`. Every setting is
described in [Configuration](docs/CONFIGURATION.md).

## How it works

```
 config file ──> station ──> receiver ──> HackRF One   (work package 3)
                    │
                    └─ writes ──> journal (SQLite) <── reads ── API <── you, agents
```

- The **station** runs standing duties, such as "sweep the FM band every 5 minutes".
- The **receiver** is the only part that may touch hardware.
- The **journal** keeps evidence, gaps, jobs and events on disk. It survives a power cut.
- The **API** can read the journal and has no path to the receiver, so a question can
  never cause a scan.

[Architecture](docs/ARCHITECTURE.md) explains the parts and why they are split this way.

## Asking the station

The API answers on a Unix socket that only the station's owner can open.

```sh
S=data/aetherrf.sock
curl --unix-socket $S http://localhost/v1/station
curl --unix-socket $S http://localhost/v1/duties
curl --unix-socket $S http://localhost/v1/events
curl --unix-socket $S "http://localhost/v1/coverage?from=2026-12-24T00:00:00Z&to=2026-12-25T00:00:00Z"
```

Coverage accounts for the whole window you ask about. Each moment is one of `observed`,
`simulation`, `idle`, `hardware_fault`, `receiver_unavailable`, `station_offline` or
`no_record`. The [contract](docs/specs/CONTRACT.md) says exactly what each one claims.

## Rules that never change

1. Receive only. No transmitting, replaying, jamming or intercepting private messages.
2. The station works alone: no cloud, no Mycelis and no desktop session needed.
3. No signal, no coverage, stale data, simulation and faults are never confused.
4. Simulated data has its own directory and never mixes with real observations.
5. Reading never uses the hardware.
6. The RF amplifier and antenna power stay off unless a profile turns them on.

## Repository map

| Path | What is there |
| --- | --- |
| [`api/openapi.yaml`](api/openapi.yaml) | The API contract, split into `api/paths` and `api/schemas` |
| `cmd/aetherrf` | The command: `serve`, `status`, `health`, `check-config`, `version` |
| `internal/` | The station itself; [Architecture](docs/ARCHITECTURE.md) describes each package |
| `tests/scenario` | Acceptance scenarios run against a whole station |
| `tests/contract` | Checks of the server against the API contract |
| `tests/arch` | Checks of the rules above, file sizes and these documents |
| [`deploy/`](deploy/aetherrf.example.yaml) | Example configuration |

## Documentation

| Document | Read it to | For |
| --- | --- | --- |
| [Configuration](docs/CONFIGURATION.md) | Set up a station, profiles, duties and retention | Operators |
| [Architecture](docs/ARCHITECTURE.md) | Understand the parts before changing them | Developers, agents |
| [Contract](docs/specs/CONTRACT.md) | Call the API, or interpret what it returns | Client authors, agents |
| [Authority matrix](docs/specs/AUTH_MATRIX.md) | See who may do what (work package 2) | Client authors, agents |
| [Hardware adapter](docs/specs/HARDWARE_ADAPTER.md) | See profile limits, HackRF facts and fault meanings | Developers, agents |
| [Scenarios](docs/specs/SCENARIOS.md) | See what has to be proven, and by which work package | Developers, agents |
| [Work package 1 plan](docs/plans/WP1.md) | See why the core station is built the way it is | Developers, agents |
| [CLAUDE.md](CLAUDE.md) | Follow the rules for changing this repository | Agents |

## For coding agents

1. Read [CLAUDE.md](CLAUDE.md). Its invariants outrank convenience.
2. Check [Status](#status) above. Documents under `docs/specs` describe the target, and
   each names the work package that delivers it.
3. Look up the behavior in the [contract](docs/specs/CONTRACT.md) before you read code.
4. Change the document in the same commit as the behavior. `tests/arch` fails if a link
   breaks, if a document cannot be reached from this page, or if a file passes 400 lines.

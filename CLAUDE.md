# AetherRF

Receive-only observation station for one or several HackRF Ones: environmental memory and governed
actuation with its own UI and API. Agent systems (Mycelis is one) and models are optional. Go, single static binary.

## Invariants (never trade these away)

- **Naming:** `aetherrf` for packages, services and binaries; `AETHERRF_*` for
  environment variables. The old prototype name must not appear.
- **Receive-only:** no TX, replay, jamming, interception of private communications,
  or arbitrary shell/OS execution. Hardware runs only station-owned, parameterized
  profiles. Only `internal/receiver` may start a process. Only public
  broadcasts (`internal/bands`) can become sound, and raw samples are never stored or sent.
  The code of a remote never leaves `internal/devices`, except one that an owner registered as their own ([docs](docs/SENSORS.md#what-is-never-shown)).
- **Independent:** the station cold-starts, observes, records, detects faults and
  survives reboots with no agent system, model, cloud or desktop session.
- **Epistemic honesty:** never conflate no signal, no coverage, stale data,
  simulation, hardware fault and unavailable software. Simulated data lives in its
  own directory and never enters a live journal. Never interpolate a gap.
- **Reads never actuate:** `internal/api` cannot import a receiver, and `internal/mcp` only calls the API. Only `operate` and
  `admin` operations may reach `api.Control`.
- **RF amp and bias-tee default OFF.**
- **Contract first:** tests and `api/openapi.yaml` are committed before the code.
  Never weaken, skip or edit an existing contract or scenario test to make code pass.
- **One log:** only `internal/logs` writes it, as a kind of its list with its fields. No secret, code, serial number or place
  goes in ([docs](docs/LOGS.md)).
- No hardware claim without a HackRF attached to the machine that ran the check.

## Specs (source of truth, in this order when they disagree)

- `api/openapi.yaml` and, for agents' tools, `api/mcp/` ([explained](docs/specs/MCP.md)): the machine-checked contracts
- @docs/specs/CONTRACT.md
- @docs/specs/AUTH_MATRIX.md
- @docs/specs/HARDWARE_ADAPTER.md
- @docs/specs/SCENARIOS.md, continued in `docs/specs/SCENARIOS_MORE.md`

## Working rules

- Work packages run in order, one fresh session each: WP1 core station and journal,
  WP2 auth, grants and contention, WP3 receiver adapter, WP4 operator UI, WP5
  optional agent and model connections (`docs/specs/CONNECTIONS.md`), Mycelis first. The
  owner put WP6 before WP5: live view, listening, labels, and then explained changes. WP7 is the
  finder and the reception check. WP8 is hearing a signal from where it is shown. WP9 reads messages: aircraft first, then ships
  and sensors, before the rest of WP5. WP10 is the map of aircraft and ships. WP11 is highlights
  and lookups, the connection to a model, asking it, letting it scan, search the internet and use the owner's own tool servers (`docs/TOOL_SERVERS.md`), which are built. WP12 is every screen size and the station from a phone. WP13 is visuals that an agent shows.
  WP14 is several radios: HackRFs and RTL-SDRs beside them are built, also on another computer in the home network. A second station is next. WP15 is what else a signal can become: text of FM
  stations, then television, then AM.
  WP16 is what the page does when the local agent is asked.
  WP17 is limits that the owner sets, which is built. A new limit goes into `internal/limits`, unless it protects rights or safety.
  WP18 is several broadcasts at once from one radio: those that lie close together and two television channels side by side are built, wider pieces are planned.
  WP19 is the first page that agents arrange, which is built. A new panel goes into `internal/dashboard`, and never one for what has to stay in sight.
  WP20 is talking with the station: part 1, press to talk, is built. Sending over a radio of the owner's own is planned as part 4, off until its setup, as `docs/plans/WP20.md` says. The HackRF never sends.
  WP21 is agents that know the page, which is built. A new screen, control or action goes into `internal/page`.
  WP22 is where we are, of which parts 1 to 3 are built. A place comes only from the person who is there and agreed, and goes into no log, event, record, test or picture. `internal/guest` serves the page behind a link and nothing else, because it may face the internet.
  WP23 is a mesh of other sources, of which parts 1 and 2 are built. A new kind of finding goes into `internal/mesh`, and never one that identifies a phone, network or device.
  WP24 is administering from away and what a phone offers the agent, of which part 1, [root](docs/ROOT.md), is built. An operation for owners only needs nothing more: `internal/authority` asks for root.
  WP25 is what the local agent [remembers](docs/MEMORY.md), which is built. Only a person's own words become a note, never those of a model, a tool or a radio, and a note is no evidence.
- Plan first (`docs/plans/WPn.md`), commit tests, then implement.
- Schema changes are new files in `internal/journal/migrations/`. Never edit a
  released migration.
- Samples in the documents that `tests/docs/samples_test.go` lists run in `tests/docs`. A new document with samples is added to
  that list, on a line of its own. How to add an operation or a tool:
  `docs/workflows/DEVELOP.md`.
- A new form of output, such as video, goes into `internal/outputs` in the same change, so that services find it ([steps](docs/workflows/DEVELOP.md#an-output)).
- No file over 400 lines, code or docs. Split by responsibility.
- `README.md` is the entry point for people and agents. Every document is reachable
  from it, and a change in behavior changes its document in the same commit.
- A change that a user or client can notice is told in the change's own note, a new file in
  `changes/` ([how](changes/README.md)). Only a release edits `CHANGELOG.md`.
  `docs/RELEASES.md` says how versions work. Branches are deleted once merged, never pushed to
  afterwards, and cleared with `task branch:clean`. A version tag is never moved, deleted or used again.
- Finish with the note's `Handoff` section: passing tests, command output, open edge cases. Only a release,
  or a result from a radio, edits `HANDOFF.md`.

## Commands

```sh
task                 # list everything, grouped by what it manages
task check           # lint, all tests with the race detector, config: before every handoff
task code:test -- -run TestG ./tests/scenario
task up              # build the image and run the station in Docker
```

Pull requests and everything else on GitHub: `task gh:pr-create -- ...` or `task gh:run -- ...`, never bare `gh` or `gh auth switch`,
because agents with other accounts share the computer. Only a cloud session, which has its own GitHub access and no profile, uses that
access instead ([docs](docs/workflows/GITHUB.md)).

New chores go in `taskfiles/`, in the file for the thing they manage.

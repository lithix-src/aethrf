# Develop AetherRF

How a change is made, for people and coding agents. Back to the [README](../../README.md).
The rules are in [CLAUDE.md](../../CLAUDE.md), and the parts in
[Architecture](../ARCHITECTURE.md).

## Set up

You need Go 1.27, `curl`, `jq` and [Task](../TASKS.md#install-it), which fetches the linter. Node.js
for the page's tests, Docker for the image. No radio: every test uses a scripted or a simulated one.

```sh
git clone https://github.com/lithix-src/aethrf && cd aethrf
task check
```

Without Task, run the command that the task in `taskfiles/` names. The tests with the race detector are `sh tools/race/run.sh`.

## The way of a change

1. **Branch** from the newest `main`, for one purpose: `git switch -c my-change origin/main`.
2. **Plan** in `docs/plans/`, if it is a work package. Look up today's behavior in the
   [contract](../specs/CONTRACT.md) first.
3. **Contract**: change `api/openapi.yaml` or `api/mcp/`, and the document that explains it.
4. **Tests**: write and commit them before the code. Never weaken an existing one.
5. **Code**, with its documents and samples in the same commit.
6. **`task check`**, plus `task ui:test` after a change to the page or the API, and
   `task image:check` after one to the container. A new step in the `Dockerfile` should name a path of ours,
   so that `tools/image-clean` can tell its old cache from that of other projects.
   What `task up` and `task update` do, `install.sh` does too: change both, and run `task install:check`.
7. **[Note](../../changes/README.md#write-one)**: one new file in `changes/`, with what a user or client can
   notice, what was verified and how, and what was not. Leave the changelog and the handoff alone:
   they get it when a [version](../RELEASES.md#publish-one) is made.
8. **Pull request** to `main`, and nothing in it that belongs to another change. Say what was run,
   and what was not. On your own computer use `task gh:pr-create -- …`, never bare `gh`: [GitHub profiles](GITHUB.md).
9. **The branch goes** once it is merged. GitHub deletes it, and `task branch:clean` what is left, also in your copy. Do not push to it
   again: [Branches](../RELEASES.md#branches).

While you work, run only what you touched:

```sh
task code:test -- -run TestO_ ./tests/scenario
```

## Run it from source

```sh
task code:build
mkdir -p data
export AETHERRF_CONFIG=$PWD/deploy/aetherrf.example.yaml AETHERRF_MODE=simulation
export AETHERRF_DATA_DIR=$PWD/data AETHERRF_SOCKET=$PWD/data/aetherrf.sock
export AETHERRF_LISTEN=127.0.0.1:8437 AETHERRF_MCP=true
bin/aetherrf serve &
bin/aetherrf enroll --name me --kind standalone --level manage
bin/aetherrf sign-in
```

## Recipes for common changes

### An API operation

1. Add it to `api/paths/` and `api/schemas/`, with its `x-aetherrf-tier`.
2. Add it to the [authority matrix](../specs/AUTH_MATRIX.md) and to
   `tests/contract/authority_test.go`, which tries it as every kind of caller.
3. Write its scenario in `tests/scenario`. Answers are checked against the contract for you.
4. Add the route in `internal/api`. Reads use the `Reader`. Changes go through `Control` to
   the station's loop, which checks the permission again.
5. Decide whether agents need a tool for it, and whether it gives [an output](#an-output).

### An MCP tool

1. Describe it in `api/mcp/`: what it needs, input, output. Write the description for a model
   that knows nothing else: when to use it, and what it costs.
2. Add it to `tests/contract/mcp_test.go`, and use it in a scenario with
   `testkit.Use`, which checks the answer, its schema and its `next_actions`.
3. Write the function in `internal/mcp` and name it in the `work` map in `manage.go`. It may
   only call the API: `tests/arch` fails if it reaches for the station.
4. Update the [MCP contract](../specs/MCP.md#tools), and [the agents' workflow](AGENTS.md) if it
   changes how a task is done.

Give a tool to a model only if no secret passes through it and it cannot raise permissions.
Keep answers short.

### A kind of signal

A band or a type goes into `internal/bands`, with its guide and why it can or cannot be played. What
people look for goes into `internal/finder`. Then run `task docs:bands`. What may be played is a
limit of its own: widening it is the owner's decision.

### A visual

Which visual fits a type, in which order, and how to read it is in `internal/visual`. Then run `task docs:bands`. What draws it is in
`js/parts/drawers.js`. A new name also goes into the enums of `api/schemas/visuals.yaml` and `api/mcp/visuals.yaml`.

It is an output, too.

### A block on a page

`card({ is: 'measured' }, …)` from `parts/fields.js` makes one. `is` is one of `measured`, `heard`, `act`, `station`, `set`, `know`,
`agent` and `attention`, which gives its edge and the word above its heading; `is: ['heard', 'On the air']` has a word of its own. A
`region` takes `...block('measured')`. [What the colors mean](../UI.md#find-your-way-around) is the same on every page, so no block has a
color in its own style, and `attention` is only for what needs someone. `tests/ui/specs/frame.spec.js` finds a block without a word.

### The layout of a block

A card can be narrow on a wide screen, as in the column beside the chat or in a small panel. So what is in a card goes by the width of
that card, and only the frame of the page by the window. Every `.card` is a size container with the name `place`:

```css
@container place (max-width: 672px) { .blocks thead { display: none; } }
```

A row of a `.list` needs nothing: what does not fit beside its text goes below it. `tests/ui/specs/layout.spec.js` opens every page and
every panel at widths from 360 to 1920 pixels, and fails if something leaves the window, text and buttons lie on each other, or
text is squeezed into a column of words. Add a new page or panel to its lists. Zooming in is a narrower window, so it is covered too.

```sh
task ui:test -- layout.spec
```

### An output

An output is a form in which people take in what the station has: a text, a picture, sound or a list. Services such as Mycelis read
[the list](../OUTPUTS.md) and show new ones by themselves, so every new one goes into it, in the same change:

1. Put an entry in `internal/outputs/outputs.go`: its name, form, how to show it, which classes make it, and where its data is. A new way
   to get an old one is a new line in its `Data`.
2. Add a line to `History` in `history.go`, with the next number and what a service has to know.
3. Run `task docs:bands`, and write a section with a sample in [the guide](../OUTPUTS.md).

4. Name it in [the brief](SERVICE_BRIEF.md), and if it has a class of its own, say in [Start from a service](../START_FROM_A_SERVICE.md#3-start-one-and-read-it)
   what its job needs.

`internal/outputs` and `tests/docs/outputs_test.go` fail if one is missing. An operation, a tool, a value of `holds` or a line of
the live stream that is no output goes on the list in that test, with the reason.

The local agent tells people of a new output by itself, because its list of what the station can do comes from there, too.

### What to check in a kind

What someone should look for goes into `internal/library/kinds/table`: width, shape, pattern, good, weak and false ones. Give
each limit a `source`. One without it is shown as our judgement. What the station cannot measure goes under
`needs_processing`, never under `look_for`. Then run `task docs:bands`. How a signal is judged is in
`internal/snapshot`, and [explained](../SNAPSHOT.md#how-it-judges).

### A method

A better way to do a task goes into `internal/library/methods`, in [this form](../LIBRARY.md#what-is-in-a-method). Then run
`task docs:bands`. Write under `tried` only what was done with a radio, and update it when that changes. Scenario Z
follows every step, and the test names a value that it does not know yet.

### A profile class or decoder

Read [the hardware adapter](../specs/HARDWARE_ADAPTER.md#profile-classes). It needs a parameter
type, limits, an adapter in `internal/receiver`, a simulated version, and typed parameters
only: never a command or device string from a client.

A decoder is best a pure package that turns samples into results, like `internal/adsb`, `internal/ais` or `internal/devices`, with
samples made for its tests. Do not decode what is private, and ask the owner first if a signal can
identify a person or their belongings. [Architecture](../ARCHITECTURE.md#messages) says which parts
are shared, and [work package 9](../plans/WP9.md#what-it-does-not-do) what is not read, and why.

### A stored field

Add the next file in `internal/journal/migrations`. Never edit one that was merged.

### A question to the journal

A journal can hold hundreds of thousands of records. If the page or an agent asks something often, add it to
`internal/journal/plans_test.go`, which fails if SQLite would read a whole table for it. Usual reasons are a condition inside an `OR`,
and a period that only limits the end of a record: say also when it can have started. [What that cost before](../plans/SPEED.md).

### A setting

Add it to `internal/config` with a test, in the section of its subject or in a new one, and to
[Configuration](../CONFIGURATION.md). It needs a default, so that a file without it goes on working. A check starts its message with
the name of the setting, such as `retention.audio`: the line comes from that. If a new user may want it, add it to
[the starting file](../../deploy/aetherrf.example.yaml), after a `# ` if it is off at first. A test turns all of those on. What is
secret goes into `.env`, and what an owner should confirm by hand only on the page: [where a setting
lives](../CONFIGURATION.md#where-a-setting-lives).

### An entry in the log

Add its kind to `internal/logs/kinds.go`, with what it means and what to do if it is a problem, and to [the
list](../LOGS.md#every-code). Write it with `s.log.Write(logs.YourKind, logs.Fields{…})`. Every problem that someone may ask about gets one.
There is no other way to log, and a new field goes into `logs.Fields` and the contract. Never put in what a caller sent,
or what a server or a model said.

### A chore

Add a task to the file in `taskfiles/` for the thing it manages, and to
[Tasks](../TASKS.md).

## Documents and samples

- Every document is reachable from the README, and no file has more than 400 lines.
  `tests/arch` checks both, and every link.
- Say what is built and what is planned, and never mix the two.
- A shell block that starts below `<!-- sample, prints "text" -->` runs in the tests, in
  order with the others in its file. It fails if a request is refused or the text is missing.
  A document with its first sample also goes into `documents` in `tests/docs/samples_test.go`.
- The samples run with the logins that the document has its reader create, so that a login which
  cannot do a later step fails the test. Put `<!-- login, sets TOKEN -->` above a shell block with one
  `task access:enroll` and `export TOKEN=...`. `MANAGER_SECRET`, `BROKER_SECRET` and `OWNER_SECRET` work the
  same way. The test sets `AETHERRF` by itself.
- Write steps, not descriptions: the command, what it should show, and what to do if it does not.
- `task docs:samples` runs them. It also fails if a document names a `task` that does not exist, or if a new
  setting, variable, event, API operation, tool, package or document is not described where it belongs. It
  cannot tell whether a sentence is still true: search the documents for what your change replaces.
- `task docs:bands` writes [the band table](../BANDS.md), [the list of signals](../SIGNALS.md), [the
  processing](../PROCESSING.md) and [the methods](../METHODS.md) from the code. A new step or limit in how something is received belongs in
  `internal/processing`, so that the station can explain it.

# Architecture

One process, one journal, one or [several radios](RECEIVERS.md). Back to the [README](../README.md).

## Packages

| Package | Responsibility | Must not |
| --- | --- | --- |
| `cmd/aetherrf` | Parse arguments, pick a receiver, start the daemon | Hold logic |
| `internal/devicecert` | The certificate of the port for the owner's [other devices](PHONE.md) | Know about the station |
| `internal/daemon` | Owner socket, optional network ports, start and stop order | Know about schedules |
| `internal/authority` | Who may do what, and credentials; pure | Do I/O |
| `internal/station` | Schedule, queue, admission, stopping, clock checks, judging evidence | Speak SQL or HTTP |
| `internal/receiver` | The only path to hardware, and the only package that may start a process | Invent data |
| `internal/radios` | The kinds of radio, and what the USB numbers of a device say it is; pure | Open a radio |
| `internal/radiolink` | The protected way to a [radio on another computer](RECEIVERS.md#on-another-computer): `share-radio` there, the station's side of it, and the keys in a file of their own | Send a key or a command to a computer that did not prove who it is, or go on without protection |
| `internal/receiver/hackrf` | Runs `hackrf_info`, `hackrf_sweep`, `aetherrf-rx`, `aetherrf-rtl`, `rtl_433` and `ffmpeg`, reads their output and explains faults | Fall back to simulation |
| `tools/basemap`, `tools/notes` | Make the page's map, and check and join the [notes](../changes/README.md) of changes | Be part of the station |
| `tools/model-trial` | Try a [model](MODEL_TRIAL.md) with questions whose answers are known, on a simulated station of its own | Touch the real station or its journal |
| `tools/update` | The steps of [`task update`](DEPLOYMENT.md#upgrade) that need care: getting the newest `main`, and copying the records if the owner wants that | Discard your changes, or delete records |
| `tools/race` | Runs every test with the race detector for [`task check`](TASKS.md), the longest packages in parts | Leave a test out without failing |
| `tools/image-clean` | Remove the images and build cache that earlier versions [left in Docker](DEPLOYMENT.md#disk-space) | Touch volumes, named images or other projects |
| `tools/aetherrf-rx` | A small C program that receives around one public broadcast. With `-u adsb` it receives around 1090 MHz instead, with `-u ais` around the AIS channels, with `-u ism` around six frequencies of sensors, with `-u tv` one television channel, and with `-u iss` around the two frequencies of the space station's pictures | Transmit, or tune anywhere else |
| `tools/aetherrf-rtl` | The same for an [RTL-SDR](RECEIVERS.md#rtl-sdr), without television. It also scans, and then only power leaves it. With `-t` it uses one [on another computer](RECEIVERS.md#on-another-computer) | Open a radio that has not exactly the named serial, look up a name, or write to a radio's memory |
| `tools/aetherrf-speech` | A program of its own that [hears and speaks](VOICE.md), in a container without a network. It sleeps until the station gives it the voices. A Go module of its own, because it needs C libraries | Keep or log what was said, or open a network, a radio or a sound device |
| `tools/ffmpeg` | Builds the small FFmpeg of the container, which makes the video of [television](TELEVISION.md) | Open the network or a device |
| `internal/demod` | Radio samples to sound and a live spectrum; pure | Keep samples |
| `internal/same` | The sound of weather radio to [warnings and tests](WEATHER_ALERTS.md); pure | Take a header for certain that was heard once |
| `internal/rds` | The demodulated signal of an FM station to [what it says about itself](STATION_TEXT.md); pure | Repair or guess a letter |
| `internal/atsc` | Radio samples of a television channel to [the packets that it sends](plans/WP15.md#can-a-hackrf-receive-television): finds the station, corrects echoes and errors; pure | Give out a damaged packet as a good one |
| `internal/vector` | The few loops in which reading television spends its time, eight numbers at once [where the processor can](plans/SPEED.md); pure | Give another result than the same loop in plain Go |
| `internal/mpegts` | Those packets to the programs of a channel, and one of them for FFmpeg: [Television](TELEVISION.md); pure. `mpegtstest` makes packets for tests | Pass on an encrypted program |
| `internal/fmp4` | What FFmpeg writes to pieces that a browser can play from anywhere, and to a recording that starts at zero; pure | Decode or change a picture |
| `internal/sstv` | Radio samples around a frequency of the space station to [its pictures](PICTURES.md): follows the shift from its speed, finds the start and the rhythm of the lines; pure | Fill in a line that did not arrive, or give out sound |
| `internal/adsb` | Radio samples to what aircraft say: finds messages, checks them, puts positions together; pure | Repair or estimate, or keep samples |
| `internal/ais` | The same for ships: two channels, position, identity and voyage; pure | Read messages to one receiver, or free text |
| `internal/devices` | What rtl_433 says to sensors and remotes, sorted, and the search for an owner's remote; pure | Let the code of a remote out, except to the search |
| `internal/bands` | What each frequency is used for, and what may be played: [the table](BANDS.md) | Say what a signal is |
| `internal/finder` | Known kinds of signals, a built-in recipe for each, and how they rank: [the list](SIGNALS.md) and [how it is used](FINDER.md); pure | Say what was received |
| `internal/signals` | Finds the signals in a stored spectrum; pure | Do I/O |
| `internal/changes` | Compares a scan with what is usual, and explains or marks each change; finds levels that jump; pure | Name a cause that nobody recorded |
| `internal/highlights` | The [rules](HIGHLIGHTS.md#the-rules) for what stands out in a record, with their words and sources; pure | Do I/O, or name a cause that nobody recorded |
| `internal/processing` | Describes the steps from the antenna to a record, with the numbers of the code itself: [the description](PROCESSING.md); pure | Process anything |
| `internal/visual` | Which [visual](VISUALS.md) fits which kind of signal, and how to read it; pure | Draw, or know what was recorded |
| `internal/dashboard` | The [panels and layouts](DASHBOARD.md) of the first page, and which pointers fit; pure | Know what was recorded, or have a panel for what must stay in sight |
| `internal/page` | The [screens, controls and actions](ON_THE_PAGE.md) of the page, for the API, the tools and the local agent; pure | Draw, or know who looks at what |
| `internal/outputs` | Every [form in which results come](OUTPUTS.md), where its data is, how to show it, and the history of the list; pure | Know what was recorded, or what the radio can do |
| `internal/library` | [Methods](LIBRARY.md) for tasks, built in and from the configuration, checked against the tools and recipes that exist; pure | Copy settings of a recipe, or allow anything |
| `internal/logs` | [The log](LOGS.md): every kind of entry with its meaning, what is taken out, the files, and reading them. The only package that logs | Hold evidence, or stop anything because it cannot write |
| `internal/library/kinds` | What to check in each [kind of signal](KINDS.md), with sources; pure | State a limit without its source, unless it is marked as judgement |
| `internal/snapshot` | Measures, judges and ranks the signals in one or more spectra: [the snapshot](SNAPSHOT.md); pure | Do I/O, or say who transmits |
| `internal/live` | Hands live data to whoever watches, and keeps recordings until a session ends | Wait for a watcher |
| `internal/receiver/simulated` | Made-up spectra, sound, television from a `testcard`, pictures, aircraft, ships, sensors and remotes for simulation mode | Run in a live station |
| `internal/spectrum` | Bins, stored encoding, averages and diffs; pure | Do I/O, or interpolate |
| `internal/journal` | All SQL. One writer, and a separate read-only `Reader` | Decide policy |
| `internal/api` | The HTTP contract. Reads use `Reader` and a status snapshot; changes go through `Control` | Import the receiver or station |
| `internal/mcp` | Tools for agents. Turns each call into requests to `internal/api` with the caller's own credential | Reach the station, the journal or the receiver, or decide who may do what |
| `internal/discuss` | [Answers questions](DISCUSS.md) with the owner's model, from the tools of `internal/mcp` and the rights of the person who asks | Use the receiver, act on what the model says, or change evidence |
| `internal/models` | Looks for a model when an owner asks, connects to the one that was set up, and tests it. The only package that connects to anything outside | Read records, use the receiver, or go to an address that nobody allowed |
| `internal/speech` | [Hears and speaks](VOICE.md): checks the sound, writes figures as words and back, one job at a time. `internal/models` reaches its program over a socket | Keep a sound or what was said, or speak a text that is no answer |
| `internal/voices` | Downloads the voices when an owner [turns speech on](VOICE.md#turn-it-on), checks them, and hands them to the speech program | Use a file whose checksum is wrong, or take out of an archive what is not on its list |
| `internal/research` | Searches Wikipedia or Brave for the local agent, through `internal/models`, if an owner turned that on. Refuses searches with positions, serial numbers or codes | Search without being asked, or keep anything |
| `internal/toolservers` | [Tools of the owner's own](TOOL_SERVERS.md) for the local agent: MCP servers and other programs, through `internal/models`. Checks what is sent, and keeps the tokens in a file of their own | Use a tool that an owner did not turn on, send a call twice, or give a token to anything but its address |
| `internal/ui` | The web page's files, embedded, with a strict content policy, and [under the address of their version](plans/QUICK_ON_A_PHONE.md) | Know anything about the station |
| `internal/packed` | Packs answers and files with gzip for whoever can unpack them; pure | Pack live data, sound or video |
| `internal/coverage` | Turn overlapping facts into one timeline; pure | Do I/O |
| `internal/reception` | Which broadcasts one radio can receive together, and which radio takes which; pure | Know what is running |
| `internal/channels` | Which public broadcasts [arrive here](CHANNELS.md), from the newest scans and what was watched or heard; pure | Read the journal, or use a radio |
| `internal/refresh` | Which looks a [refresh](REFRESH.md) takes, when one is due, how a round goes on, and what “busier than usual” means; pure | Start a job, or read the journal |
| `internal/whereabouts` | The last [place that someone shared](PLACE.md), distances, directions and the names of the map | Write a place anywhere but into its own file |
| `internal/mesh` | What [other sources](MESH.md) reported: kinds of findings, squares, and one file for each source. Also what a [device](DEVICES.md) can say of itself and be asked for | Hold anything that identifies a phone, network or device, or write into the journal |
| `internal/phones` | What an owner [asks of a phone](PHONE_REQUESTS.md), what became of it, and the last exact place of one that is looked for: one file for each, at most 24 hours | Connect to a phone, or write a place anywhere else |
| `internal/root` | How an owner [proves that they hold their login](ROOT.md): passkeys, keys of apps, codes, sessions in memory and the wait after wrong codes | Decide what needs root, which is `internal/authority`, or keep a code or token in clear |
| `internal/guest` | The page behind a [link for someone else's phone](PEOPLE.md), on a port of its own that is open only while a link is in use | Know anything else of the station |
| `internal/profile` | Typed profiles and HackRF limits | |
| `internal/evidence` | What a receiver may report: evidence or a fault | |
| `internal/limits` | The [limits](LIMITS.md) that an owner can change, with ranges, the values of each size and the suggestion | Hold a limit that protects rights or safety |
| `internal/config` | Strict configuration | |
| `internal/testkit` | A scripted receiver and a test station with a fake clock | Reach the binary |

`tests/arch` enforces the boundaries that matter most.

## One goroutine decides

`station.Run` is a loop in a single goroutine. It owns the schedule and makes every
journal write. Each radio works in a goroutine of its own and returns its result on a
channel. So there is never more than one observation at a time on a radio, except [broadcasts that it receives
together](SEVERAL_BROADCASTS.md), and two writes never race.

`radio.go` holds what the station knows of each radio, and its `flight` while it works. `line.go` puts duties and
waiting jobs in one line, and gives the first of them for which a radio is free that radio. `reception.go` lets a broadcast join one
that receives already, and `internal/receiver/hackrf/reception.go` feeds all of them from one run of its program. `receiver.Host` lists what is
plugged in, from the files of the system, and opens a receiver for a serial. HackRFs share a gate in
`internal/receiver/hackrf/host.go`: to find a board, the HackRF programs open every free one for a moment, so only one of
them may look at a time.

An API call that changes something is a command sent to that goroutine
(`station.do`). There the caller's credential is checked a second time, so a permission
that ended a moment ago cannot slip through. Reads never enter the loop.

## Who is asking

`daemon` serves two handlers with the same operations. The owner's socket treats every
caller as the owner. The network port looks up the SHA-256 hash of the bearer credential
in the journal. Each route names the one action it needs, and
`authority.Principal.May` answers. What depends on the request, such as the profile, is
decided in the station. The [authority matrix](specs/AUTH_MATRIX.md) is tested for every
operation and kind of caller in `tests/contract`.

## Agents

`internal/mcp` serves `/mcp` while [agent access](CONFIGURATION.md#agents-mcp) is on. `internal/daemon` asks
the station for each request, so an owner can switch it without a restart. It wraps the
API's handler and calls it in the same process, with the caller's credential. So there is one
set of rules, and a tool can never do more than the API. The tools are defined in
[`api/mcp`](../api/mcp/shared.yaml), which the program embeds: at startup each one is joined to its
function, and a tool without one stops the station. No state is kept between calls, except a
rate limit for each credential. [The MCP contract](specs/MCP.md) has the details.

```
agent ──> /mcp ──> internal/mcp ──> internal/api ──┬─ reads ───> journal
                   (tools)          (permissions)  └─ changes ─> station
```

## The web page

`internal/ui` serves plain JavaScript modules and CSS from the binary. There is no build
step and no framework. The page is one more API client with its own credential, so it can do
nothing that the [authority matrix](specs/AUTH_MATRIX.md) does not allow. In `static/js`:

| Folder | Holds |
| --- | --- |
| `lib` | API calls, the shared state, and working out what is typical. No page elements |
| `parts` | What several screens use: charts, the map, tables of messages, highlights and changes, the player and the Listen buttons, the bar that shows who has the receiver, the tuning drawer |
| `views` | One file per screen, loaded when it is opened |

In `static/css`, `base.css` has the colors and letters, `frame.css` the frame with the menu, `parts.css` the blocks and what is in
them, and `narrow.css`, the last one, what a phone changes.

The station serves these files under the address of their version and names those of the first screen in the page, so a new
import needs no list to be kept. [Why](plans/QUICK_ON_A_PHONE.md).

`lib/store.js` polls once a second, with reads, and on a phone every 3 seconds while no radio works. Only `lib/scan.js` starts a scan and only
`lib/live.js` starts a live session, with one idempotency key per intention.

### The map

`tools/basemap` turns files of Natural Earth into one file for the whole world and one for each 15
degrees, in `static/map`. They are committed, so building the station needs no internet;
`task ui:basemap` makes them anew. `lib/basemap.js` loads the parts in view and draws them on a canvas,
`parts/worldmap.js` moves it and places the markers, and `views/map.js` decides who is on it.
`parts/mapside.js` is the panel of tabs beside it, and `parts/heardlist.js` the list in the first one, whose rows stay the same elements
while they change. `parts/us.js` is the part that [shares where we are](PLACE.md), and `lib/us.js` rounds and sends it.
`parts/mesh.js` and `lib/mesh.js` do the same for [other sources](MESH.md).
`lib/root.js` holds the proof of [root](ROOT.md) in memory, `parts/root.js` asks for it when an answer is `root_needed`, and `parts/rootpage.js` is its page.
`parts/mydevices.js` is the list of [your devices](DEVICES.md), and `parts/phoneasks.js` what one is [asked for](PHONE_REQUESTS.md). `lib/mesh.js` says what this page does as one of them, and does what it is asked.
`parts/others.js` is the part for [other people](PEOPLE.md). The page that they see is in `internal/guest/static`.

`GET /v1/positions` takes the newest position of each sender from `decoded_items`. `lib/positions.js`
adds those of the page's own live session, and drops them when it ends: then the record has them, or
nothing does.

## Waiting and stopping

The queue is the `queued` rows of the `jobs` table. The station keeps a copy and reads it
again after each change, so the journal is the only truth.

Whoever has waited longest goes first: a duty since its slot, a job since its request.
[The contract](specs/CONTRACT.md#jobs) has the details.

Withdrawing a permission is one transaction: the permission ends, waiting jobs become
`cancelled`, and a running one becomes `stopping`. Then the station cancels the receiver's
context. From that point the result is ignored, whatever it is. A receiver that does not
return within 5 s is reported as `unresponsive`. An emergency stop reverses the order: it
stops the receiver first, so that a broken disk cannot prevent it.

## The life of an observation

1. A duty is due or a job is waiting, and a radio that can do it is free.
2. The job is written as `running` **before** the receiver starts. A crash from here on
   leaves a visible interrupted job.
3. The receiver works under the profile's `max_duration`, or a live session's limit. The HackRF adapter first checks
   the board if this is its first observation or the last one failed.
4. The station checks the evidence: right mode, a hardware serial, times that fit inside
   the attempt, possible gains. Evidence that cannot be true is rejected, not repaired.
5. Observation, spectrum, coverage, job and event are written in one transaction.

## Live view and sound

A live session is a job that ends when someone finishes it. The receiver gets a `Stream` and
calls it with each spectrum, each piece of sound and what an FM station says in text. `internal/live` passes these on to every
open `GET /v1/jobs/{id}/live`. A slow watcher loses messages and never slows the receiver.

```
hackrf_sweep ──> spectra ───────────────────────┐
aetherrf-rx ──> internal/demod ──> spectra, sound ─┴─> internal/live ──> watchers
                                                                    └──> recordings ──> journal
```

Television goes the same way, with more steps. The adapter gives the samples to `internal/atsc`, and its
packets to `internal/mpegts`. The packets of the chosen program go to the standard input of `ffmpeg`, which writes an MP4 stream
that `internal/fmp4` cuts into pieces of about a second. `internal/live` sends each to the watchers, and keeps those that
someone records. The journal stores a recording as one file, in parts of 1 MB.

```
aetherrf-rx ──> internal/atsc ──> internal/mpegts ──> ffmpeg ──> internal/fmp4 ──> internal/live
```

Pictures of the space station go from `aetherrf-rx` through `internal/sstv` to `internal/live`, a few lines a second as small PNG files. The journal
stores each picture that came as one PNG.

Radio samples exist only in memory, on the way from `aetherrf-rx` to what reads them: `internal/demod`,
`internal/atsc`, `internal/sstv`, [the decoders](#messages) and `rtl_433`. Nothing stores or sends them. When the session ends, its mean spectrum and its recordings are
written in the same transaction as the observation.

Signals are found when an observation is written, and once at startup in what an older
version stored. Their type is looked up in `internal/bands` when someone asks.

## Messages

`internal/adsb` takes samples from `aetherrf-rx` in the same way. It looks for the four pulses
that start a message, reads 56 or 112 bits, and drops everything whose checksum is wrong. A
tracker keeps the last value of each kind for every address. About once a second a live session
gets those of the last minute. At the end the counts go on the observation, and each sender
becomes a row in `decoded_items`, as JSON in the form of the contract. A trigger refuses to
change it, and it goes when its observation goes.

`internal/ais` does the same for ships, after `internal/demod` has filtered the two channels. It
tries several timings and frequency errors side by side, and the checksum decides which one was
right. Each is read twice: as frequencies, and as turns of the wave (`wave.go`), which works with
weaker signals. Its live list goes back 10 minutes.

Sensors and remotes take one more step, because `rtl_433` reads them. `internal/demod` cuts out the
band, the adapter writes it to that program's standard input, and gives each line that it prints to
`internal/devices`. Those lines hold codes of remotes, so they go nowhere else, and are never logged.

```
aetherrf-rx ──> internal/demod ──> rtl_433 ──> internal/devices ──> sensors, remotes without codes
                                                      └──> the search of an owner, in memory
```

Another decoder would bring its own package, profile class, kind and API path. The table, the live
session and `tuned` in the HackRF adapter are shared. `internal/bands/readings.go` lists the kinds
with their frequencies. On the page, `parts/messages.js` draws the frame, and each kind adds only a
file with its columns and what they mean.

## Accounting for time

The journal stores what was observed and what is known to be missing. `idle` and
`no_record` are derived when someone asks, from what is absent.

- Each write stamps the session with a proof of life, at least once per heartbeat.
- At startup, the time since the last proof of life becomes an offline gap.
- If the wall clock moves more than real time did, the host slept or the clock was set.
  That is a gap too, although the process never stopped.
- If the wall clock goes back, a new session begins. A Raspberry Pi has no battery clock,
  so this happens in practice.

## Durability

SQLite in WAL mode with `synchronous=FULL`: an event that a client has read cannot
disappear in a power cut. That is what makes event cursors safe. The database itself
rejects simulated rows in a live journal and any edit to evidence, through triggers.

```
<data_dir>/station.lock             one station per data directory
<data_dir>/live/journal.db          real observations
<data_dir>/live/log.jsonl           the log of that station, and log.1.jsonl before it
<data_dir>/live/place.json          where we are, if someone shared it, for 24 hours at most
<data_dir>/live/mesh/*.json         what other sources reported, for 7 days at most
<data_dir>/live/people.json         who may be asked where they are, their links and last places
<data_dir>/simulation/journal.db    simulated ones
```

The log is apart from it, in files that are not flushed for each line. So it still works when the database does not, and may
miss the last moment before a power cut. [What it holds](LOGS.md).

## Changing the schema

Add the next numbered file in `internal/journal/migrations`. Never edit one that has been
merged. A station refuses to open a journal that is newer than itself.

Related: [connecting clients](CLIENTS.md), the [contract](specs/CONTRACT.md), the [hardware adapter](specs/HARDWARE_ADAPTER.md)
and the [scenarios](specs/SCENARIOS.md).

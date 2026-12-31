# Acceptance scenarios

Each scenario needs an automated integration test that checks the exact evidence. The owning package writes it before the code. WP1 to WP4, WP6 to WP10, WP12, WP13, WP16, WP17, WP19, WP21, parts 1 to 3 of WP22, parts 1 and 2 of WP23, most of WP5, parts 1 to 4 of WP11 and parts 1 and 2 of WP14 are done: the last column says what their tests in `tests/scenario` and `internal/receiver/hackrf` prove today.

| Scenario | Package | Proven today |
| --- | --- | --- |
| A. Station only online | WP1 | all of it |
| B. Historical query | WP1 | all of it |
| C. Commissioned scan | WP2, diff in WP3 | all of it |
| D. Contention | WP2 | all of it |
| E. Lost reply, retry | WP2 | all of it |
| F. Parent run ends | WP2, process exit in WP3 | all of it; the process is a stand-in for `hackrf_sweep` |
| G. USB disconnect | WP3 | all of it, without a physical unplugging |
| H. Long disconnect | WP5 | cursor replay and `410` |
| I. Standalone client | WP2 | all of it |
| K. Live session | WP6 | all of it; the radio is scripted |
| L. Listening | WP6, reasons in WP8 | all of it; the sound comes from made-up samples |
| R. Reading ships | WP9 | all of it, in the same way |
| S. Reading sensors and remotes | WP9 | all of it; the receiver is scripted, with lines as rtl_433 prints them |
| U. The map, and [BW. New on the map, and in sight](SCENARIOS_PLACE.md#bw-new-on-the-map-and-in-sight) | WP10 | all of both; the traffic is scripted |
| V. Highlights and reviews | WP11 | all of it; the radio is scripted |
| W. Looking things up | WP11 | all of it; the radio is scripted |
| X. A model of your own | WP11 | all of it; the model is scripted |
| Z. The scan library | WP5 | all of it; the radio is scripted |
| AB. A general scan | WP5 | all of it; the radio is scripted |
| AC. The station from a phone | WP12 | all of it with a browser that behaves like a phone; no real phone, router or Tailscale |
| [AE. A look that comes judged](SCENARIOS_MORE.md#ae-a-look-that-comes-judged) | WP5 | all of it; the spectra are made up, with noise like that of a receiver |
| Y. Connecting an agent from the page | WP5 | all of it; the agent is scripted |
| AA. Discussing what was read | WP11 | all of it; the model is scripted |
| [AD. Reading the log](SCENARIOS_MORE.md#ad-reading-the-log) | WP5 | all of it; the radio and the model are scripted |
| [AF. Installing with one script](../plans/INSTALL.md#af-installing-with-one-script) | [Install](../plans/INSTALL.md) | all of it, in `tests/install`; Docker, WSL and usbipd are scripted |
| T. Registering a remote | WP9 | all of it, in the same way |
| M. Labelled records, and N. Explained changes | WP6 | all of it |
| O. An agent over MCP | WP5 | all of it |
| P. The finder | WP7 | all of it; the radio is scripted |
| Q. Reading aircraft | WP9 | all of it; the radio is scripted, and the decoder reads published messages from made-up samples |
| [AG. A service asks the local agent](SCENARIOS_MORE.md#ag-a-service-asks-the-local-agent) | WP5 | all of it; the model, the radio and the service are scripted |
| [AH. Visuals that an agent shows](SCENARIOS_MORE.md#ah-visuals-that-an-agent-shows) | WP13 | all of it; the radio and the model are scripted |
| [AI. Several radios](SCENARIOS_MORE.md#ai-several-radios) | WP14 | all of it; the radios are scripted, and two real ones were never connected |
| [AJ. An RTL-SDR beside a HackRF](SCENARIOS_MORE.md#aj-an-rtl-sdr-beside-a-hackrf) | WP14 | all of it; the radio is scripted, its program ran with a stand-in for the library, and a real one was never connected |
| [BC. A receiver on another computer](SCENARIOS_MORE.md#bc-a-receiver-on-another-computer) | WP14 | all of it; the radio is scripted, its program ran with a made-up `rtl_tcp`, and a real one was never used |
| [AK. What is on the air now](SCENARIOS_MORE.md#ak-what-is-on-the-air-now) | WP5 | all of it; the model and the radio are scripted |
| [AQ. Limits that the owner sets](SCENARIOS_MORE.md#aq-limits-that-the-owner-sets) | WP17 | all of it; the model and the radio are scripted |
| [AS. What an FM station says about itself](SCENARIOS_MORE.md#as-what-an-fm-station-says-about-itself) | WP15 | all of it; the signal is made up |
| [AT. Watching television](SCENARIOS_MORE.md#at-watching-television) | WP15 | all of it; the video is a made-up test card |
| [AU. Pictures from the space station](SCENARIOS_MORE.md#au-pictures-from-the-space-station) | WP15 | all of it; the pictures are made up |
| [AV. Warnings of weather radio](SCENARIOS_MORE.md#av-warnings-of-weather-radio) | WP15 | all of it; the signal is made up |
| [BA. A service keeps up with the outputs](SCENARIOS_MORE.md#ba-a-service-keeps-up-with-the-outputs) | WP5 | all of it; the radio and the service are scripted |
| [BF. A service starts what it shows](SCENARIOS_MORE.md#bf-a-service-starts-what-it-shows) | WP5 | all of it; the radio, the model and the service are scripted |
| [BB. The local agent uses the page](SCENARIOS_MORE.md#bb-the-local-agent-uses-the-page) | WP16 | all of it; the model and the radio are scripted |
| [BD. The picture before the signal](SCENARIOS_MORE.md#bd-the-picture-before-the-signal) | WP15 | all of it; the channels and pictures are made up |
| [BE. Several broadcasts at once](SCENARIOS_MORE.md#be-several-broadcasts-at-once) | WP18 | all of it; the radio is scripted, and a stand-in sent made-up samples |
| [BG. Television that goes on](SCENARIOS_MORE.md#bg-television-that-goes-on) | WP15 | all of it; the channels are made up, and the slow computer is scripted |
| [BH. Looking outside the station](SCENARIOS_MORE.md#bh-looking-outside-the-station) | WP11 | all of it; the model and the internet are scripted |
| [BI. A recording that is easy to find and to delete](SCENARIOS_MORE.md#bi-a-recording-that-is-easy-to-find-and-to-delete) | WP15 | all of it; the radio is scripted |
| [BK. Restarting a HackRF](SCENARIOS_MORE.md#bk-restarting-a-hackrf) | WP14 | all of it; the radio is scripted, and a real one was never restarted this way |
| [BM. Tools of your own](SCENARIOS_MORE.md#bm-tools-of-your-own) | WP11 | all of it; the model and the servers are scripted |
| [BN. Agents arrange the dashboard](SCENARIOS_MORE.md#bn-agents-arrange-the-dashboard) | WP19 | all of it; the model, the agent and the radio are scripted |
| [BO. Talking with the station](SCENARIOS_MORE.md#bo-talking-with-the-station) | WP20 | parts 1 and 2; the speech program and the voice are scripted |
| [BP. A short list of channels](SCENARIOS_REFRESH.md#bp-a-short-list-of-channels-that-stays-current), [BS. One refresh for everything](SCENARIOS_REFRESH.md#bs-one-refresh-for-everything) | WP15, WP7 | all of both; the radio is scripted |
| [BQ. Agents that know the page](SCENARIOS_MORE.md#bq-agents-that-know-the-page) | WP21 | all of it; the model and the radio are scripted |
| [BR. Where we are](SCENARIOS_PLACE.md#br-where-we-are) | WP22 | part 1; the location and the model are made up. [BT. Other people's phones](SCENARIOS_PLACE.md#bt-other-peoples-phones): all of it, with a browser as the phone, and a stand-in for Tailscale. [BU. Did the station come along?](SCENARIOS_PLACE.md#bu-did-the-station-come-along): all of it |
| [BV. Other sources report](SCENARIOS_MESH.md#bv-other-sources-report), [BX. Links that nobody else can use](SCENARIOS_MESH.md#bx-links-that-nobody-else-can-use), [BY. Root has to be unlocked](SCENARIOS_ROOT.md#by-root-has-to-be-unlocked), [BZ. A radio on another computer that only this station can use](SCENARIOS_MESH.md#bz-a-radio-on-another-computer-that-only-this-station-can-use), [CB. One list of devices](SCENARIOS_ROOT.md#cb-one-list-of-devices), [CC. A phone that is asked](SCENARIOS_ROOT.md#cc-a-phone-that-is-asked), [CG. The local agent knows the devices by name](SCENARIOS_MESH.md#cg-the-local-agent-knows-the-devices-by-name) | WP23, WP24 | all of them; the phone is a browser or a script with a made-up location, and no real finger ever touched a key |
| J. Follow-up automation | WP11 | all of it; the radio and the model are scripted |

## A. Station only online

**Given** a station with a standing duty that was observing and then lost power, and no network or Mycelis.
**When** it starts again.
**Then**
- the interrupted job is `interrupted` and has no observation;
- coverage shows `station_offline` / `unclean_shutdown` from the last heartbeat to startup;
- `station.started` and `coverage.gap` events exist, and earlier observations are intact;
- the duty resumes on its own, runs once, and reports the slots it missed.

## B. Historical query

**Given** a past window that has observations, a fault and an outage.
**When** an analyst reads coverage, observations, spectra and events.
**Then**
- the segments tile the window exactly, with each gap named; the receiver was not called and the journal was not written;
- time that retention removed is `no_record`, not `idle`.

## C. Commissioned scan

**Given** an agent grant with `submit` for one profile, `max_jobs: 1`, and a TTL.
**When** the agent submits a scan.
**Then**
- exactly one observation is recorded, started after the request, with the grant's agent, team and run;
- the diff against a baseline names both observations and warns on a gain mismatch;
- a second submission gets `429 budget_exhausted`, and any call after the TTL gets `401`.

## D. Contention

**Given** a standing duty and two agents that want the receiver at once.
**When** all three are due.
**Then**
- at most one observation is ever in flight on a radio, and none is preempted;
- the order is the same on every run;
- a job that cannot start within `start_within_seconds` becomes `expired`;
- a duty slot lost to another job appears in a `duty.slots_missed` event.

## E. Lost reply, retry

**Given** a job accepted under an `Idempotency-Key`.
**When** the request is sent again, including after a restart.
**Then**
- the same request returns the original job, and the receiver ran once;
- changed parameters return `409 idempotency_conflict` and start nothing.

## F. Parent run ends

**Given** a grant with one running and one queued job.
**When** it is revoked.
**Then**
- the queued job is `cancelled` at once, and new calls get `401`;
- the running job is `stopping`, then `cancelled` when the process exits, within its bound;
- no observation from that job is recorded, even if output arrived late.

## G. USB disconnect

**Given** a live station with a healthy receiver.
**When** the device disappears, stays away for several attempts, and returns.
**Then**
- the receiver is `error`, with one `receiver.fault` event, not one per attempt;
- coverage shows one `hardware_fault` gap, and nothing in it is `observed` or `simulation`;
- the station keeps running and keeps trying;
- on return the serial must match. A different device is `device_identity_mismatch`.

## H. Long disconnect

**Given** a consumer that stopped reading at a cursor.
**When** it returns.
**Then**
- replay gives every later event once, in order, across station restarts;
- a cursor older than retention gets `410 cursor_expired`, the number missed, and a cursor to resume from;
- replayed events do not trigger alerts or work again.

## I. Standalone client

**Given** an enrolled client that has nothing to do with Mycelis.
**When** it runs a permitted scan and is then revoked.
**Then**
- the job is attributed to the client, with no run, team or agent; it and Mycelis cannot see or cancel each other's jobs;
- revoking it leaves every Mycelis grant working, and the reverse.

## J. Follow-up automation

**Given** an interpretation that recommends a follow-up scan.
**When** the follow-up is approved, or automation asks for it.
**Then**
- it runs within the remaining budget and names its parent job;
- a follow-up of a follow-up beyond the allowed depth is `declined`;
- the interpretation is stored and shown apart from the evidence, and never alters it.

## K. Live session

**Given** an owner, or an agent whose grant has `live`.
**When** they go live, watch, and finish; or close the page and forget it.
**Then**
- spectra arrive while the receiver works, and nothing else can use it;
- finishing keeps one observation marked `live`; cancelling, revoking and the emergency stop keep nothing;
- a session that its owner no longer watches ends by itself, and so does one at the limit;
- duties wait, run once afterwards, and report the slots they missed.

## L. Listening

**Given** a `broadcast_audio` profile.
**When** someone records an FM or NOAA weather station, timed or live.
**Then**
- the sound can be played later, without the receiver being used again;
- every other frequency is refused with `400`, whoever asks;
- sound has its own age and size limit, and `audio_expired` is not "nothing was recorded";
- a station that cannot listen says `adapter_unavailable`;
- every type of signal says whether it can be played, and if not, why.

## M. Labelled records

**Given** observations of several bands, some from before signals were labelled.
**When** someone reads or filters them.
**Then**
- each says in words what it is, what can be opened, and why it cannot be played;
- each signal has a probable type with its basis, and `unknown` is one of them;
- no signals, a spectrum that expired before it was examined, and no sound are three different answers.

## N. Explained changes

**Given** a band that was scanned often enough to know what is usual.
**When** someone asks what changed in a scan.
**Then**
- each change is explained from what the station recorded, or marked as unexplained with what is unusual about it, and no cause is ever guessed;
- other settings, a change of everything at once, a signal that comes and goes, and a band
  of short bursts are explanations;
- it says since when, and whether nobody was watching just before;
- before enough scans exist it says that, and does not call anything unusual.

## O. An agent over MCP

**Given** a station whose owner turned MCP on, and an agent with a grant for one run.
**When** the agent lists its tools, asks for the status, requests a scan, waits for it and
reads the result.
**Then**
- it sees only the tools that its scopes allow, and is told which scope another one needs;
- the scan runs once, also when the agent repeats the call, and carries the grant's agent, team
  and run;
- no tool that reads uses the receiver or writes to the journal;
- every answer matches its schema and suggests only tools that the caller may use;
- the status says who holds the receiver, without details that the caller may not see;
- revoking the grant ends its access at once, and `/mcp` does not exist unless it is turned on.

## P. The finder

**Given** someone who knows what they want to receive, and not where.
**When** they pick or search for it, look for it, or run the reception check.
**Then**
- the entry supplies the range, the settings, what to expect and which view fits;
- reading and searching never use the receiver, and only an explicit request does;
- what this antenna receives now comes first, and “nothing received” is never “nothing there”;
- another antenna starts the results afresh, and the station never claims to recognize one;
- a type without a decoder says so, and only public broadcasts can be played;
- no existing client can use the new ranges until the owner allows it.

## Q. Reading aircraft

**Given** someone who wants to know which aircraft are near.
**When** they read the messages on 1090 MHz, once or live, or ask an agent to.
**Then**
- the record lists each aircraft with what it said, and every value that was not received is
  absent, never zero and never estimated;
- a message with a wrong checksum is thrown away, and a sender of one message is counted and
  not listed;
- no aircraft is an answer, and never means that nothing flies there; a record that did not
  look for any says neither;
- the decoder cannot be pointed at another frequency, by anyone;
- a station without the decoder says so, as before;
- made-up aircraft say that they are made up.

## R. Reading ships

**Given** someone who wants to know which ships are near.
**When** they read the AIS messages, once or live, or ask an agent to.
**Then**
- what holds for aircraft holds for ships, and the two are never mixed: each record, path,
  filter and table names its kind;
- a message to one receiver or with free text is never shown or kept;
- a beacon is never called an emergency;
- records from before the upgrade keep what was read in them.

## S. Reading sensors and remotes

**Given** someone who wants to know which sensors and remotes are near.
**When** they read the messages on one of the frequencies, once or live, or ask an agent to.
**Then**
- sensors, remotes and what could not be recognized are three groups, in the record and on the page;
- a sensor has its values with units, and says whether a checksum was right;
- a remote has its kind, and whether its code is fixed or changes, and never the code: it is in no
  answer, not in the log and not on the disk;
- what cannot be told apart from a remote is treated like one;
- the decoder reads only its six frequencies, and what was heard on one says nothing about another.

## T. Registering a remote

**Given** an owner with a remote of their own.
**When** they search, press it three times, and confirm it.
**Then**
- records call it by its name, and the owner alone can see its fixed code;
- hearing it registers nothing, and what is not confirmed is forgotten;
- two presses, slow presses, two remotes at once, a sensor, and a remote without a number of its
  own lead to no registration;
- a code that changes is recognized and not kept;
- no other login can search, register or see a code, whatever its level.

## U. The map

**Given** records in which aircraft and ships said where they were.
**When** someone opens the map, reads live from it, or asks the API for positions.
**Then**
- each sender is there once, at its last position, with its time and its record;
- a position is never moved on or estimated, and an old one looks different from a new one;
- nobody looked, none was heard, and none said where it was are three different answers;
- opening, moving and filtering the map never use the receiver, and only its buttons do;
- the map itself comes from the station, and works without the internet;
- what a cancelled live session showed does not stay.

## V. Highlights and reviews

**Given** someone who opens a record and wants to know what matters in it.
**When** they read its highlights, mark one as reviewed, or ask an agent about the record.
**Then**
- what is unusual comes first, in plain words and in technical ones, with how it is known, what does
  not follow from it, and sources that lead to the data in the API;
- a change without an explanation stays without one, and the words are those of the changes;
- what is missing for a complete answer is named, and never read as “nothing to see”;
- a beacon is never called an emergency, and no code is in any highlight;
- a level that jumps up and down is not “as usual”, and it says whether others jumped with it;
- a review covers the same thing in the records around it, and nothing else. It never changes the
  record, only owners and clients with `manage` can make one, and it goes when its record goes;
- reading highlights never uses the receiver.

## W. Looking things up

**Given** a person, a program or a model with a question about a frequency or a record.
**When** they ask for the shape of a spectrum, the levels of a frequency, what a frequency is, or how the
station works.
**Then**
- an outline of a spectrum has at most 200 points and loses no peak, and a hole in it stays a hole;
- levels come only from scans that can be compared, the others are counted, and gaps and jumps are named. The strongest signals come from the newest look at each frequency;
- every frequency has an answer that says how much is known, also outside of the band table and the receiver's range;
- the steps from the antenna to a record come with the numbers of the running program;
- a model gets all of it with `observe`, and none of it uses the receiver.

## X. A model of your own

**Given** an owner who runs a model on their computer or network, or none.
**When** they configure a connection to it, look at it, or test it.
**Then**
- without one everything else works as before, and nothing looks broken;
- an owner can set all of it up without a file or a restart: the station tries the usual addresses on request, and says
  what each one answered. What is set this way survives a restart;
- only an owner can say where the model is, never a login with `manage`, and a key is sent only to its own address;
- nobody has to give Ollama more context: the station asks it for enough with each question;
- the test finds the first problem, names it and says what to do: not there, no key, another model, no tools, or
  too little text at once;
- otherwise the station connects only to the address that was set, not where that one sends it, and to one on the internet
  only if the owner allowed it, and then encrypted;
- the key is in no answer and not in the log, and the test sends nothing that the station recorded;
- the server is asked for its models only on request, and someone picks one, which survives a restart;
- each model comes with memory, context and what it can do, in the server's words. What it did not say is absent,
  and memory in use is known only while the model is loaded;
- a model that the server passes on to the internet is refused unless the owner allowed that;
- a model that hangs delays no observation;
- only owners and logins with `audit` see connections, only owners and those with `manage` choose and
  test them, and no agent does.

## Y. Connecting an agent from the page

**Given** an owner with an agent program, a system of agents, or a model.
**When** they open Agents and follow it.
**Then**
- it first asks which of the three they have, and sends someone with a model to Models;
- they can turn agent access on there, without a file or a restart. It is off until then, only owners
  can change it, and it stays as they left it;
- a new login comes with a setup to paste for their program, and its secret is shown only once;
- the page says when the agent has connected, and “not since the station started” is never “never”;
- looking at the page changes nothing.

## Z. The scan library

**Given** a person, a program or a model with a task and no idea how to do it well.
**When** they ask for it in words or with a frequency, and follow the method that they get.
**Then**
- the method that fits comes first, and nothing is offered if none fits;
- each step works as written, with ready arguments and the origin of every value that has to be added;
- it says when everything was read, what weak and empty results mean, what cannot be known, and whether anyone tried
  it with a radio;
- recipes are shown as the station has them now, and steps that the caller may not do are marked;
- owners add methods in the configuration, and a mistake in one is found when the station starts;
- reading it never uses the receiver, and a method is short enough for a small model.

## AB. A general scan

**Given** an agent or a person who wants to know what is on the air, also where no known kind of signal is.
**When** they look at everything once, choose what stands out, and look closer there.
**Then**
- what has no name is reported as unknown, with its frequency, and nobody guesses;
- a closer look works at any range up to 200 MHz wide, and its record names that range;
- the station chooses its settings, the same for the same range, so that looks can be compared;
- it waits its turn, counts against the scans of a grant, ends by itself, and duties go on;
- it needs the finder's permission, or its own, and no other recipe can be pointed elsewhere;
- only levels are measured there. No sound and no message comes from it.

## AC. The station from a phone

**Given** a station on the owner's computer, and a phone at home or away.
**When** the owner turns on a way in, scans the code and uses the page.
**Then**
- no way in is open until the owner turns it on. There are two, and each works without the other;
- one is an address in front of the station, such as Tailscale's. The other is an encrypted port that Wi-Fi at home and any
  private network lead to. Neither depends on a product;
- the login never crosses a network in the clear, and the owner can compare the certificate that the station made;
- a login is needed on every way, and only the local socket makes one for an owner. Each phone has its own;
- every page fits every screen from 360 pixels, and everything that a computer can do can be reached with a finger;
- the discussion on the first page is a window of one size above the panels, or a bar that opens. What is said scrolls inside.

## AA. Discussing what was read

**Given** a person with a question about a record, a highlight or a frequency, and a model of their own.
**When** they ask, ask again, stop it, or lose their access.
**Then**
- the answer comes from the station's own data, each source has a number that leads to it, and a number without a
  source or a figure that is in none of them is marked;
- the model only reads, and only what the person may read. It can propose a scan, which only a person can start;
- only if the one who asks may scan and allowed it for this question, the model starts scans itself, always if asked to: a few,
  in the usual queue, under a grant that names it, and never anything else. Stopping the answer or ending the login ends them;
- no code of a remote reaches it, and what strangers wrote comes marked as data. A general question starts with what was heard and what is strongest, and times are those of the person who asks;
- a model that ends without a word is asked again. One without tools still explains, and one that is slow, gone or never satisfied has an end and delays no duty;
- what it said is kept apart from the evidence, with its model and sources, for a limited time, and goes on request;
- each answer says how many tokens it took and how full the model's context was, if the server counts them;
- without a model nothing looks broken, and the first page says how to add one;
- nobody else sees the discussion but the owner.

# The web page

What the station measured, where it was blind, and one safe way to look again. Back to the
[README](../README.md). It is served by the station itself: no second service, no account,
no internet.

At the bottom of every screen are the version, the [license](LICENSING.md) and a link to the source.

## Open it

No radio at hand? `task demo` starts a simulated station and prints its link.

```sh
task up          # start the station
task ui          # print a link, and open that link in a browser on this computer
```

Without Task: `docker compose exec station aetherrf sign-in`. Without Docker:
`aetherrf sign-in`.

The link signs you in as the owner, so treat it like a password. Its secret comes after the
`#`, which browsers do not send, and the page removes it from the address at once. Each link
is a login of its own. End one under Settings, Access & agents.

`task ui` needs the network port. If it says that the port is closed, add this line to
`.env`, which older copies do not have, and run `task up`:

```sh
COMPOSE_FILE=compose.yaml:compose.network.yaml
```

Without Docker, set `network.listen: 127.0.0.1:8437`
([Configuration](CONFIGURATION.md#network)). From another computer, use an SSH tunnel:
[Connecting clients](CLIENTS.md#1-open-the-port). From a phone or tablet: [Use the station from a phone](PHONE.md).

**Every screen size.** The page is the same on a phone, a tablet and a computer, and only its layout changes. On a narrow screen
**Menu** opens the list of screens, and a table shows each row as a block. Tables of aircraft, ships and sensors scroll sideways. A panel goes by its own width: in a narrow
one, or in the column beside the chat, buttons stand below the text, also on a wide screen.

## Find your way around

The menu has three groups: **Now** is what there is at this moment, **Kept** is what the station remembers, and **Set up** is how it
works. The bar on top says who has the receiver, and has the **Emergency stop**. It stays in sight on the first page.

**More room.** On a wide screen the arrows at the top of the menu fold it to a strip of icons, on every page. Rest the pointer on an icon to read
its name. On the first page **Fold away** does the same with the column *Here now*. The strip that stays says how much is new there, and a
click brings the column back. This browser remembers both, and nobody else's page changes. An agent cannot fold them.

Every block has a word above its heading and an edge that say what it is about. A color means the same on every page:

| Edge | The block is about |
| --- | --- |
| Teal | What the radio measured |
| Blue | What was received: aircraft, ships, sound, television, kinds of signals |
| Lime | What you can start or choose. Nothing in it uses the receiver before you press its button |
| Amber | Something that needs you |
| Gray | The station itself, its settings, and good to know |
| Purple | What an agent wrote. It is no evidence |

## See what arrives here

**Here now**, at the top of **Station** and **Live**, counts what the newest looks found: channels, stations, aircraft, ships and more.
**Refresh** looks again at all of it, and the station does so by itself while the radio is free. What is new or much busier than usual
comes first, with the reason. [More](REFRESH.md), also for a station that moves.

Below it on **Station** are the five strongest signals. Click one to see it in its scan. **All detected signals** opens a page with every one of
the newest looks, up to 100: what it probably is, its level, when it was measured, and buttons to listen, watch or ask. Choose a kind, a
time and the order there. It also says who was heard in messages, and where the station looked. Nothing in it uses the receiver except
**Listen** and **Watch**.

## Find something to receive

**Find** lists known kinds of signals, from FM radio to weather balloons. Search by name or
frequency, see what your antenna picks up now, and look, listen or go live with one click.
[The finder](FINDER.md) explains it, with the reception check, the antenna setting and [a closer look](FINDER.md#look-closer-anywhere) at any range.

## Go live

**Go live** on the Station screen starts a live view of the band shown there. The **Live**
screen offers every recipe, and listening. One click starts, and **Stop** ends it.

- **See.** The line is the signal strength now, the dashed line the highest so far, and the
  picture below shows the last seconds. Click a peak to see what it probably is. This is how strong the signals are, and not what is
  in them. Over a television band, buttons above it open the channels themselves.
- **Listen.** Press **Listen** next to a station anywhere on the page, or pick [one that arrives here](CHANNELS.md), or type its frequency.
  **Record** keeps the sound, up to 10 minutes in one session unless the [limit](LIMITS.md) is another one. FM stations often
  [say their name and the song](STATION_TEXT.md), and
  weather radio sends [warnings as text](WEATHER_ALERTS.md).
- **Watch.** Press **Watch** next to a [television](TELEVISION.md) channel, or type its number. It takes a HackRF. The screen
  comes first, and says why if it stays empty. The signal is folded up below it.
- **Pictures.** On a few days a year the [space station](PICTURES.md) sends some, which appear line by line.
- After **Stop recording**, **Stop, save and open it** leads to the [recording](RECORDINGS.md). Until the session ends, it has no record.
- **Stop** keeps a record of the session, with everything you recorded. Changing the station
  without having recorded keeps nothing.

**At the same time** adds [more broadcasts](SEVERAL_BROADCASTS.md) that lie close to the first one. You hear one of them. For a second television channel the
radio moves, and the first picture stops for about a second.

Otherwise a radio does one thing at a time. While you are live, scheduled scans wait. The page
says which, they run as soon as you stop, and scans that were skipped count as missed. The
bar on every screen shows who is live.

You can open other screens meanwhile. A session that you forget ends by itself: 20 s after
its page is closed, and after 1 hour at the latest. Both are
[settings](CONFIGURATION.md#live-view). What was measured is kept.

The round button turns the sound off and on. The station goes on listening meanwhile, and the sound
comes back at this moment, as with any radio. If no sound comes, press it: a browser allows sound only
after a click. If the page says that there is only static, try a stronger station or move the antenna.

## Several radios

**Settings, Radios** lists the station's radios and what else is plugged in, and adds or removes them. It also
[restarts a HackRF](RECEIVERS.md#restart-a-hackrf) that receives only noise. With more than one radio, the
Station, Live, New observation, History and Records screens let you choose one: [Use several radios](RECEIVERS.md).

## Read the messages of aircraft, ships and sensors

Under **Find**, “Aircraft positions, 1090 MHz” has **Read aircraft for 30 s** and **Read aircraft
live**, and “Ship positions (AIS)” has the same for **ships**. Each lists who is near, where and how
fast, and keeps a record. **What the values mean, and how sure they are** explains the columns.
“Not received” means that the sender did not say it, or that the message was damaged.
[Read messages](DECODERS.md) says what to do if none is heard, also [for ships](SHIPS.md).

**Map** shows the same aircraft and ships where they were, from records or live.
[See them on a map](MAP.md) explains the markers and the panel beside the map, where whoever is new comes in at the top.

The entries for sensors, car keys, garage doors and meters have **Read sensors and remotes**. Their
records have a table each for sensors, remotes and what was not recognized. The code of a remote is
never shown, except for one of your own: under **Settings**, **My remotes**, an owner
[registers it](SENSORS.md#register-a-remote-of-your-own) by pressing it three times.

## Read and play a record

**Records** says what each one is, which signals were seen, and what you can do with it.
Filter by a known kind or the type of signal, or choose “Sound you can play”,
“Aircraft that were read”, “Ships that were read” or “Sensors and remotes that were read”. The last three show the newest reading above
the list, and every record has a badge with its kind. None of this uses the receiver;
**Listen now** does.

- A **recording** opens in a player with play and pause, a timeline and the volume. **Save** makes a
  WAV file of it. Only one thing plays at a time, so it silences live sound. A browser that supports it
  also shows the station and the song on the lock screen of a phone, with its buttons.
- A **scan** holds only how strong each frequency was. It cannot be played: a sweep looks at
  each frequency for a fraction of a second. If it saw public broadcasts, **Listen now** plays
  what is on the air there at this moment, as a new session. The first click adds a listening
  recipe if the station has none. If it cannot listen, a click says why and what to do.
- Each signal has a **type**. “Likely, from the frequency alone” means that the
  [band table](BANDS.md) says what is normally there. “Recognized while listening” means that
  the station heard an FM stereo signal there. “Read from its messages” means that it read
  whole messages there. “Probably made by the receiver itself” is a thin line at a multiple of the
  receiver's own clock, and nothing on the air. In the list of records it is “Made by the receiver”.
  No type says who transmitted.

Only FM radio and NOAA weather radio can be turned into sound. Calls
between people and private data are never played. Other signals have no sound, or need a decoder
that the station lacks. The page says which it is, next to each signal and in the
[band table](BANDS.md).

## What stands out

Every record starts with **What stands out**, in plain or technical words, with where the data is and what
does not follow from it. The Records screen lists under **To review** what is unusual and nobody has looked
at. [Highlights](HIGHLIGHTS.md) has the rules, and says what a review covers.

## What changed, and what it means

The Station screen and every scan in Records have a **What changed** part. It compares the scan
with what is usual, or with one record that you choose under **Compare with**.

- **Explained** changes follow from what the station recorded: other gains, everything changing
  at once, a signal that comes and goes, or a band where signals are short bursts.
- **Not explained** means that the station does not know why. It says what is unusual, since
  when, and whether nobody was watching just before. It never guesses a cause.
- Each has what you can do next: listen, scan again, see its history, or watch live. Only
  listening and watching use the receiver at once.

It takes 12 scans with the same settings to know what is usual. A new station says so.

**What lives here** explains the band: what a signal there looks like, how it behaves and what
you can do with it. Technical details open on a click. [The same guide](BANDS.md#how-to-read-each-type)
covers every type.

## The screens

| Screen | Answers |
| --- | --- |
| Station | What did the last sweep show? What changed from the usual level? What does [my own model](DISCUSS.md) say about it? |
| Find | What can I receive, and where is it? What does my antenna pick up? |
| Live | What is there right now, and how does it sound? |
| Map | Where were the aircraft and ships that the station heard, and how old is each position? And [where are we](PLACE.md), and [the others](PEOPLE.md)? What did [other sources](MESH.md) find? |
| History | How did one frequency behave? When did its level jump, and did others jump with it? When was nobody watching, and why? |
| Queue | Who has the receiver, who is next, what ran lately? |
| Records | What is worth a look? What does each observation hold? Then its highlights, sound, signals, settings, who asked for it, and a comparison. Export as JSON |
| Recipes | What can this station look at, how often, and what does it cost? |
| Agents | How do I connect an agent, and which ones have a login? |
| Settings | Local setup, how long data is kept, [limits](LIMITS.md) for the size of your computer, logins, agent grants, [models of your own](MODELS.md), [ways in for a phone](PHONE.md), [root](ROOT.md), RF engineer mode |
| Station health | Behind the status at the top right: what is broken and how to fix it |

The bar under the menu is on every screen. It says who has the receiver and holds **Stop
observation** and **Emergency stop**.

## What it promises

- **Looking never scans.** Only what says so uses the radio: the local agent with its checkbox ticked, and Go live, Listen, Read, Start
  scan, Start this scan, Scan once, Check what I can receive, Run one-off scan, Check receiver, and accepting a new receiver, which then checks
  it. A second click or a lost reply does not start anything twice.
- **Blind time is marked, never filled in.** Solid cyan is observed, amber stripes a
  hardware fault, slate dashes the station being off, purple stripes simulation. Lines break
  at gaps.
- **Stopped means stopped.** “Stop requested” becomes “Stopped at a safe boundary” only when
  the station reports it. The partial reading of a scan is discarded, and a live view is kept.
  Standing duties stay.
- **It says when it does not know.** If the station stops answering, a banner gives the age
  of what you see.

### What “typical” means

The median level of up to 200 earlier sweeps with the same range, bins and gains. The
typical range holds 8 of 10 of them. It takes 12 sweeps to have one. In History they come
from before the period shown, or, on a young station, from its first half. A level counts as
risen when it and every sweep since lie above that range. Levels are relative dB, not
calibrated, and never say who transmitted. Live views are averages over any length of time,
so they are not part of it.

## RF engineer mode

Off by default. Settings, **Advanced RF controls** adds **Tune** to the Station screen: LNA
and VGA gain, front-end amp, antenna power and bin width, for one scan.

- It never changes a recipe or a standing duty. The result is marked `manual_override`.
- The amp starts off and warns about overload. Antenna power needs a separate confirmation.
- The switch only shows the controls. Other logins also need `override_rf_params` and
  [`policy.allow_manual_overrides`](CONFIGURATION.md#policy). The owner may always.
- Sample rate and filter are shown but fixed: a HackRF sweep has only 20 MS/s and 15 MHz.
- The page says “applied”, not “confirmed”: a HackRF cannot report its gains.
- **Save as custom recipe** keeps a setting for later, under a name of its own.

## Agents

The page is complete without any. **Agents** connects one in four steps:

1. **What do you have?** An agent program, a model, or a system that runs many agents. A model, such as
   one in Ollama, needs no login: the page leads you to [Models](#models).
2. **Let agents connect.** Agent access is off until you turn it on here. It works at once.
3. **Give it a login**, with one of four [levels](specs/AUTH_MATRIX.md#permission-levels). **Allow everything**
   chooses all that a login can have, in one click. Live sessions, logins and the emergency stop stay with you.
4. **Set it up.** Copy the text for your program. It holds the secret, which is shown once. The page says
   when the agent has connected.

Below are the logins there are, and when each was last used. “Not since the station started” does not
mean never. Only an owner can do any of this. Settings, Access & agents also shows and revokes what
systems gave to their agents. More: [Connect and run an agent](workflows/AGENTS.md),
and [Manage agents and your own model](workflows/MANAGE.md).

Work by an agent carries its agent and run in the bar, the queue and the record.

## Models

The page is as complete without one. Settings, **Models** shows the [connections](MODELS.md) that there are.
**Find my models** looks for Ollama, LM Studio or vLLM on the station's computer, for owners only. **Choose another
model** lists what a server offers, with memory, context and what each one can do, to pick one.
Each model is one line with what decides. A click on that line shows the rest.
**Test connection** finds out whether a model can be used and what to do if not. Opening the page connects to nothing.
**Searching the internet** has a switch for each place where the local agent [may search](DISCUSS.md#let-it-search-the-internet). All are off at first, and only an owner turns them on.
**Tools of your own** connects [MCP servers and other programs](TOOL_SERVERS.md), and has a choice for each of their tools. An answer shows each call, and a button for one that waits.

With a model, **Ask Maxwell**, or [the name of your agent](VOICE.md#the-name-of-your-agent), is the large block at the top of the first page, and [folds away](DISCUSS.md#on-the-page) to a bar at the bottom. It answers from what the station recorded, with
sources. Asked about now, it looks first, unless the box next to the question is unticked: [Ask the local agent](DISCUSS.md#what-is-on-the-air-now).
Ask it to “play 90.3”, “show me the planes live” or “stop”, and [the page does it](DISCUSS.md#play-watch-stop-open).
It knows stations by name, takes “louder” and “mute”, and [knows what you have on the page](ON_THE_PAGE.md).
With [speech](VOICE.md) turned on, **Talk** next to the question takes your voice, and the answer is spoken too. Settings, **Voice** turns it on and off, and has the microphone, the speaker and the voice.
Settings, **Models** has the switch **Look at what is on the air** for that default. Without one there is a line that leads to the setup.
Each record has one too, and highlights and frequencies [lead to it](DISCUSS.md#about-one-thing). What you keep of its answers is on the page of the record, under [What agents made of it](INTERPRETATIONS.md).

The first page opens with the band of your first schedule, the [situation](DASHBOARD.md#the-situation), and what is worth a look now: a map if
aircraft or ships said where they are in the last hour, else a player for the strongest station. **Edit**
on a panel changes, sizes, moves or removes it, and **Add a panel** has more: [arrange the dashboard](DASHBOARD.md#change-it-by-hand). **Previous view** takes a step back, and **Reset view** brings the usual page back. **Emergency stop** and the card **Receiver**, which also says what plays, stay in sight whatever is arranged.

An answer can have a [visual](VISUALS.md) in it that fits the signal, and another agent can give you a link to one, which opens on a
screen of its own.

## Not there yet

| Missing | Why |
| --- | --- |
| Connections from the station to agent systems | [Work package 5](specs/CONNECTIONS.md) |
| Streets on the map, and paths over time | [Not built](MAP.md#not-there-yet) |
| AM and shortwave, pictures of weather satellites | [Planned](plans/WP15.md) |
| Stereo sound | Not built |
| Choosing the number of sweeps for one scan | The API has no such setting. Each recipe fixes it |
| Keeping the first sweeps of a stopped scan | A stopped job stores nothing ([contract](specs/CONTRACT.md#jobs)) |
| Recording which antenna was used | Not in the evidence. The [antenna setting](FINDER.md#say-which-antenna-you-have) decides only which records count for reception |

## Test it

```sh
task ui:test                       # needs Go and Node.js; downloads a browser once
task ui:test -- specs/agents.spec.js
task ui:shots                      # a picture of every screen
```

Each test starts a whole station with a scripted receiver and a made-up past
(`tests/ui/station`). Its data was never measured, and its serial number ends in `testonly`.
How the page is built: [Architecture](ARCHITECTURE.md#the-web-page).

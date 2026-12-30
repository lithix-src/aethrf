# Configuration

One YAML file. Start from [the example](../deploy/aetherrf.example.yaml). Back to the
[README](../README.md).

Check a file without starting anything:

```sh
aetherrf check-config --config station.yaml
```

A misspelled setting is an error, not a warning. The file is found through `--config`,
then `AETHERRF_CONFIG`, then `/etc/aetherrf/aetherrf.yaml`. In the
container it is a copy of `config/station.yaml`, so run `task up` after every change. That
checks the file, and a file with a mistake leaves the running station alone.

## Station

| Setting | Default | Meaning |
| --- | --- | --- |
| `station_id` | required | Lowercase name stamped on every observation |
| `mode` | required | `hackrf`, or [`simulation`](#simulation) for invented data. Each has its own journal |
| `data_dir` | required | Absolute path for the journals and logs |
| `socket` | `<data_dir>/aetherrf.sock` | The owner's API socket |
| `speech.socket` | none | The socket of the program that [hears and speaks](VOICE.md). `AETHERRF_SPEECH_SOCKET`, which `task voice:on` sets, replaces it |
| `log_level` | `info` | `debug`, `info`, `warn` or `error`: what is shown. [What is kept](LOGS.md#where-it-is-kept) never has less than `info` |
| `heartbeat` | `30s` | How precisely the start of a crash is known. 1s to 10m |

Durations are written like `30s`, `5m`, `36h` or `90d`.

These environment variables override the file: `AETHERRF_STATION_ID`, `AETHERRF_MODE`,
`AETHERRF_DATA_DIR`, `AETHERRF_SOCKET`, `AETHERRF_LOG_LEVEL`, `AETHERRF_LISTEN`,
`AETHERRF_ALLOW_PLAINTEXT`, `AETHERRF_MCP`, `AETHERRF_LIMITS_SIZE`, `AETHERRF_RESEARCH_CONTACT`. Three more are for [other devices](#other-devices), three
[connect a model](#models-of-your-own), and `AETHERRF_BRAVE_TOKEN` is for [searching the internet](#searching-the-internet). `AETHERRF_PAGE_URL` changes only the address in the link that
`aetherrf sign-in` prints. Two in `.env` or the shell are for Docker Compose, and not for the station:
`AETHERRF_CONFIG_FILE` names the file that goes into the image, and `AETHERRF_VERSION` the version that
it reports. `task` sets the second one. `AETHERRF_COPY_RECORDS=true` there has [each update copy the records](DEPLOYMENT.md#data) first.

## Simulation

`mode: simulation` replaces the radio with a simulated one: a noise floor and a few
made-up signals. Its evidence is marked `simulation` everywhere, lives in its own journal,
and never mixes with real observations. The station never switches to it by itself.
`task demo` runs such a station beside your real one.

## Network

No port is open unless `listen` is set. Every call but the health check then needs a
login: see [Connecting clients](CLIENTS.md).

| Setting | Default | Meaning |
| --- | --- | --- |
| `network.listen` | none | Address and port, such as `127.0.0.1:8437` |
| `network.tls_cert`, `network.tls_key` | none | Absolute paths of PEM files. Required for any address that other machines can reach. Read when the port opens, so restart after renewing them |
| `network.allow_plaintext` | `false` | Accepts such an address without TLS. Only for a port that something else protects, because credentials can be read on the way |

```yaml
network:
  listen: 0.0.0.0:8437
  tls_cert: /etc/aetherrf/tls/cert.pem
  tls_key: /etc/aetherrf/tls/key.pem
```

If the port cannot open, the station logs why, keeps trying and keeps observing.

### Other devices

For your phone. `task phone:tailscale` and `task phone:direct` set these for you: [Use the station from a phone](PHONE.md).

| Setting | Variable | Meaning |
| --- | --- | --- |
| `network.addresses` | `AETHERRF_ADDRESSES` | What leads to `listen` from other devices, such as `https://my-pc.example.ts.net`. Only for links and for the page, and opens nothing. `https` only |
| `network.direct_listen` | `AETHERRF_DIRECT_LISTEN` | Address and port of a second port, such as `0.0.0.0:8443`. Always encrypted, and refuses senders on the internet. None by default |
| `network.direct_names` | `AETHERRF_DIRECT_NAMES` | What other devices call this computer, such as `192.168.1.20`. Required with `direct_listen`. The certificate is made for them, and made anew when they change |

In a variable, commas separate several values. An address on the internet is refused in both lists. The certificate and its key are in
`direct-port.pem` in the data directory.

## Agents (MCP)

| Setting | Default | Meaning |
| --- | --- | --- |
| `mcp.enabled` | `false` | Lets agents connect to `/mcp` on the network port, with the same logins and permissions as the API |

An owner can also switch it on the page, under **Agents**, without a restart. That holds until this setting changes.
It needs an open port: without one, the station logs a warning and runs on.
[Connect and run an agent](workflows/AGENTS.md) has the steps.

## Models of your own

Optional, and none is the normal state. [Connect a model](MODELS.md) has the steps. An owner can
[set one up on the page](MODELS.md#2-tell-the-station), without anything here. For a station that nobody sets up by hand, its
address in `AETHERRF_MODEL_URL` is enough, and an owner can replace it on the page until it changes here.
`AETHERRF_MODEL_NAME` fixes one here, and `AETHERRF_MODEL_KEY` is for a server that wants a key. They make a connection with the name `model`. For more, use the file:

```yaml
agent_connections:
  - name: desk
    type: openai_compatible
    url: http://192.168.1.20:11434/v1
    model: name-of-your-model
    timeout: 5m
```

| Setting | Default | Meaning |
| --- | --- | --- |
| `name` | required | Lowercase name, used once |
| `type` | required | `openai_compatible`, which Ollama, LM Studio and vLLM are. No other one is built |
| `url` | required | Where the server is, normally ending in `/v1`. No key or password in it |
| `model` | none | The name that the server gives the model. Without it, choose one on the page. A change here replaces that choice |
| `key_env` | none | The **name** of the environment variable that holds the key, never the key. Compose passes on only `AETHERRF_MODEL_KEY` |
| `level` | `read` | What the model may do. Only `read` is accepted |
| `allow_public` | `false` | Accepts a server outside of this computer and private networks, with `https` only |
| `timeout` | `reply_seconds` of the [limits](#limits), normally 2 minutes | The longest that one reply may take. 10s to 30m |

A mistake here is an error like any other. A server that is not there, or a key that is not set, is not: the station
runs, and the connection's test says what is wrong.

## Scan library

Optional. `scan_library` holds [methods of your own](LIBRARY.md#add-a-method-of-your-own) for agents, next to the built-in
ones. Each has these settings:

| Setting | Default | Meaning |
| --- | --- | --- |
| `id`, `title`, `use_when` | required | Its name, and for which questions it is. The `id` of a built-in method replaces that |
| `needs`, `time`, `complete_when`, `cannot_tell` | required | What it takes, how long, when it is done, and what does not follow |
| `steps` | required | Each has `do`, and if it uses a tool, `tool`, `arguments` and `fill_in` |
| `results` | required | Each has `see`, `means` and `then` |
| `recipes` | none | Profiles of this file, or of the finder, that its steps scan with. Not those saved over the API |
| `words`, `signals`, `any_frequency` | none | More words to find it by, [finder](SIGNALS.md) entries, or that it suits any frequency |
| `see_also`, `processing`, `tried` | none | Other methods, the [processing](PROCESSING.md) behind it, and what was tried with a radio |

## Searching the internet

Optional and off. An owner can turn it on [on the page](DISCUSS.md#let-it-search-the-internet), without a restart, and that holds until
`research.services` changes here.

```yaml
research:
  services: [wikipedia]
```

| Setting | Default | Meaning |
| --- | --- | --- |
| `research.services` | none | Where the local agent may search: `wikipedia`, `brave` |
| `research.contact` | none | A web or e-mail address that goes with each search. Wikipedia asks programs for one, and answers fewer searches without it. **It leaves the station** |
| `AETHERRF_BRAVE_TOKEN` | none | Only in the environment: your [Brave Search](https://api-dashboard.search.brave.com) token. Without it Brave stays off, and nothing else changes |

## Policy

| Setting | Default | Meaning |
| --- | --- | --- |
| `policy.allow_manual_overrides` | `false` | Lets clients and agents that hold `override_rf_params` change gains or bin width for one job. The owner always can |
| `policy.follow_up_depth` | `3` | How many scans in a row can [lead to one another](INTERPRETATIONS.md#how-long-a-chain-may-be), 0 to 10. With 0 only owners start follow-ups |

## Web page

| Setting | Default | Meaning |
| --- | --- | --- |
| `ui.advanced_rf_controls` | `false` | Shows manual tuning in the [web page](UI.md#rf-engineer-mode). It permits nothing: `policy` does |
| `ui.agent_name` | `Maxwell` | What the station's agent [is called](VOICE.md#the-name-of-your-agent), 2 to 30 English letters |

Both can also be changed in the page. That lasts until you next edit it here: the latest
change wins.

## Limits

How much the station and its local agent may do. [Limits](LIMITS.md) lists all of them with what they do, their usual
values and what is allowed. None is needed here.

```yaml
limits:
  size: large
  scans_per_question: 8
```

| Setting | Default | Meaning |
| --- | --- | --- |
| `limits.size` | `normal` | `small`, `normal` or `large`: a set of values for a computer of that size. `AETHERRF_LIMITS_SIZE` comes before it |
| `limits.` and the [name of a limit](LIMITS.md#all-limits) | that of the size | One limit that differs. Seconds can be written as `10m` |

An owner can also change them on the page. That lasts until you next edit them here: the latest change wins.

## Live view

A [live view](UI.md#go-live) uses the receiver until someone stops it. These limits end one
that was forgotten.

| Setting | Default | Meaning |
| --- | --- | --- |
| `live.max_session` | `1h` | The longest a live view can run |
| `live.unattended` | `20s` | How long it goes on after its page was closed or lost its connection |

What was measured until then is kept. They are the limits `live_session_seconds` and `live_unattended_seconds` under their older
names. Set each of them in one place only.

## Retention

| Setting | Default | What is removed |
| --- | --- | --- |
| `retention.spectra` | `90d` | Per-bin power. The observation and its summary stay |
| `retention.observations` | `365d` | Observations, coverage and jobs |
| `retention.events` | `90d` | Events. A client that was away longer is told how many it missed |
| `retention.audio` | `30d` | Recorded sound. The rest of its record stays |
| `retention.audio_max_bytes` | `1_000_000_000` | The oldest sound, as soon as all of it together takes more bytes than this |
| `retention.video` | `30d` | Recorded [television](TELEVISION.md). The rest of its record stays |
| `retention.video_max_bytes` | `10_000_000_000` | The oldest television, as soon as all of it together takes more bytes than this. At least `10_000_000` |
| `retention.discussions` | `30d` | [Questions to a model](DISCUSS.md) and its answers, counted from the last question |
| `retention.interval` | `1h` | How often this runs |

Grants that have ended and idempotency keys go with the jobs they belong to.

Removed time reads as `no_record`, never as `idle`.

The owner, and no other login, can also change all but the interval, in the page or over the API. That lasts until you next edit
`retention` in this file: the latest change wins.

A spectrum takes one byte per bin. The four duties of the example, 200 and 1,000 bins every 5 minutes
and 200 and 80 bins every 15, produce about 380 KB of spectra a day, plus some overhead per record.

Sound takes 64 KB a second, so 1 GB holds about 4 hours. Television takes 400 to 500 KB a second, so 10 GB hold about 6 hours. The file on disk does not shrink
when something is removed. Its space is used again.

## Profiles

A profile is a recipe for one observation. The web page calls it a recipe. This version has
seven classes: `spectrum_sweep`, `broadcast_audio`, `broadcast_tv`, `iss_sstv`, `aviation_adsb`, `maritime_ais` and `ism_sensors`.
The names `finder`, `reception-check`, `look-closer` and `find-…` belong to the built-in recipes of the
[finder](FINDER.md), which need no configuration.

### Sweeps

```yaml
profiles:
  - id: fm_baseline
    title: FM broadcast baseline
    class: spectrum_sweep
    max_duration: 30s
    spectrum_sweep:
      start_hz: 88_000_000
      stop_hz: 108_000_000
      bin_width_hz: 100_000
```

| Setting | Default | Limits |
| --- | --- | --- |
| `max_duration` | `30s` | The observation is stopped and reported after this |
| `start_hz`, `stop_hz` | required | Whole MHz, 1 MHz to 6 GHz |
| `bin_width_hz` | required | 10,000 to 1,000,000 |
| `sweeps` | `1` | 1 to 1000 |
| `lna_gain_db` | `16` | 0 to 40 in steps of 8 |
| `vga_gain_db` | `20` | 0 to 62 in steps of 2 |
| `amp_enabled` | `false` | Can overload near strong transmitters |
| `bias_tee_enabled` | `false` | Puts 3.3 V on the antenna port. Can damage some antennas |

### Listening

```yaml
  - id: listen
    title: Listen to a broadcast
    class: broadcast_audio
    broadcast_audio:
      frequency_hz: 98_100_000
      seconds: 30
```

| Setting | Default | Limits |
| --- | --- | --- |
| `frequency_hz` | required | A public broadcast: FM radio, 87.5 to 108 MHz, or one of the seven NOAA weather channels, 162.4 to 162.55 MHz. Anything else is refused |
| `seconds` | `30` | 5 to 120. The length of a timed recording, and the most that a request can ask for. A live session does not use it |
| `max_duration` | `seconds` plus 30 s | At least `seconds` plus 10 s |
| gains, `amp_enabled`, `bias_tee_enabled` | as for a sweep | As for a sweep |

One such profile is enough: whoever may use it can tune it to any station in these bands.
Without one, the page offers to add it.

### Television

```yaml
  - id: watch
    title: Watch television
    class: broadcast_tv
    broadcast_tv:
      frequency_hz: 539_000_000
      seconds: 30
```

| Setting | Default | Limits |
| --- | --- | --- |
| `frequency_hz` | required | Any frequency of a television channel from 2 to 36. The station uses the middle of the channel. Anything else is refused |
| `program` | the first one | 1 to 65535: the `number` of one of the programs in the channel |
| `seconds` | `30` | 5 to 120, as for listening |
| `max_duration` | `seconds` plus 30 s | At least `seconds` plus 10 s |
| gains, `amp_enabled`, `bias_tee_enabled` | as for a sweep | As for a sweep |

One is enough for all channels, and the page can add it. [What it needs](TELEVISION.md#what-it-needs).

### Pictures from the space station

Not needed to [look for pictures](PICTURES.md): the finder has a recipe for each frequency. Add one for another length or other gains.

```yaml
  - id: space
    title: Pictures from the space station
    class: iss_sstv
    iss_sstv:
      frequency_hz: 437_550_000
      seconds: 600
      lna_gain_db: 40
      vga_gain_db: 24
```

| Setting | Default | Limits |
| --- | --- | --- |
| `frequency_hz` | required | `437_550_000` or `145_800_000`. Anything else is refused |
| `seconds` | `600` | 5 to 900. A live session does not use it |
| `max_duration` | `seconds` plus 30 s | At least `seconds` plus 10 s |
| gains, `amp_enabled`, `bias_tee_enabled` | as for a sweep | As for a sweep |

### Aircraft messages

Not needed to [read aircraft](DECODERS.md): the finder has a recipe for it. Add one for another
length or other gains, or to read on a schedule from this file.

```yaml
  - id: planes
    title: Aircraft messages
    class: aviation_adsb
    aviation_adsb:
      seconds: 60
      lna_gain_db: 40
      vga_gain_db: 20
```

| Setting | Default | Limits |
| --- | --- | --- |
| `seconds` | `30` | 5 to 300. A live session does not use it |
| `max_duration` | `seconds` plus 30 s | At least `seconds` plus 10 s |
| gains, `amp_enabled`, `bias_tee_enabled` | as for a sweep | As for a sweep |

There is no frequency to set. It is always 1090 MHz.

### Ship messages

Not needed to [read ships](SHIPS.md) either. The settings are those for aircraft, with two
differences: `seconds` is `120` by default and 5 to 600, and it always reads both AIS channels.

```yaml
  - id: ships
    title: Ship messages
    class: maritime_ais
    maritime_ais:
      seconds: 600
      lna_gain_db: 32
      vga_gain_db: 30
```

### Sensors and remotes

Not needed to [read sensors and remotes](SENSORS.md) either. The settings are those for ships, and
`frequency_hz`, which has no default. It is `315000000`, `319500000`, `345000000`, `390000000`,
`433920000` or `915000000`:

```yaml
  - id: garden_sensors
    title: Garden sensors
    class: ism_sensors
    ism_sensors:
      frequency_hz: 433920000
      seconds: 300
      lna_gain_db: 24
      vga_gain_db: 24
```

Remotes of your own are registered on the page, and never in this file.

### Custom recipes

Custom recipes can also be saved over the API or in the page. The API cannot change the ones
in this file. If both use an ID, this file wins.

## Duties

A duty repeats a profile.

```yaml
duties:
  - { id: fm, profile: fm_baseline, cadence: 5m }
```

`cadence` must be at least the profile's `max_duration`. Duties in this file share the main radio, also if there are [several](RECEIVERS.md): when
two are due together, the one listed first goes first. After an outage a duty runs once
and reports how many slots it missed.

Removing or renaming a duty retires the old one. Its history stays.

Duties can also be added over the API (`PUT /v1/admin/duties/{id}`). The API cannot change
the ones in this file. If you remove the profile that an API duty uses, it is retired.

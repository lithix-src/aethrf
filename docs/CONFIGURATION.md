# Configuration

One settings file says what your station is, what it watches and what it may do. Back to the [README](../README.md).

## Where a setting lives

| Where | What is there | To change it |
| --- | --- | --- |
| `config/station.yaml`, the settings file | The name, [what it watches](PROFILES.md), how long records are kept, what it may do | Edit it, then run the [install script](INSTALL.md) again, or `task up` |
| `.env`, for Docker | Whether the page's port is open, [ways in for your phone](PHONE.md), whether updates [copy the records](DEPLOYMENT.md#data), and what is secret, such as the key of a model | The same. `task phone:tailscale`, `task phone:direct` and `task phone:links` write it for you |
| [The page](UI.md), kept with the records | Logins, [further radios](RECEIVERS.md), the antenna, [remotes of your own](SENSORS.md#register-a-remote-of-your-own), [tools of your own](TOOL_SERVERS.md) and their tokens, recipes and schedules that you add there | On the page or over the API, at once. None of these has a place in the file |
| Either the file or the page | Limits, how long records are kept, how often it [refreshes](REFRESH.md), agents, [speech](VOICE.md#turn-it-on), a model of your own, searching the internet, manual tuning | The latest change wins, here or there |

The page wins over the file only until you change that part of the file. A variable in `.env` wins over the file always.

## The settings file

The [starting file](../deploy/aetherrf.example.yaml) has each part with a comment, and the optional ones turned off. The
install script and `task up` make your copy, `config/station.yaml`, and never replace it. This is a complete one:

```yaml
version: 1
station_id: garden
mode: hackrf
duties:
  - { id: fm, profile: fm_baseline, cadence: 5m }
profiles:
  - id: fm_baseline
    title: FM broadcast baseline
    class: spectrum_sweep
    spectrum_sweep: { start_hz: 88_000_000, stop_hz: 108_000_000, bin_width_hz: 100_000 }
```

`version` is the number of this format, and may be left out. A file with a higher one is for a newer AetherRF, and is refused.
Files from before it had a number mean the same as ever.

### When there is a mistake

Nothing that runs is touched. You are told all mistakes at once, with their lines:

```
line 3: there is no setting "retention.audo". Did you mean "audio"?
line 5: profile "fm": start_hz 88500000 must be below stop_hz 88000000
AETHERRF_LIMITS_SIZE: limits: size "huge" must be small, normal or large
```

The last one is not in the file: that variable is set in `.env`. To check a file yourself, also one that is somewhere else:

```sh
docker compose exec -T station aetherrf check-config --config /dev/stdin < config/station.yaml
```

Without Docker it is `aetherrf check-config --config station.yaml`. The program finds its file through `--config`, then
`AETHERRF_CONFIG`, then `/etc/aetherrf/aetherrf.yaml`, where the container has its copy.

## Station

| Setting | Default | Meaning |
| --- | --- | --- |
| `station_id` | required | Lowercase name stamped on every observation |
| `mode` | required | `hackrf`, or [`simulation`](#simulation) for invented data. Each has its own journal |
| `data_dir` | `/var/lib/aetherrf` | Absolute path for the journals and logs. With Docker leave it as it is |
| `socket` | `/run/aetherrf/aetherrf.sock` | The owner's API socket. If `data_dir` is set and this is not, it is `aetherrf.sock` there |
| `speech.enabled` | `false` | Whether [hearing and speaking](VOICE.md) is on at first. The page changes it too, and the latest change wins |
| `speech.socket` | none | The socket of the program for it. With Docker it is set already |
| `speech.directory` | none | The directory for its voices, which that program reads. Without it the page cannot turn speech on or off, and it is on whenever there is a socket |
| `log_level` | `info` | `debug`, `info`, `warn` or `error`: what is shown. [What is kept](LOGS.md#where-it-is-kept) never has less than `info` |
| `heartbeat` | `30s` | How precisely the start of a crash is known. 1s to 10m |

Durations are written like `30s`, `5m`, `36h` or `90d`.

These environment variables override the file: `AETHERRF_STATION_ID`, `AETHERRF_MODE`,
`AETHERRF_DATA_DIR`, `AETHERRF_SOCKET`, `AETHERRF_LOG_LEVEL`, `AETHERRF_LISTEN`,
`AETHERRF_ALLOW_PLAINTEXT`, `AETHERRF_MCP`, `AETHERRF_REFRESH_EVERY`, `AETHERRF_LIMITS_SIZE`, `AETHERRF_RESEARCH_CONTACT`,
`AETHERRF_VOICE`, `AETHERRF_SPEECH_SOCKET`, `AETHERRF_SPEECH_DIR`. Three more are for [other devices](#other-devices), three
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

For your phone, and for [links to other people's phones](PEOPLE.md). `task phone:tailscale`, `task phone:direct` and `task phone:links` set these for you: [Use the station from a phone](PHONE.md).

| Setting | Variable | Meaning |
| --- | --- | --- |
| `network.addresses` | `AETHERRF_ADDRESSES` | What leads to `listen` from other devices, such as `https://my-pc.example.ts.net`. Only for links and for the page, and opens nothing. `https` only |
| `network.direct_listen` | `AETHERRF_DIRECT_LISTEN` | Address and port of a second port, such as `0.0.0.0:8443`. Always encrypted, and refuses senders on the internet. None by default |
| `network.direct_names` | `AETHERRF_DIRECT_NAMES` | What other devices call this computer, such as `192.168.1.20`. Required with `direct_listen`. The certificate is made for them, and made anew when they change |
| `network.guest_listen` | `AETHERRF_GUEST_LISTEN` | Address and port for the one page that a link opens, such as `127.0.0.1:8438`. Open only while a link is in use. None by default |
| `network.guest_address` | `AETHERRF_GUEST_ADDRESS` | What leads there from the internet, and encrypts, such as `https://my-pc.example.ts.net:8443`. Required with `guest_listen` |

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
| `ui.agent_voice` | the first voice, as it is | How it [sounds](VOICE.md#how-it-sounds) for everyone who did not choose otherwise: `voice`, one of `GET /v1/voice`, `speed`, 70 to 130 percent, and `pitch`, 85 to 115 percent |

All of them can also be changed in the page. That lasts until you next edit it here: the latest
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

## Refresh

| Setting | Default | Meaning |
| --- | --- | --- |
| `refresh.every` | `30m` | How often the station [looks by itself](REFRESH.md) at everything that can be received here, while the radio is free. `10m` to `24h`, or `0s` for never. `AETHERRF_REFRESH_EVERY` replaces it |

An owner, or a login with `manage`, can also change it on the page or over the API. The latest change wins.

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
| `retention.discussions` | `30d` | [Questions to a model](DISCUSS.md) and its answers, counted from the last question. [Notes](MEMORY.md) stay until someone deletes them |
| `retention.interval` | `1h` | How often this runs |

Grants that have ended and idempotency keys go with the jobs they belong to.

Removed time reads as `no_record`, never as `idle`.

The owner, and no other login, can also change all but the interval, in the page or over the API. That lasts until you next edit
`retention` in this file: the latest change wins.

A spectrum takes one byte per bin. The four duties of the example, 200 and 1,000 bins every 5 minutes
and 200 and 80 bins every 15, produce about 380 KB of spectra a day, plus some overhead per record.

Sound takes 64 KB a second, so 1 GB holds about 4 hours. Television takes 400 to 500 KB a second, so 10 GB hold about 6 hours. The file on disk does not shrink
when something is removed. Its space is used again.

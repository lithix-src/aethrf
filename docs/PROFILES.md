# Recipes and schedules in the settings file

What the station watches: the sections `profiles` and `duties` of the [settings file](CONFIGURATION.md). Back to the
[README](../README.md).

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

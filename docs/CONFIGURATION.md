# Configuration

One YAML file. Start from [the example](../deploy/aetherrf.example.yaml). Back to the
[README](../README.md).

Check a file without starting anything:

```sh
aetherrf check-config --config station.yaml
```

A misspelled setting is an error, not a warning. The file is found through `--config`,
then `AETHERRF_CONFIG`, then `/etc/aetherrf/aetherrf.yaml`. Changes take effect at restart.

## Station

| Setting | Default | Meaning |
| --- | --- | --- |
| `station_id` | required | Lowercase name stamped on every observation |
| `mode` | required | `hackrf` or `simulation`. Each has its own journal |
| `data_dir` | required | Absolute path for the journals |
| `socket` | `<data_dir>/aetherrf.sock` | The owner's API socket |
| `log_level` | `info` | `debug`, `info`, `warn` or `error` |
| `heartbeat` | `30s` | How precisely the start of a crash is known. 1s to 10m |

Durations are written like `30s`, `5m`, `36h` or `90d`.

These environment variables override the file: `AETHERRF_STATION_ID`, `AETHERRF_MODE`,
`AETHERRF_DATA_DIR`, `AETHERRF_SOCKET`, `AETHERRF_LOG_LEVEL`.

## Retention

| Setting | Default | What is removed |
| --- | --- | --- |
| `retention.spectra` | `90d` | Per-bin power. The observation and its summary stay |
| `retention.observations` | `365d` | Observations, coverage and jobs |
| `retention.events` | `90d` | Events. A client that was away longer is told how many it missed |
| `retention.interval` | `1h` | How often this runs |

Removed time reads as `no_record`, never as `idle`.

A spectrum takes one byte per bin. The two example duties, 200 and 1,000 bins every
5 minutes, produce about 350 KB of spectra a day, plus some overhead per record.

## Profiles

A profile is a recipe for one observation. Only `spectrum_sweep` can be used in this
version.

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

## Duties

A duty repeats a profile.

```yaml
duties:
  - { id: fm, profile: fm_baseline, cadence: 5m }
```

`cadence` must be at least the profile's `max_duration`. Duties share one receiver: when
two are due together, the one listed first goes first. After an outage a duty runs once
and reports how many slots it missed.

Removing or renaming a duty retires the old one. Its history stays.

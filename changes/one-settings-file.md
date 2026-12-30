# One settings file, and an installer that starts from nothing

## Added

- **Install with one file**: on Linux, `install.sh` alone is enough. It asks, and gets the rest into `~/aetherrf`. See
  [Install](../docs/INSTALL.md#get-the-files).
- `install.sh --check` only looks whether Docker, the space, the port, the radio and your settings are ready. `--name garden`
  names a new station. On Windows they are `install.cmd -Check` and `-StationName garden`.
- **Mistakes in the settings say where and what**: all at once, each with its line, and what you probably meant. If a variable in
  `.env` is the cause, it is named. See [When there is a mistake](../docs/CONFIGURATION.md#when-there-is-a-mistake).
- [Where a setting lives](../docs/CONFIGURATION.md#where-a-setting-lives): the settings file, `.env` or the page.
- The settings file has a format number, `version: 1`. It may be left out.

## Changed

- The [starting file](../deploy/aetherrf.example.yaml) is in the order that a new user needs. `data_dir` and `socket` have defaults,
  so only `station_id` and `mode` are needed.
- The install script has the new version read your settings and `.env` before it replaces a station, and finds a port in use before
  it changes anything.
- The install script no longer asks to copy the records, and `--yes` no longer copies them. Like `task update` it does so only with
  `AETHERRF_COPY_RECORDS=true` in `.env`. See [Data](../docs/DEPLOYMENT.md#data).
- Recipes and schedules in the settings file have a [document of their own](../docs/PROFILES.md).

## Upgrading

- Nothing has to be changed. Settings files of earlier versions mean the same as before.

## Handoff

Lint, all Go tests with the race detector, the document samples, the example configuration and `task install:check` passed on Linux
x86-64, 2026-12-30. The browser tests were not run, because the page did not change.

A real first installation, an update, a copy, a mistake in the file and one in `.env` were run with Docker on Linux x86-64, on
2026-12-30, without a radio. The Dockerfile there had additions for the proxy of that computer. Started alone, the script got the files from GitHub.

Tests that changed: three in `tests/install/update_test.go` now ask for a copy first, because the owner wants none by default,
as in [the change before](../docs/DEPLOYMENT.md#data). `tests/docs/current_test.go` also reads the new document. The plan's scenario AF says the same.

### Not verified

- Still nobody has run `install.cmd` on a real Windows. Its new options `-Check` and `-StationName` ran only against stand-ins.
- Installing Docker with `apt`, ARM64, and downloading the archive without Git, which ran only against a stand-in.

### Known limits

- `install.cmd` alone does not get the rest. On Windows the ZIP or a clone is needed.
- A line cannot be named for a mistake in one limit, only for the section `limits`.

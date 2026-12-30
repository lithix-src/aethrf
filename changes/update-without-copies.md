# Update without copies of the records

## Changed

- **`task update` and `task station:renew` no longer copy the records to `backups/`.** That saves space and the pause. To
  get copies back, put `AETHERRF_COPY_RECORDS=true` into `.env`. `task station:backup` still makes one at any time. See
  [Data](../docs/DEPLOYMENT.md#data).

## Upgrading

- Without a copy there is no way back to an older version once the journal has a new format.
- Copies that earlier updates made stay in `backups/` until you delete them.

## Handoff

Lint, all Go tests with the race detector, the document samples and the example configuration passed on Linux
x86-64, 2026-12-30. No radio was connected. `tests/update` runs the script with a stand-in for Docker. The tests there that
expect a copy now ask for one first, because the owner changed the default. No contract or scenario test changed.

### Not verified

- No real Docker engine was used this time. Without a copy, starting the new version is what `task up` does.

### Known limits

- `install.sh` still offers a copy, and `--yes` makes one, because it is for people who are new to the station.
- Notes of earlier changes still say to run `task station:backup` first. They are for people who update to a release.

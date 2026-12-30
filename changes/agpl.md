# AGPL 3.0

## Added

- The page links to the source of the station and to its license, at the bottom of every screen and before signing in.

## Changed

- AetherRF is under the [GNU Affero General Public License 3.0](../LICENSE). You may use, change and share it, also for money. Who passes
  on a changed version, or lets others use one over a network, has to offer them its source.
  [What that means for you](../docs/LICENSING.md).

## Upgrading

- Copies taken from `main` between 2026-12-28 and this change were under the Apache License 2.0 and stay under it. The versions
  before had no license.
- If you changed AetherRF and let others use it over a network, put the address of your source where
  [this guide](../docs/LICENSING.md#if-you-change-it) says.

## Handoff

Every part of the station that is not ours was looked up, and may be combined with the AGPL 3.0. The words of the license were compared with the
text that two other projects ship. Its lines are longer here, so that the file stays under 400 lines.

On Linux x86-64, lint, all Go tests with the race detector, the config check and all 207 browser tests passed. No radio was connected.
No earlier test changed. The image was built and has what `task image:check` asks for, the license in `/usr/share/aetherrf/LICENSE`, and
two new labels.

### Open

- No copyright line names the owner yet. The owner chooses the name.

### Not verified

- The image was not started with a radio, and not on Rancher Desktop.
- No lawyer looked at any of this.

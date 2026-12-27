# Only the owner decides how long data is kept

## Changed

- **How long data is kept** can be changed only by the owner. Agents and logins with the level
  `manage` or `full` can still read the limits. See
  [Decide what is kept](../docs/workflows/OPERATE.md#decide-what-is-kept).

## Upgrading

- A script that changes these limits with a `manage` login now gets `403`. Give it an owner login, or
  use the page.
- The MCP tool `aetherrf_set_retention` is gone, for every login.
- Limits that a login set earlier stay in force. Look at them once, under Settings.

## Handoff

`task check` and the browser tests passed on Linux x86-64. No radio was connected.

The owner decided on 2026-12-27 that others may not shorten the limits. Making them longer is refused
too: it can fill the disk, and one rule is easier to check than two.

Two earlier tests used a change of retention as one step of what a managing client may do, which is no
longer true. `TestManage_TrustedClientRunsTheStation` now changes the page's settings there, and
`TestO_ATrustedClientRunsTheStation` leaves the step out. New are
`TestManage_OnlyAnOwnerChangesHowLongRecordsAreKept` and a browser test in `signin.spec.js`.

### Open edge cases

- Recorded sound also has a limit on its total size. Whoever may record can still push out the oldest
  sound by recording a lot, as before.

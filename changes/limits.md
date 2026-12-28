# Limits that you set

## Added

- **Limits**: choose Small, Normal or Large for your computer, or change single limits, under Settings, Limits. A computer with a large
  graphics card can let the model read more, look more often and write longer answers. The station suggests a size and says why, and
  changes nothing by itself. Only an owner can change them. [Limits](../docs/LIMITS.md) lists all of them.
- The same in the configuration file, in the section `limits`, and `AETHERRF_LIMITS_SIZE` for a station that nobody sets up by hand.
- `GET /v1/limits` and the agents' tool `aetherrf_read_limits` tell every login what holds, and `PUT /v1/admin/limits` changes it.
- How much television one session records is one of these limits too. It was fixed at 5 minutes, which stays the usual value.
- An answer that met a limit says which one, what was left out and where to change it. Programs find it in `limits_reached`.

## Changed

- Nothing if you change nothing: the usual values are the numbers that were fixed before.
- `live.max_session` and `live.unattended` still work, and are now two of these limits under older names.

## Handoff

On Linux x86-64 with 4 processors, 2026-12-28, with main up to pull request 55. The model and the radios are scripted.

- Lint with 0 issues, the document samples and the example configuration passed.
- All 373 scenario tests passed with the race detector, in four parts.
- All other Go tests passed with the race detector but one, `TestVideoToolFails` in `internal/receiver/hackrf`. It passed without the race
  detector, and three times alone with it. With the rest of its package it reaches the 5 seconds after which a silent radio is a
  fault. Nothing in that package, or in what it uses, differs from main.
- Of 151 page tests 149 passed at once. One counted the limits and was corrected. `only one thing plays at a time` waited in vain for a button in
  the full run, and passed in 4 of 4 later runs.

The number of tools in
`tests/scenario/o_mcp_clients_test.go` went from 21 to 22, because an agent that observes has one more tool. No other earlier test changed.
No migration: the limits are one more entry of the station's settings.

### Not verified

- A real model with more context, and whether Large fits on a graphics card with 16 GB together with the model.
- A computer without a graphics card, or with two processors.
- A radio: decoders that wait for each other were tested with scripted ones.

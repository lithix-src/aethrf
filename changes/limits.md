# Limits that you set

## Added

- **Limits**: choose Small, Normal or Large for your computer, or change single limits, under Settings, Limits. A computer with a large
  graphics card can let the model read more, look more often and write longer answers. The station suggests a size and says why, and
  changes nothing by itself. Only an owner can change them. [Limits](../docs/LIMITS.md) lists all of them.
- The same in the configuration file, in the section `limits`, and `AETHERRF_LIMITS_SIZE` for a station that nobody sets up by hand.
- `GET /v1/limits` and the agents' tool `aetherrf_read_limits` tell every login what holds, and `PUT /v1/admin/limits` changes it.
- An answer that met a limit says which one, what was left out and where to change it. Programs find it in `limits_reached`.

## Changed

- Nothing if you change nothing: the usual values are the numbers that were fixed before.
- `live.max_session` and `live.unattended` still work, and are now two of these limits under older names.

## Handoff

Lint, all Go tests with the race detector, the document samples, the check of the example configuration and all 127 page tests passed
on Linux x86-64, 2026-12-28. The model and the radios in them are scripted. The scenario tests with the race detector were run in four
parts: together, next to the page tests, they met Go's limit of 10 minutes on 4 processors. The number of tools in
`tests/scenario/o_mcp_clients_test.go` went from 20 to 21, because an agent that observes has one more tool. No other earlier test changed.
No migration: the limits are one more entry of the station's settings.

### Not verified

- A real model with more context, and whether Large fits on a graphics card with 16 GB together with the model.
- A computer without a graphics card, or with two processors.
- A radio: decoders that wait for each other were tested with scripted ones.

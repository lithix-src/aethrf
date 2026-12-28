# Documents that stay current

## Added

- [Manage agents and your own model](../docs/workflows/MANAGE.md): see who has access and what they did, change what an agent
  may do, pause or end access, and change, test or disconnect your model.

## Fixed

- **Every document was compared with what is built.** Several still described an earlier state: which programs
  are in the container, what `aetherrf-rx` receives, how much the example schedule stores, and that no model
  can be connected.
- [Operate a station](../docs/workflows/OPERATE.md#let-others-in) leads to the Agents screen, and
  [Read messages](../docs/DECODERS.md#allow-it) shows how to make each login that its samples use.
- [Use the station](../docs/workflows/USE.md) leads to the local agent, the closer look and the scan library.
- [Connecting clients](../docs/CLIENTS.md#2-enroll-the-client) lists the requests for managing logins, and
  [Configuration](../docs/CONFIGURATION.md#station) every environment variable.
- While the local agent answers, the token counts that you read no longer change halfway through.

## Changed

- `task image:check` also checks that the image has `rtl_433`.
- `task docs:samples` fails if a setting, environment variable, event, API operation, MCP tool or package is in
  no document. It cannot tell whether a sentence is still true.

## Handoff

Lint, all Go tests with the race detector, the document samples and the example configuration passed on Linux x86-64,
2026-12-28, over two runs. No radio was connected. The page did not change, so its browser tests were not run.

The new checks are in `tests/docs/current_test.go`. Removing an event and an operation from the documents made
them fail, as they should. No earlier test changed.

The first run failed in the document samples: the race detector found that `internal/discuss` handed out a pointer
to token counts that it still changed. `TestACopyDoesNotChangeWithTheAnswer` covers the fix, and the packages that
use it were run again.

### Not verified

- The `rtl_433` part of `task image:check` was not run, because no image was built.

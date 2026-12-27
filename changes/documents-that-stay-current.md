# Documents that stay current

## Fixed

- **Every document was compared with what is built.** Several still described an earlier state: which programs
  are in the container, what `aetherrf-rx` receives, how much the example schedule stores, and that no model
  can be connected.
- [Operate a station](../docs/workflows/OPERATE.md#let-others-in) leads to the Agents screen, and
  [Read messages](../docs/DECODERS.md#allow-it) shows how to make each login that its samples use.
- [Connecting clients](../docs/CLIENTS.md#2-enroll-the-client) lists the requests for managing logins, and
  [Configuration](../docs/CONFIGURATION.md#station) every environment variable.

## Changed

- `task image:check` also checks that the image has `rtl_433`.
- `task docs:samples` fails if a setting, environment variable, event, API operation, MCP tool or package is in
  no document. It cannot tell whether a sentence is still true.

## Handoff

The document samples, `tests/arch` and the linters passed on Linux x86-64. No radio was connected.

The new checks are in `tests/docs/current_test.go`. Removing an event and an operation from the documents made
them fail, as they should. No earlier test changed.

### Not verified

- The `rtl_433` part of `task image:check` was not run, because no image was built.

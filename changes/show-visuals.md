# Show the visual that fits a signal

## Added

- **[Visuals that an agent shows](../docs/VISUALS.md).** The local agent can put a map, a spectrum, a waterfall, a level over time,
  on and off, a timeline of messages or a recording above the chat. The station picks what fits the kind of signal and draws it from
  its own records, and you can use it: move, zoom, choose a time or a frequency, change the period, open the record.
- Connected agents get the tool `aetherrf_show_visual`, with a link that opens the visual on the station's page.
- `GET /v1/visuals` says which visuals fit a frequency or a record, how to read them, and why there is nothing to see.
- An answer of a discussion has `show`, and its sources have `shows`.

## Changed

- **Show in the visuals** also works for records of messages and of sound, and for levels over time.

## Upgrading

- Nothing to do.

## Handoff

What `task check` runs passed on Linux x86-64: lint with 0 issues, all tests with the race detector, and the example configuration.
The tests of the page passed: 109. No radio was connected, and the model was scripted.

- Scenario AE has its tests in `tests/scenario/ae_visuals_test.go` and `tests/ui/specs/visuals.spec.js`.
- Changed earlier tests: the official MCP client now counts 18 tools instead of 17, because there is one more. The list of screens
  that have to fit has three more.

### Not verified

- Whether a real model, such as qwen3.5:9b, chooses to show something at the right time, and the right thing.
- Any visual with data from a radio.

### Open edge cases

- The link of a connected agent has the address at which the agent reached the station. A person on another device needs their own.
- On and off reads up to 2,100 scans. With more in 7 days, it shows the newest.

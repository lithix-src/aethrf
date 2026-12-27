# Look things up

## Added

- **Look things up**: what a frequency is and what can be done there (`GET /v1/frequencies/{hz}`), how strong it was
  over time (`…/levels`), a spectrum in at most 200 points (`GET /v1/observations/{id}/spectrum/outline`), and the
  steps from the antenna to a record (`GET /v1/processing`). Agents get four more tools for it, 26 in all. See
  [Look things up](../docs/LOOKUP.md) and [how the station gets its results](../docs/PROCESSING.md).

## Handoff

[Part 2 of work package 11](../docs/plans/WP11.md#part-2-everything-a-model-can-look-up). Next is
[part 3](../docs/plans/WP11.md#part-3-a-connection-to-a-model), the connection to a self-hosted model.

On Linux x86-64, 2026-12-27: lint (0 issues), `go vet ./...`, all packages and all scenario tests with the race
detector, the document samples, `tests/arch`, the example configuration, and the page tests (60) passed. After
that run two lines changed for lint, `main` was merged, and only lint and the affected tests ran again. No radio was
connected.

### Changes to tests

The count of tools for one login went from 12 to 16. The reader of `api/mcp` in `internal/testkit` knows the new file.
The test that reading never uses the receiver also calls the four new tools.

### Not verified

- A real model, and real signals.
- A journal with a week of frequent scans. A history reads at most 25,000 scans, and says so when there are more.

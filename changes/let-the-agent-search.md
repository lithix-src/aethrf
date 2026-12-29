# Let the local agent search the internet

## Added

- The local agent can look up what a kind of signal is, on **Wikipedia** without a token and on **Brave Search** with one. It is
  off until an owner turns it on under **Settings**, **Models**. Each search is shown word for word, and what comes from the
  internet is marked apart from what the station measured. See
  [Let it search the internet](../docs/DISCUSS.md#let-it-search-the-internet).
- `GET` and `PUT /v1/admin/research`, `searches` and `outside` in discussions, the event `research.changed`, the settings
  `research.services` and `research.contact`, and the variable `AETHERRF_BRAVE_TOKEN`.

- After a search nothing starts by itself in that discussion: scans, players and live views wait for a click.

## Upgrading

- Nothing to do. For Brave, copy the new lines for it from `deploy/env.example` into your `.env`.
- The container image has the usual certificates for `https` now, so it is rebuilt with `task up`.

## Handoff

Checked on 2026-12-29 in a cloud container, without a radio: lint and `go vet` clean, all packages and scenarios with the race
detector, all document samples, all 168 page tests, and the example configuration.
`TestTogether_TwoStationsFromOneRun`, in code that this change does not touch, failed once while everything ran side by side, and passed
by itself. The number of searches for one answer stays 3 and is
no [limit to set](../docs/LIMITS.md), because each one leaves the station.

### Not verified

- The real Wikipedia and Brave Search. Their answers are made up in the tests, after their documents.
- The rebuilt image.
- How well a real model decides when to search.

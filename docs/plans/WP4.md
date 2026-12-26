# WP4 plan: the operator UI

Back to the [README](../../README.md). Builds on [WP2](WP2.md). Source: Erik's GUI delivery
objectives, reference PDF (screens 00 to 07) and tuning mockup of 2026-12-24. The written
words win over the pictures, and both win over the first specification.

## Outcome

Someone who knows nothing about radio opens one link, sees what the station observed while
they were away and where it was blind, and can run one safe follow-up scan. Someone who
does know radio can turn on full control of one-off scans.

## Scope

In: the web UI, serving it from the station's binary, signing in the owner, custom recipes,
the list of grants, and the switch for advanced controls.

Out: the receiver, simulation mode and `/diff` (WP3); connections *from* the station to
agent systems, stored interpretations, and approving an agent's proposed scan (WP5). The UI
says so where a user would look for them.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Framework? | None. Plain ES modules and CSS, embedded in the binary | One static binary, no build step, no dependency to keep patched |
| How does the UI get its data? | Only through the public API, with a bearer credential | It can do nothing that a client could not, and the authority matrix covers it |
| Where does the browser keep the credential? | Web storage of its own origin, not a cookie | Cookies are shared by every port of a host, so another local program would receive it. A strict content policy forbids foreign and inline script |
| How does the owner sign in? | `aetherrf sign-in` enrolls an owner credential over the socket and prints a link. The credential is in the fragment, which browsers do not send | Works offline, and nothing new can create an owner |
| Who switches advanced controls? | `ui.advanced_rf_controls` in the config, or an API change by someone who may manage the station. Latest change wins, like retention | It shows and hides. The station still decides who may override |
| May a custom recipe change under a standing duty? | No: `409` while a duty or a waiting job uses it | A tweak must never change a baseline silently |
| Live view? | Poll the station's state and draw each finished observation | A sweep takes seconds. Streaming would add a second truth. [WP6](WP6.md) later added a live view |

## API additions

`GET /v1/me`, `GET /v1/admin/grants`, `PUT` and `DELETE /v1/admin/profiles/{id}`,
`PUT /v1/admin/ui-settings`, `ui` in the configuration, `source` on a listed profile.

## Files

| Path | Purpose |
| --- | --- |
| `internal/ui` | Serves the embedded files with a strict content policy |
| `internal/ui/static/js/lib` | Station access, state, formats, estimates; no page elements |
| `internal/ui/static/js/parts` | Charts, timeline, authority strip, tuning drawer |
| `internal/ui/static/js/views` | One file per screen |
| `internal/journal/migrations/0003_recipes.sql` | Custom recipes |
| `tests/scenario/ui_*_test.go` | The API additions, and what is served |
| `tests/ui` | Browser tests, with a station that has a scripted receiver and a made-up past |

## Edge cases

1. The station stops answering: keep what was loaded, say how old it is, disable actions.
2. The credential is revoked while the page is open: back to the sign-in page.
3. A login with fewer rights: everything readable works, and each action it lacks is
   disabled and says why.
4. Fault, no data for a frequency, or removed spectrum: the line breaks. Never joined.
5. Two observations with other bins or gains: the warning, and no delta where bins differ.
6. The reply to "Run scan" is lost: the retry uses the same key.
7. "Stop" is pressed as the scan ends: say that it had already finished.
8. No agent connection, no clients, no duties, no observations: normal states with words.
9. A name or detail from a client holds markup: shown as text, never parsed.
10. A custom recipe takes the ID of one added to the config later: the config wins.

## Verification

```sh
task check
task ui:test
```

`tests/ui` proves the four acceptance criteria: reading never submits a job, advanced
controls are absent unless enabled, attribution and stopping, and working offline.

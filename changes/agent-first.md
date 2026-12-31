# The agent first, with what is detected beside it

## Added

- **Edit** on every panel of the first page: turn it into another kind, choose what it shows, move, size or remove it. See
  [Change it by hand](../docs/DASHBOARD.md#change-it-by-hand).
- What the local agent shows opens in its answer: a map, a spectrum, or the player for what you asked to hear or to see. You can close it, open
  it again, or have it larger on the page. If the model forgets, the station shows it for a question that asks to see something.
- **Fold away** makes the chat a bar at the bottom, and the panels get its room. Your browser remembers it.
- **Detected signals**, a page with everything that stood out in the newest looks, by strength or frequency and by kind. See
  [what arrives here](../docs/UI.md#see-what-arrives-here).
- The panel `band_context` takes a band, `from_hz` with `to_hz`, and `signals` is a screen in `GET /v1/page`.

## Changed

- The chat is the large block at the top of the first page. What is detected now is to its right, and the panels are below.
- The list of the strongest signals shows five, from all bands and no longer only from the band on the page.
- “What changed” and “What lives here” are one panel, which can be moved and removed like the others.

## Handoff

The linter, all tests with the race detector, the samples of the documents, the check of the configuration and the 267 page tests passed on Linux
x86-64. In the full run of the page tests one of them still looked for a player beside the chat. It was adapted and passed on its own. No radio
was connected. All of that ran before the choice of voices was merged into this. After it the linter, the samples, the contract tests, the
scenarios AH, BN, BO, BQ and BS and the 41 page tests about voices, Refresh, panels and screen sizes ran again and passed.

One of the new tests found that nothing could be changed on the usual page once it had four panels. That was fixed here.

Changed page tests, because the owner asked for another first page on 2026-12-31 (“the agent interaction should be the initial primary with
the various detections on the side”, visuals “in it's chat window”, and five signals with a link to the rest):

- `reach.spec.js` said that the chat is right of the panels, and a bar on narrow screens. It now says that the chat is large, that the signals
  are to its right, and that it folds away to a bar on every screen.
- `act.spec.js`, `visuals.spec.js`, `chat.spec.js`, `knows.spec.js` and `television.spec.js` looked for players and visuals beside the chat. They now look in the
  answer. The page also says that its panels are still there. On narrow screens the chat has its size without a tap.
- `usual.spec.js` counts four panels on the usual page, and calls the grip **Edit** and the button **Remove this panel**. Where the mouse drags, the
  chat is folded away, so that the panels are on the screen.
- `tests/scenario/bn_free_test.go` has a band for one of its eight panels. No earlier check became weaker.

New: `signals.spec.js`, and in `usual.spec.js` that every panel can be edited, also on an arranged page.

### Not verified

- A real phone, a browser other than Chromium, a real model, and any of it with a radio.

### Open edge cases

- The station shows a forgotten visual only for English questions that ask to see something and name a frequency, aircraft, ships or “this”.
- Detected signals has at most 100, the strongest. It says so when there are more.

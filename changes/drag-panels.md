# Drag panels, and a chat in reach

## Added

- [Drag a panel](../docs/DASHBOARD.md#change-it-by-hand) of the first page to move it, pull its edge to size it, and drag a new one from
  **Add a panel**. The others make room. It works with a mouse, a finger, the keyboard, and a menu on each panel. **Previous view** takes a
  step back.
- The layout `free` for agents and the API: up to eight panels, each with a `width` and a `height`. See [the
  layouts](../docs/DASHBOARD.md#the-panels).
- `GET /v1/page` and `aetherrf_describe_page` have `free_layout`, so that an agent knows how many panels fit.

## Changed

- The chat with the local agent is no longer below everything. On a computer it is at the top right, next to the panels, and stays in
  sight. On a phone or a tablet it is a bar at the bottom that opens with a tap.
- The local agent says that something opens on the page, and no longer above the chat.
- The selected frequency is below the chart that it was picked in, and no longer on the right.
- Dragging replaces the small copy of the page with its lists of layouts.

## Handoff

The linter, all tests with the race detector and the check of the configuration passed on Linux x86-64. Of the 240 tests of the page 239
passed in the last full run. The other one, the waterfall in `visuals.spec.js`, passed in both runs before and 6 times out of 6 afterwards.
It clicks a chart that may still be drawing. No radio was connected.
After that run one fault was fixed: a panel dropped with a finger that still moved made the browser swallow the next tap for about a second.
`usual.spec.js` repeats it, and failed before the fix. The 24 tests of `usual`, `dashboard` and `reach` ran again and passed, not the others.

Changed page tests, because the owner asked for another place of the chat on 2026-12-30 (“at the bottom of all these windows by default”)
and for dragging instead of lists:

- `act.spec.js`, `visuals.spec.js` and `chat.spec.js` said that the chat is below the visuals. They now say that it is beside them. In
  `chat.spec.js` the two narrow screens open the chat first, and then ask for the same fixed size as before.
- `usual.spec.js` used the lists for layouts. It now drags, sizes and adds, with a mouse, a made-up finger and keys. New: `reach.spec.js`.
- `dashboard.spec.js` finds the button **Situation board** by its whole name, because the handle of that panel has it in its name too.
- The sentence about the place of the chat in scenario AC changed. `tests/scenario/bn_free_test.go` is new, and no earlier check of the API
  changed.

### Not verified

- Dragging on a real phone or tablet, and with a browser other than Chromium.
- Anything of it with data from a radio.

### Open edge cases

- Where a browser cannot move an element without restarting it (`moveBefore`), programs that read the page aloud read the panels in the order
  in which they came, until it is loaded again.
- An empty place stays empty if no panel fits into it.

# Bring back earlier questions with the arrow keys

## Added

- In **Ask the local agent**, the up arrow brings back earlier questions and the down arrow goes forward again, as in a terminal. Enter
  asks again. See [Ask the local agent](../docs/DISCUSS.md#on-the-page).

## Handoff

All browser tests passed on Linux with Chromium, among them `tests/ui/specs/recall.spec.js`, which is new. No existing test was changed.
No radio was connected, and nothing here uses one.

### Not verified

- Firefox and Safari. A long line that the box breaks is measured there in another way, so the arrows may leave it one line early.
- A phone's keyboard has no arrow keys, so there is no way to do this there.

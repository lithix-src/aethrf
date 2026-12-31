# Refresh by asking

## Added

- “Refresh”, “refresh the signals here” and “look again at everything” in the chat look again at everything that arrives here, as the button **Refresh**
  does. Without **Let it start scans itself** the answer has a button for it. “Stop” ends it, if nothing plays or runs live. See
  [Refresh in the chat](../docs/REFRESH.md#in-the-chat).
- Programs get it as the action `refresh` of an answer, and [carry it out themselves](../docs/START_FROM_A_SERVICE.md#5-let-the-local-agent-find-out-what-to-start).
  The list of outputs has revision 15.

## Handoff

- No migration and no new setting. The station answers such a request itself, so it also works while the model is slow. Other words reach the model, which has
  the same action.
- Scenario BS has it in `tests/scenario/bs_chat_test.go`, and the page in `tests/ui/specs/refresh.spec.js`.
- “Refresh the page” or a single kind, such as “refresh the planes”, is left to the model.

### Not verified

- With a real model, a radio or a browser other than Chromium.

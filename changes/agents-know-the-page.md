# Agents that know the page

## Added

- The local agent opens a station by its name, by its frequency or by the number on a television: “connect us to KQED”, “watch 9.1”,
  “next station”. The names are those of the [list of channels](../docs/CHANNELS.md). If several fit or none, it says which there are and opens nothing.
  See [Talk about what is on the page](../docs/ON_THE_PAGE.md).
- “Louder”, “mute”, “pause”, “full screen” and “record this” change what plays on the page, at once and without the model.
- “Show me the waterfall of 98.5 for the last 6 hours” opens that visual from the records.
- “What am I looking at?” and “what is playing?” have an answer. The page sends names and IDs with a question, and the station keeps none of them.
- The model knows the name that you gave the agent, and says it when you ask who it is.
- `GET /v1/page` and the tool `aetherrf_describe_page` say what the page can show and do, and what is arranged and live now.

## Changed

- `answer` in `/v1/outputs` has a new revision: an action can be `control`, and `listen` can have `name` and `program`.

## Fixed

- “Mute” no longer ends the session, and “stop recording” no longer does nothing.

## Handoff

Checked on 2026-12-30 in a cloud container, without a radio: lint, all packages and scenarios with the race detector, the document
samples, the example configuration and all 214 page tests in Chromium. The model, the radio and the sound were scripted or made up.
`TestTogether_TheRadioMovesForASecondChannel` failed once as too slow while everything else ran beside it, and passed when it ran alone.
After the new look and hands free speech were merged in, the packages, the scenarios and the page tests that this touches passed again.

### Not verified

- A real model, a radio, a phone, and a browser other than Chromium.
- Names that real stations send. Those in the tests are made up.

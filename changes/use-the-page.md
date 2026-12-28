# The local agent plays, goes live and stops when asked

## Added

- **Say “play 90.3” to the local agent, and the player opens above the chat and plays.** Also “let me hear that station”, “play the
  last recording”, “record 90.3”, “show me the planes live”, “go live”, “stop” and “open the settings”. The box **Let it start
  scans itself** decides whether it starts at once or waits for your click. See
  [Play, watch, stop, open](../docs/DISCUSS.md#play-watch-stop-open).
- **Ask “what can you do?”** With every question the model gets a list of what this station can do now, made by the station: what it
  can play and read, what is missing, what your login may do, and what only you can do.
- `act` in a question over the API, and `action` in its answer, for programs with a page of their own.
- The player says when a browser wants a click before it plays sound.

## Fixed

- The local agent said that it could not play a station because it is “receive-only”. Never transmitting is no longer mixed up with not playing.

## Upgrading

- Nothing to do. Without `act`, answers over the API have no `action`.

## Handoff

- **Tests**, after merging main with the live look and the list of outputs. `golangci-lint run`: 0 issues. All Go tests pass with
  the race detector, with `tests/scenario` in two halves because of Go's limit of 10 minutes, and all 128 page tests.
  New: scenario BB, `wish_test.go` and `able_test.go` in `internal/discuss`, and `tests/ui/specs/act.spec.js`. No check of an earlier test was changed.
- **No radio was used.** The stations and the traffic in the tests are made up, and so is the model in them.
- **Real model.** qwen3.5:9b in Ollama, without a graphics card, with a simulated station, one try per wording, before that merge:

  | Question | Before | Now |
  | --- | --- | --- |
  | “play 90.3”, “play 100.3” | Never played: 873 s before the visuals, 1195 s with them, to describe the station | Plays, 80 s and 82 s |
  | “show me the planes live” | not tried | The live map opens, 82 s |
  | “stop” | not tried | Stops, 98 s |
  | “play the police radio on 460.5 MHz” | not tried | Refused, with the right reason, 108 s |
  | “let me hear 100.3”, box not ticked | not tried | A button, 110 s |

  The times are for the text. The player opens before the model answers.
- **Moved.** The bar, the sound card and the messages of a live session went from `views/live.js` to `parts/onair.js`, so that the
  chat and the live page show the same ones. `parts/players.js` has one table of players by name, for others to add to.
- **Open.** Wordings are recognized in English only; for others the model has the tool `do_on_page`. Not tried: the browser of a
  phone, and sound from a radio started this way.

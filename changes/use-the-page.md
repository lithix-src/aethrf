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

TODO

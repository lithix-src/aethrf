# Television that goes on, also beside stronger channels

## Added

- The page, the API (`too_slow`) and agents say while someone watches that the computer cannot keep up, and that a recording has nothing yet
  (`recording_empty`). [What helps](../docs/TELEVISION.md#is-the-computer-fast-enough)
- `task image:speed` measures without a radio how fast the computer reads television.

## Changed

- Television takes 12 million samples a second instead of 8, so that a channel can be read [between two that are up to 20 dB
  stronger](../docs/plans/WP15.md#beside-stronger-channels). USB carries 24 MB a second then. Listening and everything else stay at 8 million.
- Reading a channel uses several processors. On a slow server (2.1 GHz, four cores) a second of television took 1.1 s, which loses
  samples, and now takes 0.5 s, or 0.75 s if the signal is weak.
- **Live** offers the television channels that arrived in all scans of the last two weeks, first those that were read before. It used to
  offer only those in the newest scan.
- `task check` and `task code:race` run the tests of the radio, of television and of pictures by themselves, those of the radio in two parts. With
  everything else beside them they reached the 10 minutes that Go gives a package.

## Fixed

- **The live picture stopped after a few seconds.** Reading fell behind, lost samples, looked for the station again and fell further
  behind. A moment of delay now costs one gap of about 2 seconds at most.
- **Find a channel and watch it** could choose a single line that is no television station.
- About 1 in 25 times a station was found and then never read, for as long as someone watched: “arrives, but not well enough”, without a
  reason in the signal. It depended only on the moment at which someone pressed **Watch**. Stopping and starting again helped.
- After a station went away and came back, it could be lost once or twice more before it stayed.
- The [numbers behind a television record](../docs/PROCESSING.md#watch-television) named the filter for listening, 6 MHz. It is 7 MHz.

## Handoff

- Prompted by a real HackRF One on 2026-12-28: a channel came with picture and sound, a few seconds at a time, and the recording stayed
  empty. The record had 6577 losses of samples in 3 minutes. The change itself was only tried with made-up channels.
- `task check` and the browser tests passed, and the whole image was built. `aetherrf speed` and the test of `aetherrf-rx` ran in it.
- `TestAfterAJump`, `TestAfterAnyPause` and `TestEveryStartIsRead` in `internal/atsc`, and `TestBG…` in `tests/scenario` hold the promise.
- Open: whether the picture is steady on that computer, channels between stronger ones on the air, ARM64 and Safari.
- Learning the echoes in a goroutine of its own was tried and was slower.

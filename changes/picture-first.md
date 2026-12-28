# The picture before the signal

## Added

- **Find a channel and watch it**: one click on **Find**, Television, scans the band and shows the strongest channel. A live view of a
  television band has buttons for the channels in it.
- `no_picture` in `television`, in records, live `status` lines and `aetherrf_read_observations`: why no program is shown. [What each
  reason means](../docs/TELEVISION.md#why-there-is-no-picture). The [list of outputs](../docs/OUTPUTS.md) has a new revision for it.

## Changed

- **Watch** and **Look live** show the place of the picture first and large, from the first moment. While it is empty it says why, and
  what may help: no station, one that is too weak, one that is encrypted, or nothing sent from space right now. The spectrum is folded
  up below it.
- Buttons that show only how strong signals are do not say “watch” any more. They are called **See the signal live**, and **Scan it
  regularly**. On **Live**, they come after listening, television and pictures.
- The [text for the agent of Mycelis](../docs/workflows/SERVICE_BRIEF.md) names station text, video and pictures, and says to show what a
  signal carries before its spectrum.

## Fixed

- A link to pictures from space or to television, on a station without a radio for them, said that the frequency was wrong. It says
  what it takes.

## Handoff

Scenario BD in `tests/scenario/bd_picture_first_test.go` and `tests/ui/specs/picturefirst.spec.js`. On Linux x86-64, 2026-12-28, with no
radio connected: lint has no findings, all Go tests and all scenarios pass with the race detector, and so do all samples in the documents
and all 156 browser tests. No earlier test was changed. The container image was built whole.

### Not verified

- Television and pictures with a radio. So nobody has seen yet how often a real station that is too weak is told apart from none.

### Open edge cases

- A steady tone of something else at the place of the pilot looks like a station that cannot be read.
- `no_picture` stays `not_yet` for a channel whose open programs have only sound.

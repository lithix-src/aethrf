# Quick for years

## Changed

- Reading television takes less than half of the time on a PC with AVX2 and FMA, which is nearly every one since 2013. So two channels at once
  leave more room for the pictures and other work. Measure yours with `task image:speed`.
- The page travels packed: 210 kB instead of 530 kB for its code and style, which a phone away from home notices.

## Fixed

- The page became slower with every day of records. With a year of them its start took 25 seconds, and an open page kept a
  processor busy. Now it takes less than a tenth of a second. [What was measured](../docs/plans/SPEED.md).

## Handoff

After the last merge of `main`, the linter and all Go tests with the race detector passed on Linux x86-64 (`task code:race`: 451 scenario tests, 56 of
the radio, 11 of television). Of the 180 page tests 179 passed in the full run. One found the port that it had chosen taken by a test beside it, and passed
when it ran again. The container image was built before that merge, which did not change how it is built: `speed` ran in it, and a simulated station started
from it. No radio was connected. No earlier test changed. New are `internal/journal/plans_test.go`, which fails for 12 kinds of questions with the program
from before, `internal/vector`, `internal/atsc/correct_test.go` and `internal/ui/ui_test.go`.

### Not verified

- Anything with a radio, and how much faster television is on the owner's computer.
- The year of records was made up from the example configuration.

### Open edge cases

- A list of records of one type of signal, without a period, still reads the whole journal if there is none of it: 2.7 s after a year.
- Processors without AVX2 and FMA, such as a Raspberry Pi, run the same loops in plain Go and gain little.

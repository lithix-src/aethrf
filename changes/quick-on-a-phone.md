# Quick on a phone

## Added

- Answers of the API from 1 kB on are packed with gzip for whoever asks for that. Nothing changes for others. See
  [Over a slow connection](../docs/CLIENTS.md#8-over-a-slow-connection).

## Changed

- **The page opens faster on a phone.** Over a slow connection every later visit takes 2.0 s instead of 5.2 s, the first one 3.4 s
  instead of 6.3 s, and something is on the screen after 0.5 s instead of 2.5 s. This was measured with a slowed browser. See
  [the plan](../docs/plans/QUICK_ON_A_PHONE.md).
- The browser keeps the files of the page. An updated station still shows at once, and a page that was open meanwhile loads itself
  anew when it needs a file that is gone.
- While no radio works, a page on a phone asks the station every 3 seconds instead of every second.

## Handoff

On Linux x86-64, with the draggable panels: the linter found nothing. All tests passed with the race detector, the dashboard's again after
the panels' last change. 245 of 246 browser tests passed. The other one, “a finger drags a panel by its grip”, passes most of the
time: it failed in 1 of 24 runs without this change too, because a tap right after a panel was dropped is sometimes lost.
New are `tests/ui/specs/quick.spec.js`, `tests/scenario/packed_test.go` and four tests in `internal/ui`. No earlier test changed. No
radio was connected.

### Not verified

- A real phone, Tailscale and Safari. The browser was Chromium, with the size and touch of a phone, a processor 4 times slower and
  HTTP/2 in front of the station.
- Browsers may keep nothing from the direct port, because they do not know its certificate.

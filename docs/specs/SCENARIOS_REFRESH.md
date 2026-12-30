# Acceptance scenario of the refresh

Continues [the scenarios](SCENARIOS.md). What is built is explained in [Refresh](../REFRESH.md), and the tests are `tests/scenario/bs_*_test.go`.

## BS. One refresh for everything

**Given** a station with a radio, somewhere, and people and agents who want to know what arrives there now.
**When** someone presses Refresh, nobody does anything for a while, or the station is moved.
**Then**
- one request looks at every kind that a radio of the station can receive, one step after another, with the usual recipes and permissions;
- the station does the same by itself for what is old, if no one needs the radio, until an owner turns it off. A restart, or a scan that someone
  else made, needs no special case;
- whoever wants to watch, listen or scan gets the radio at once. The step gives way, says so, keeps nothing and is done again;
- a second request joins the first, and a stop, an emergency stop or the end of a permission ends the whole round;
- a grant pays for each step, and nobody uses a recipe that is not theirs;
- a broadcast that was in neither of the two looks before is new. Aircraft, ships, sensors or signals that are clearly more than usual are busier, with
  both numbers. After the first looks nothing is news, and old looks bring none;
- it is said when somebody last looked at each kind. Nobody looked is not “nothing there”, and a kind that no radio can receive is named;
- what is busier is a number. It never gives sound, content, a cause or a sender;
- once someone says that the station moved, only what was received since then arrives here. No place is stored or told;
- reading any of it never uses the receiver.

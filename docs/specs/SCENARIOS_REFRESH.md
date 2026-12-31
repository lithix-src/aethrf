# Acceptance scenarios of what arrives here

Continues [the scenarios](SCENARIOS.md). What is built is explained in [Channels](../CHANNELS.md) and [Refresh](../REFRESH.md). The tests are
`tests/scenario/bp_*_test.go`, `bs_*_test.go` and `cd_*_test.go`.

## BP. A short list of channels that stays current

**Given** a station with a radio, which may move, get another antenna, or stay where it is.
**When** someone wants to watch or listen, and looks at the channels that the page, the API or an agent offers.
**Then**
- only channels that arrive here or that someone keeps are offered, a few of them, the most useful first, and any other one can still be entered;
- a new one appears with the next scan. One that a single scan missed stays, and says so. One that three in a row missed goes;
- after another antenna was named, only what arrived since counts;
- the list says when the station last looked and whether it does so regularly. Nobody looked is not “nothing there”;
- a line in a television channel is no station, and a coarse look at everything takes nothing away;
- a channel that is on the air and could not be read is named apart, and not offered for some hours;
- a kept channel stays with its name, also when it does not arrive, and says that it does not. Only owners and logins with `manage` keep one;
- the page, the API and agents have the same list. Reading it never uses the receiver, and renewing it never interrupts what someone watches.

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
- asked in the chat, the local agent has the page start it with the login of who asks, or offers a button if it may not start things by itself. “Stop” ends it
  again. A question about what is new starts nothing;
- reading any of it never uses the receiver.

## CD. Any channel by hand, and who detected it

**Given** a station with a radio, and a phone that takes part as another source.
**When** someone types what they want to watch or hear, or reads who found what in the list.
**Then**
- a channel, a frequency with or without a unit, what a television shows and the name of a station in the list are understood, also if no list has it;
- the answer says what to play it with, and can be used as it is. It does not claim that something is on the air there;
- what can never be played says why, and what no radio of the station can play now says that. Typing changes nothing about what is allowed;
- what is unclear is not guessed, and asking never uses the receiver;
- each channel says who looked for it: the station and every source, with found, nothing and nobody looked apart, and whether a person said so;
- a channel that only another source found is in the list, and never called one that arrives at the station. It goes when that source says otherwise or leaves;
- only radios of the station are named as what plays it. Counts of cell towers, networks and devices are no channels, and no place is in the list.

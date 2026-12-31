# Acceptance scenarios: root and devices

These belong to the [scenarios](SCENARIOS.md), whose rules hold here too. The [plan](../plans/WP24.md) says why, and [Administer from away](../ROOT.md) how to use it.

## BY. Root has to be unlocked

**Given** an owner who set root up at the station, their phone, and somebody who has a copy of its login.
**When** they administer from away, lose the phone, or try to guess.
**Then**
- until somebody at the station sets it up, nothing changes, and no login over the network can begin with it;
- with root on, an owner's login does everyday work, and all that is for owners only answers `root_needed`;
- a fingerprint, face or screen lock unlocks it for 15 minutes, and a signature that somebody saw works neither again nor for another login;
- a passkey works only at the address it was made for, and only if the person was checked;
- each of ten recovery codes works once, also after a restart. A restart ends every session and leaves root on;
- wrong attempts wait longer and longer, and never keep out who has a key;
- the emergency stop needs no root, and ending it does;
- a login with fewer rights gets root with a key of its own. Brokers, agents and MCP never do;
- ending a login ends its keys and sessions at once. Without any key left, root stays on;
- the station's own computer is always root, opens a page for 12 hours, and turns root off when everything is lost;
- each unlock, change and row of wrong attempts is an event, which who only reads does not see. No code or token is in the journal or in the log.

## CB. One list of devices

**Given** an owner with a phone, a browser and a receiver in the garden, each with a login of its own.
**When** they look at the list, ask a device to report less, or lose one.
**Then**
- every device is there once, with what it may do, when it was used and reported last, its keys for root, and what it said about itself;
- agent systems and programs that only read are not in it, and nobody without `audit` sees it;
- the station can ask for a slower pace, for a pause, and for senses to stay off. It cannot turn one on, and has no way to say so;
- a device learns this with its next check, also after a restart, and until then nobody claims that it knows;
- what it says has no name, number or model of a device in it, and none is taken;
- one press ends a lost device: its login, key, root, reports and what was asked of it, and no other one.

## CC. A phone that is asked

**Given** an owner with a phone whose person turned on what it offers, and root that is on.
**When** the owner asks it to look again, asks its person something, or lost it.
**Then**
- it does only what its person turned on there, and only an owner can ask;
- a look needs no tap if the person and root both allowed that, and otherwise one. Either takes it back at once, and what is open then ends;
- a phone that waits gets a request at once, and any other one with its next check, also after a restart of the station;
- a look that it just made is the answer, and a phone that did not answer within an hour is never “nothing found”;
- only root looks for a phone, only one that is trusted and can be found, and the phone gets told. The search waits a day for it, and ends 30 minutes after the first place;
- the local agent asks a phone only while it answers an owner. It waits a moment for one that listens, for no other, and never learns where it is;
- before its battery is empty the phone says once where it is, and cannot read it back;
- the exact place is with root alone, for at most a day: in no report, event, log, journal or answer to anyone else. It goes with the search, the trust, the login and root.

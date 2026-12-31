# Acceptance scenarios: root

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

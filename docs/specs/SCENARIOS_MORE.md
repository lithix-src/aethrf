# Acceptance scenarios, continued

The second part of the [scenarios](SCENARIOS.md), with the same rules. The table there says what is proven. Back to the
[README](../../README.md).

## AG. A service asks the local agent

**Given** a service such as Mycelis with a login of its own, and a model that the owner connected.
**When** it asks, waits, loses a reply and asks again, or lets the model scan.
**Then**
- it gets all that a person gets on the page, and waiting for an answer takes few requests;
- the same request with the same key asks once and scans once, also after a restart;
- each refusal says whether trying again helps;
- it never gets more than its login allows, whether it runs agents or not, and no scan starts that it did not allow.

## AH. Visuals that an agent shows

**Given** a person who asks an agent, or the station's own model, about a signal.
**When** the agent names a frequency or a record, with or without a visual.
**Then**
- the station picks the visual that fits the kind of signal: a map only for what says where it is, and others for analog
  broadcasts, for messages and for bursts;
- every value in it comes from the station's records. The agent adds none, and cannot name a record that is not there;
- one that does not fit is refused with the reason and with what fits, and one without data says why it is empty;
- the person can use it, and it leads to the records behind it;
- choosing, opening and using one never starts the receiver, and made-up data says so;
- no code of a remote is in it;
- the page shows it above the chat, once, and the person can go back; a connected agent gets a link to it.

## AI. Several radios

**Given** a station whose first radio works, and an owner who plugs in another one.
**When** they register it, and people, agents and duties ask for observations.
**Then**
- both radios work at the same time, and each does one thing at a time;
- a scan goes to the radio that was named, or to the first free one that can do it, and a duty stays with one radio;
- whoever waits for a busy radio holds up nobody who can use another one;
- each record, job, fault and stretch of the timeline says which radio it is about;
- a radio that fails or is unplugged changes nothing for the others, and its fault is not hidden behind them;
- each radio has an antenna of its own, and a change of one casts no doubt on what the others received;
- the emergency stop stops all of them, and ending a permission stops only its own work;
- an ID never passes to another radio, and records stay when a radio is removed;
- looking for radios opens none of them, and nothing registers itself;
- a station with one radio, its records and its clients go on as before.

## AJ. An RTL-SDR beside a HackRF

**Given** a station with a HackRF, and an RTL-SDR that an owner added.
**When** people, agents and duties ask for observations.
**Then**
- the RTL-SDR gets only what it can receive, and nothing waits for it that it can never do;
- everything that names it but lies outside of its range is refused, with the reason, before anything runs;
- its record says that it was an RTL-SDR, and which gain it had, and never shows a setting that such a radio does not have;
- its levels are never called unusual by comparing them with those of a HackRF;
- a radio is opened only if its whole serial fits, and one of two with the same serial is never guessed;
- a part of a spectrum that it did not receive is a hole, and not silence.

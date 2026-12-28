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

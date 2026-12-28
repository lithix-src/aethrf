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

## AK. What an FM station says about itself

**Given** someone who listens to an FM station, once or live, or an agent that does.
**When** the station sends its name, its kind of program and what is playing.
**Then**
- the page, the API and agents show it while it plays, and the record keeps it with the times;
- a station that sends none, and one that nobody listened to for text, are two different answers;
- the call sign says that it is worked out, and what was not received is absent. Nothing is guessed or repaired;
- it is text of a stranger: plain, bounded, marked as data for a model, and never a link;
- only FM radio is read, by listening as before, and what a cancelled session heard does not stay;
- reading it later never uses the receiver.

# Acceptance scenarios, continued

The second part of the [scenarios](SCENARIOS.md), with the same rules. The table there says what is proven. Back to the
[README](../../README.md).

## AE. A look that comes judged

**Given** a scan or live look of anything from one band to the whole spectrum, and a small model that has to explain it.
**When** it reads the snapshot.
**Then**
- the station has measured, judged and ranked the signals, and says for each what speaks for it and against it;
- an empty result names its range, and never becomes “no signals”;
- lines of the receiver are counted and left out, and false signals are doubted with the reason;
- a single scan never says that something comes and goes, and earlier scans made alike are counted;
- a general look leads to at most five places, unnamed signals first, and hides nothing that was found;
- each kind of signal has what to check first, what it is confused with, and which limits are only our judgement;
- it is short enough for a small model, and reading it never uses the receiver.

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

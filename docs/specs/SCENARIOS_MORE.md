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

## AI. What is on the air now

**Given** a person who asks the local agent about the present, with the receiver free, in use or gone.
**When** the page asks the station to look first, which it does unless the owner or the person turned that off.
**Then**
- if a live view runs that they may see, the answer comes from what it shows now, and nothing is started;
- otherwise the station makes the scan that fits the question. After a scan of everything it listens shortly for aircraft, ships
  and sensors, or, asked for the strongest, looks closer at up to two places;
- what it could not listen for is said, and none heard is never none there;
- the visual that fits the new record appears above the chat, without the model asking for it;
- the model gets the looks measured, judged and ranked, with how many earlier scans had each signal;
- the answer says whether it comes from the live view, a new scan or older records, and when that was. That does not
  depend on the model;
- if the station cannot look, it says why, and does not pass off old records as new;
- without permission to scan it proposes the look, and a click starts it;
- a question about the past or about how something works uses the receiver for nothing;
- a program that does not ask for a look gets none, and the switch of the page allows nothing by itself.

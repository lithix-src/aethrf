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
- otherwise the station makes the scan that fits the question. After a scan of everything it looks closer at up to two places
  that have no name or can be read, all within the 3 scans of a question;
- the visual that fits the new record appears above the chat, without the model asking for it;
- the model gets the looks measured, judged and ranked, with how many earlier scans had each signal;
- the answer says whether it comes from the live view, a new scan or older records, and when that was. That does not
  depend on the model;
- if the station cannot look, it says why, and does not pass off old records as new;
- without permission to scan it proposes the look, and a click starts it;
- a question about the past or about how something works uses the receiver for nothing;
- a program that does not ask for a look gets none, and the switch of the page allows nothing by itself.

## BB. The local agent uses the page

**Given** a person who asks the local agent on the page to play, watch, stop or open something, in everyday words.
**When** they say “play 90.3”, “let me hear that station”, “play the last recording”, “show me the planes live” or “stop”.
**Then**
- the player that fits opens above the chat and starts, without waiting for the model, and the model says what was opened;
- what uses the receiver starts by itself only if the person allowed it for this question. Otherwise a button waits for them;
- it runs with the login of the person, who can stop it, and it ends when they leave. The model gets no new right;
- a frequency that cannot be played opens nothing, and the reason comes from the band table;
- without the program, the permission or a free station it says which of them is missing, and opens nothing;
- if the browser wants a click before it plays sound, a button says so;
- the model gets a list of what this station can and cannot do now, made from its own tables, receiver and the person's login;
- “never transmits” is never given as a reason for not playing;
- schedules, settings, logins, data retention and the emergency stop stay with the person: the agent can only lead there;
- a program that does not ask for actions gets none.

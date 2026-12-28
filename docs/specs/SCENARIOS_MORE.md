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

## AH. What is on the air now

**Given** a person who asks the local agent about the present, with the receiver free, in use or gone.
**When** the page asks the station to look first, which it does unless the owner or the person turned that off.
**Then**
- if a live view runs that they may see, the answer comes from what it shows now, and nothing is started;
- otherwise the station makes the scan that fits the question. After a scan of everything it looks closer at up to two places
  that have no name or can be read, all within the 3 scans of a question;
- the model gets the looks measured, judged and ranked, with how many earlier scans had each signal;
- the answer says whether it comes from the live view, a new scan or older records, and when that was. That does not
  depend on the model;
- if the station cannot look, it says why, and does not pass off old records as new;
- without permission to scan it proposes the look, and a click starts it;
- a question about the past or about how something works uses the receiver for nothing;
- a program that does not ask for a look gets none, and the switch of the page allows nothing by itself.

# Acceptance scenarios: where people are

These belong to the [scenarios](SCENARIOS.md), whose rules hold here too. The [plan](../plans/WP22.md) says why.

## BR. Where we are

**Given** a person with the map open, a model of their own, and other logins that only read.
**When** they share where they are, once or while the page is open, ask about it, and take it back.
**Then**
- the map shows us with how exact and how old that is, and what is around with its distance and direction;
- nothing is shared before a person presses a button, and the browser rounds as they chose before anything is sent;
- “where are we?” and “which way to …?” are answered from the station's own map, without the internet, and an agent gets no coordinates;
- it takes the scope `locate`, which no level has. No agent and no broker can say where we are. Who may not know learns nothing, not even
  whether it is known, except that `audit` shows who shared it and when;
- a model that may be on the internet does not get it. After it was read, that discussion searches nothing outside, uses no tool of the owner's, and nothing of it is
  kept with a record;
- the place is in no event, log, record or journal. Only the last one is kept, for at most 24 hours, and forgetting removes it at once;
- “nobody shared it” is not “somewhere else”, and a direction that nobody can know is left out;
- nothing of this uses the receiver.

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

## BT. Other people's phones

**Given** an owner who wants to know where someone is, and that person with a phone of their own.
**When** the owner adds them, makes a link and sends it from their own phone, and the person agrees, says no, or stops.
**Then**
- adding someone finds nobody. Only the person can say where they are, after a page told them who asks, for how long and who sees it;
- the link opens that page and nothing else of the station, for the first phone that agrees and no other one;
- a wrong, used, stale or ended link all get the same answer;
- the page says that it is on while it is, and **Stop** forgets the place at once. So does the end of the time, and an owner who ends the link;
- the port for links answers only while a link is in use, and is apart from the page and the API;
- only owners add people, see numbers and make links. Who has `locate` sees who shares, and the local agent says how far away they are;
- names, numbers, links and places are in no event, log, record or journal, and the station keeps no address book;
- the station sends no message, and says so.

## BU. Did the station come along?

**Given** a person who shares where they are, and who is now more than 10 km from where the station was.
**When** they share again, answer the question, or travel on.
**Then**
- the map asks whether the station came along, and nothing looks anew without a yes;
- a yes empties the lists of what arrives, and the station looks at everything. A no changes nothing, and is not asked again at that place;
- while someone keeps sharing, it waits until they have been at one place for 10 minutes;
- only those who may say that the station moved are asked;
- where the station was is on that device only, to about 10 km, until the place is forgotten. The station gets and keeps no more than before.

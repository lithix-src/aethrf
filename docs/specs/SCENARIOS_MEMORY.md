# Acceptance scenarios: memory

These belong to the [scenarios](SCENARIOS.md), whose rules hold here too. The [plan](../plans/WP25.md) says why, and [Memory](../MEMORY.md) how to use it.
The tests are `tests/scenario/cf_*_test.go`.

## CF. The local agent remembers

**Given** a person who talks with the local agent for days, and a station that restarts or loses power meanwhile.
**When** they ask it to remember something, ask about it in another discussion, or ask what happened lately.
**Then**
- what they asked it to remember is there in every new discussion, also after a power cut, in their own words;
- only the person writes it. Nothing that the model says, or that came from the internet, a tool or a radio, becomes a note;
- “forget …” deletes the one note that fits. If several fit or none does, nothing is deleted and the answer says so. A deleted note reaches no model again;
- lately names outages, faults, who was heard and what was changed, from the records alone, each with its time. Nobody looked is not nobody heard;
- an earlier discussion can be asked about. What was answered there comes as something said, never as a source;
- a discussion that knows where we are is not repeated, and neither is an answer with something from outside the station;
- each login has its own memory, and owners share one. Revoking a login deletes its notes;
- the person sees all of it, and can correct and delete it. A position or a code is refused;
- notes do not leave with a search, start nothing, and are in no event and no log;
- a question without `memory` is answered as before.

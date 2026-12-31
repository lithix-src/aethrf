# Remember

## Added

- **What the local agent remembers**: say “remember that the antenna is on the balcony”, and it is there in every new discussion, also after
  a restart or a power cut. “Forget …” deletes it, and **What Maxwell remembers** in the chat shows, corrects and deletes all of it. See
  [What the local agent remembers](../docs/MEMORY.md).
- With each question on the page the model also gets what happened in the last 7 days, from the station's records: outages, faults, who was
  heard, warnings and changes. And it gets your last questions, with the answers if you ask about them.
- `GET /v1/lately`, `/v1/memory` and `/v1/memory/notes`, and `memory` in a question and its answer. A program that leaves it out gets answers as before.

## Upgrading

- The journal gets a new format at the first start. An older version cannot open it afterwards.

## Handoff

HANDOFF_PLACE

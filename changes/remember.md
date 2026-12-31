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

- Scenario CF, `tests/scenario/cf_*_test.go`: a restart and a loss of power, notes of several logins, limits, and what never gets in.
- Race suite on top of main at PR 106: every package passed, with all 581 scenario tests. Lint: 0 issues.
- Browser tests: 308 of 310 passed in the full run. `tools.spec.js` failed because the scripted model of the page's tests took an earlier
  question for the new one. That stand-in now reads only what was asked, and the test itself is unchanged. `radios.spec.js:35` got one `404`,
  probably because another test took its port first, and passed 4 of 4 times alone.
- Existing tests only got additions, for the new operations, documents and queries: `tests/contract/authority_test.go`,
  `tests/docs/outputs_test.go`, `tests/docs/samples_test.go` and `internal/journal/plans_test.go`.
- Speed, with 400,000 events, 500 discussions of 60 kB and 50 notes: 3 to 4 ms to read all of it. Measured once on a computer in the cloud.
- Real model: Qwen3.5 9B in Ollama without a graphics card, a simulated station, 2 notes, and a restart. Three questions, once each: where the
  antenna is, whether anything happened lately, and what was asked earlier. All three answers had it right from memory. In the first and the
  last it wrongly called the note made up like the simulated signals. Both sentences that led to it are corrected, and only the first of them
  was tried again. For the trial a reply had at most 500 tokens, because it thought for more than 2,000 about the first question. Each answer
  took 10 to 13 minutes there, and about 26,000 tokens in two rounds.
- Not tried: a real radio, a phone, and a real model on a graphics card.
- Open: the migration is `0024`. If another change with that number is merged first, this one takes the next free number.

# Ask the local agent

## Added

- **Ask your own model on the first page** what was recorded, what a frequency is for, or how a reading came about. Each
  answer leads to its sources, marks figures that are in none of them, and says how many tokens it took and how full the
  model's context is. It only reads. A scan that it proposes starts when you press the button. See
  [Ask the local agent](../docs/DISCUSS.md).
- Without a model the first page has one line on how to add one, and is otherwise as before.
- Discussions over the API, and a scope `discuss` for logins that may ask. It is in no permission level.
- `retention.discussions`, 30 days if you do not set it.

## Changed

- **Plain** or **Technical** is now one choice for highlights and for answers.

## Upgrading

- The journal gets a new format at the first start. Run `task station:backup` first. An older version cannot open it
  afterwards.

## Handoff

This is part 4a of [work package 11](../docs/plans/WP11.md#part-4-the-local-agent). Next: Ollama on Windows as the
default address, the checkbox that lets the local agent scan, research outside of the station, and asking from a record.

On Linux x86-64, 2026-12-27: lint (0 issues), `go vet ./...`, all packages and all scenario tests with the race
detector, the document samples, `tests/arch`, the example configuration and all 80 page tests passed. No earlier test was
weakened: the authority test has rows for the new scope, and the page test for owner-only retention expects a sixth
list, for discussions. No radio was connected.

### With a real model

Ollama 0.40.26 with Qwen3 0.6B on Linux without a graphics card, station in simulation, two trials. The answer took about
a minute, with about 3,800 tokens in and 350 out. It named a signal of its source with the right level, and called a
Wi-Fi signal the strongest FM station. So the way there works, and such a small model is not good enough.

### Not verified

- A larger model, and whether its answers help. Ollama on Windows from a container, LM Studio and vLLM.
- Whether 28,000 characters of lookups suit a context of 16,384 tokens with every model. Small models fill it sooner.

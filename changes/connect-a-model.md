# Connect a model of your own

## Added

- **Connect a model that you run yourself**, with Ollama, LM Studio, vLLM or another server with the same API, and test
  it under Settings, Models. The test finds the first problem and says what to do. The station needs no model, and it
  sends this one nothing but the test yet. See [Connect a model](../docs/MODELS.md).

## Handoff

[Part 3 of work package 11](../docs/plans/WP11.md#part-3-a-connection-to-a-model). Next is
[part 4](../docs/plans/WP11.md#part-4-the-local-agent), the discussion on the page.

On Linux x86-64, 2026-12-27: lint (0 issues), `go vet ./...`, all packages and all scenario tests with the race
detector, the document samples, `tests/arch` and the example configuration passed. Of the 65 page tests one failed,
because the new tab made the settings wider than a phone. That is fixed, and it and the tests of remotes, agents
and models passed after it. No earlier test was changed, and no radio was connected.

### With a real model

Ollama 0.40.26 with Qwen3 0.6B on Linux, without a container and a graphics card, station in simulation: `limited` with
Ollama's default context, and `ready` with `OLLAMA_CONTEXT_LENGTH=16384`, in 57 s.

### Not verified

- LM Studio, vLLM, and any larger model.
- By which name a container on Rancher Desktop reaches a model on the same Windows computer. The owner's station found it
  there on 2026-12-28.

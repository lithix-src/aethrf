# Connect a model of your own

## Added

- **Connect a model that you run yourself**, with Ollama, LM Studio, vLLM or another server with the same API, and test
  it under Settings, Models. The test finds the first problem and says what to do. The station needs no model, and it
  sends this one nothing but the test yet. See [Connect a model](../docs/MODELS.md).

## Handoff

[Part 3 of work package 11](../docs/plans/WP11.md#part-3-a-connection-to-a-model). Next is
[part 4](../docs/plans/WP11.md#part-4-discussion), the discussion on the page.

@@RUN@@

### With a real model

Ollama 0.40.26 with Qwen3 0.6B on Linux, without a container and a graphics card, station in simulation: `limited` with
Ollama's default context, and `ready` with `OLLAMA_CONTEXT_LENGTH=16384`, in 57 s.

### Not verified

- LM Studio, vLLM, and any larger model.
- Whether a container on Rancher Desktop reaches a model on the same Windows computer, and by which name.

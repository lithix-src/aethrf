# Choose a model from a list

## Added

- **Pick a model from what your server offers**, under Settings, Models. Only the address has to be set. Each model
  shows its memory in use, size on disk, context, whether it can look things up, and whether that is enough to discuss a
  record. See [Choose a model](../docs/MODELS.md#3-choose-a-model).
- **Tokens and context explained**, on that page and in [the guide](../docs/MODELS.md#tokens-and-context), with steps
  for Ollama on Windows. Technical settings are folded away.
- The station refuses models that Ollama passes on to the internet, unless `allow_public` is set.

## Changed

- `model` in `agent_connections` and `AETHERRF_MODEL_NAME` are optional. In the API a connection therefore has no
  `model` until one is chosen.

## Handoff

This belongs to [part 3 of work package 11](../docs/plans/WP11.md#built-choosing-a-model). Next is
[part 4](../docs/plans/WP11.md#part-4-the-local-agent), the discussion on the page, with the tokens of each answer.

On Linux x86-64, 2026-12-27: lint (0 issues), `go vet ./...`, all packages and all scenario tests with the race
detector, the document samples, `tests/arch` and the example configuration passed. Of the 66 page tests 65 passed. The
one about registering a remote waited for a dialog that did not open. It then passed 6 times out of 6, and this change
does not touch that page, but why it failed once is not known. No earlier test was changed, and no radio was connected.

### With a real model

Ollama 0.40.26 with Qwen3 0.6B on Linux, station in simulation: the list had its size, license, both context numbers and
tool support before it was loaded, and memory in use after the test, which ended as `ready`. That computer has no
graphics card, and Ollama still reported part of the memory as being on one. The page repeats what the server says.

### Not verified

- Ollama on Windows from a container under Rancher Desktop. Rancher Desktop's own documents name the address used here.
- LM Studio, vLLM and Ollama's cloud models. Those were scripted: LM Studio and Ollama from their documents, and vLLM's
  `max_model_len` without a document that confirms it.

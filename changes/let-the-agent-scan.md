# Let the local agent scan

## Added

- **“Let it start scans itself”**, a checkbox next to the question on the first page. The model can then start up to 3
  scans while it answers, wait for them and read the result. It starts unticked, and your browser remembers it. It can
  change nothing else. See [Let it scan](../docs/DISCUSS.md#let-it-scan).
- `operate` in a question over the API, for logins that may scan, and `scans` in the answer. They run under a grant with
  the agent `local-agent`. [How to manage it](../docs/workflows/MANAGE.md#let-your-model-scan-or-not).
- Models that write a tool call as plain text, as qwen2.5-coder in Ollama is reported to do, can look things up all the same.

## Changed

- In the list of models **Fits** reads **Fits the task**, with a line that says how to judge whether a model is fast on your
  graphics card, which the station does not know. See [Choose a model](../docs/MODELS.md#3-choose-a-model).

## Handoff

Lint, `go vet`, all Go tests and scenarios with the race detector, the document samples, the example configuration and all
88 page tests passed on Linux x86-64, 2026-12-28. The model and the radio in them are scripted. No earlier test changed.

### Not verified

- A real model that scans. The smallest Qwen3 with Ollama 0.40.26 claimed that it did and started nothing, which the page now says.
- A radio.

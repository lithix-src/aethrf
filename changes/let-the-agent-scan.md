# Let the local agent scan

## Added

- **“Let it start scans itself”**, a checkbox next to the question on the first page. The model can then start up to 3
  scans while it answers, wait for them and read the result. It starts unticked, and your browser remembers it. It can
  change nothing else. See [Let it scan](../docs/DISCUSS.md#let-it-scan).
- `operate` in a question over the API, for logins that may scan, and `scans` in the answer. They run under a grant with
  the agent `local-agent`.

## Handoff

HANDOFF

### Not verified

- A real model that scans. The smallest Qwen3 with Ollama 0.40.26 claimed that it did and started nothing, which the page now says.
- A radio.

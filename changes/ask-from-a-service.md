# Ask from a service

## Added

- **Another service can use the local agent**, such as Mycelis: ask, ask again, wait, read the sources, and let it scan, with a
  login of its own and never more than that login allows. [Ask from a service](../docs/ASK_FROM_A_SERVICE.md) has the steps
  with samples. Mycelis's own side is not part of this.
- `wait_seconds`, up to 20, in `GET /v1/discussions/{id}` answers when the model is done, so a program need not ask every second.
- `Idempotency-Key`, optional, when asking a question: a request that is sent again asks and scans only once.
- `reason` in a `409` about discussions: `model_busy`, `no_model`, `discussion_full` or `still_answering`.
- **“It may also ask the local agent”**, a checkbox for a new login under Agents and under Access & agents. It starts unticked.

## Changed

- A login of the kind `broker` with `discuss` and `submit` may let the model scan, with its own recipes. It got `403` before. It
  still cannot scan by itself, and its agents cannot ask.

## Handoff

Lint, `go vet`, all Go tests and scenarios with the race detector, the document samples and all 105 page tests passed on Linux
x86-64, 2026-12-28. The model and the radio in them are scripted. No earlier test changed.

### Not verified

- Mycelis, or any other real service.
- A real model asked this way, and a radio.

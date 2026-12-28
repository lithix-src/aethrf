# Model servers and sample questions

## Added

- **Set up a model server**: what to set in Ollama on Windows and Linux, LM Studio, vLLM, llama.cpp and others, how to check a
  server without the station, and what to do when they do not find each other. See [Set up a model server](../docs/MODEL_SERVERS.md).
- **Sample questions** for the local agent, by task, with what a good answer has in it, whether it has to be allowed to scan, and the
  same as API requests. See [Sample questions](../docs/ASK_SAMPLES.md).

## Handoff

Documents only, and one more document whose samples run in `tests/docs`. The two tables with server settings moved from
`docs/MODELS.md` to the new page.

Tried on Linux x86-64 without a graphics card, 2026-12-28, with Qwen3.5 9B and simulated data:

- Ollama 0.40.26: the questions in the table of `docs/ASK_SAMPLES.md`, once each. The results are there.
- The `llama-server` that comes with it: search without its key (`key_refused`), the list of models, the connection's test
  (ready, all five checks), and one question.
- The two requests that check a server by hand, with the second one against `llama-server`.

### Not verified

- LM Studio and vLLM. Their settings come from their own documentation.
- Ollama in WSL, and the firewall steps on Windows.
- Any question with a radio, and any question more than once.

# Try a model

## Added

- **Find out how well a model answers.** `task demo:try-model -- --model qwen3.5:9b` asks a model of yours the station's questions
  on simulated data, checks the answers against the records, and prints a short result. Your own station is not touched.
  See [Try a model](../docs/MODEL_TRIAL.md).

## Handoff

`tools/model-trial/trial.py` is Python, so that it runs where only Docker and Ollama are installed. Nothing in the station changed.

On Linux x86-64 without a graphics card, 2026-12-28, with Ollama 0.40.26: one full round with Qwen3.5 0.8B ran to its end,
and removed its container. That run used an image without the receiving programs and with the model's thinking switched
off by a throwaway change. The last question was still scored then.

Apart from the script, `qwen3.5:9b` got four questions once each from a simulated station. Whole answers took 506 to 1,086 tokens, thinking
included, of at most 3,000 for each reply. It got the strongest signal right, and said that no aircraft was heard, because
it looked at the two newest records only.

Asked about ships that nobody had recorded, on a changed station with an extra opening record, it looked four things up and
then ended without an answer (`no_text`) after 824 tokens, so not because of the limit. One trial.

### Not verified

- Windows with Rancher Desktop and WSL, a graphics card, and a full trial of a model that is large enough.
- The task itself with the full image.

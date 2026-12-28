# Set up a model on the page

## Added

- **Find my models**: under Settings, Models, an owner picks Ollama, LM Studio or vLLM, and the station looks for it on the
  computer that it runs on. It shows what each address answered, or takes one that you type. Pick a model and it is in use, without a
  file or a restart. See [Tell the station](../docs/MODELS.md#2-tell-the-station).
- `POST /v1/admin/connections/search`, and `PUT` and `DELETE /v1/admin/connections/{name}`, for owners only. `url_source` in
  a connection says who set its address.

## Changed

- **Ollama needs no settings for its context any more.** The station asks it for 16,384 tokens with each question, or for more if
  Ollama gives more. The model may take more memory than before. `OLLAMA_CONTEXT_LENGTH` is not needed for the station.
- If Ollama does not let the station in, the page names the switch in Ollama's own settings, not a Windows variable.

## Upgrading

- A model from `.env` or the configuration file keeps working. An address that you set on the page takes the place of the one in
  `.env`, until that changes.

## Handoff

This belongs to [part 4 of work package 11](../docs/plans/WP11.md#built-setting-up-the-model-on-the-page). On Linux x86-64,
2026-12-27: lint (0 issues), `go vet ./...`, all packages and all scenario tests with the race detector, the document samples, the
example configuration and 83 page tests passed. No radio was connected.

Two earlier tests changed, because the owner changed what they described. `TestX_ASmallContextIsNamedBeforeATest` expected advice
to set a variable, and now expects that the station asks for enough. The page test without a model looked for the variable
`AETHERRF_MODEL_URL`, and now looks for the button.

With a real Ollama 0.40.26 at its default settings on Linux and a small Qwen3 model, in simulation: the station found it at
`127.0.0.1`, kept it, and all five checks passed with 16,384 tokens of context.

### Not verified

- **Windows, and Rancher Desktop.** The owner's station found Ollama and its models there on 2026-12-28. Which of the
  addresses did, and whether Ollama's switch was needed, is not known.
- LM Studio and vLLM.
- A model for which 16,384 tokens do not fit into memory. Ollama then uses the processor for a part, which is slower.

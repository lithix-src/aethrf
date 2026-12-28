# Better answers from the local agent

## Added

- **Which signals are strongest?** `GET /v1/signals`, and the tool `aetherrf_read_signals`, rank what stands out over all
  bands, from the newest look at each frequency, and name each range that was looked at. See
  [Look things up](../docs/LOOKUP.md#which-signals-are-strongest).
- `time_zone` in a question. The page sends that of the browser, so the local agent gives times as you read them.

## Fixed

- **“No answer” from a model that had read and thought.** The station asks it again, up to twice, the last time without
  lookups or thinking. If there is still none, the page says what happened instead of guessing.
  See [What the model gets](../docs/DISCUSS.md#what-the-model-gets).
- The local agent could say that no aircraft were heard, or that there were no strong signals, because it had looked at the
  two newest records only. A question about nothing in particular now also starts with the newest record in which aircraft,
  ships, or sensors and remotes were heard, with their callsigns, heights and other values, and with the strongest signals.
- It gets each frequency in MHz too. A model that divided the hertz itself wrote 1063 MHz for a station on 106.3 MHz.
- **“No new scans can be started”, although the box was ticked.** The station's status told the model that it may scan with
  nothing, and every recipe looked unusable to it. It now sees what you may use, and gets the names of the usual scans. A
  model that starts none when you ask for one is reminded once. See [Let it scan](../docs/DISCUSS.md#let-it-scan).
- **“XML syntax error” from Ollama.** It means that the model wrote a broken tool call. The station asks once more.
- After a scan that the station refused, the model could start no other one for the same question. Now it can.
- `**` and other marks for bold text and headings no longer appear in answers.

## Handoff

Lint, `go vet`, all Go tests and scenarios with the race detector, the document samples and all 105 page tests passed on
Linux x86-64, 2026-12-28.

qwen3.5:9b was asked “what are the strongest signals?” with Ollama 0.40.26, without a graphics card, on a simulated station
whose two newest scans were of another band. One try each, some with earlier states of this change:

| Question | Before | Now |
| --- | --- | --- |
| What are the strongest signals? | Compared levels of different bands, and wrote 1063 for 106.3 MHz | The five strongest in the right order, with the right figures |
| Which aircraft were heard, and which was highest? | None, or no callsigns | All five, and the right one |
| “Try again with active scanning”, as a second question with the box ticked | Read until it had no lookups left, and scanned nothing | Started the reception check, 1 MHz to 6 GHz, and answered from it |

In the last answer it called a mobile phone signal a radar as well, so it still makes mistakes with right figures.

Two earlier tests count things of which there is now one more: the tools of a login (19), and the sources of a general
question on the page (4).

### Not verified

- Why qwen3.5:9b ended without a word on the owner's computer. It did not happen again here, so
  asking again was only tested with a scripted model. The same holds for the XML error. The log now says how much it thought when it happens.
- A radio.

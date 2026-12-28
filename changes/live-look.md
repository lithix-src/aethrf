# The local agent looks at what is on the air

## Added

- **Ask what is on the air, and the station looks first.** It uses the live view if one is open. Otherwise it makes the scan
  that fits the question. After a scan of everything it listens shortly for aircraft, ships and sensors, or looks closer at the
  strongest ones if you asked for those. The [visual that fits](../docs/VISUALS.md) appears above the chat, and the model explains what was found and what
  is worth doing next. Each answer says whether it comes from the live view, a new scan or older records. See
  [What is on the air now](../docs/DISCUSS.md#what-is-on-the-air-now).
- A switch under Settings, **Models**: **Look at what is on the air**.
- `look` in a question over the API, `looked` in its answer, and `agent_looks_live` in the settings of the page. A question about
  a record with `look` also starts with its [snapshot](../docs/SNAPSHOT.md).
- `kinds` and `messages` in `GET /v1/signals` and `aetherrf_read_signals`: one line for each kind of signal, and who was heard
  of aircraft, ships and sensors, or that nobody listened. See [Look things up](../docs/LOOKUP.md#which-signals-are-strongest).
- Three short readings in the finder: `find-aircraft-short`, `find-ship-short` and `find-devices-433-short`.

## Fixed

- Asked for local signals, the local agent named four channels of television and nothing about aircraft or ships. A few strong
  signals filled its list, and nothing told it that nobody had listened for messages.
- It called 535 MHz VHF. It now gets the name of that part of the spectrum with each frequency.
- A frequency that it gives in GHz instead of MHz is now marked as a figure that is in no source. Such a one looked right before.

## Changed

- **Let it start scans itself** starts ticked. A browser in which you chose otherwise keeps your choice, and the switch turns the default off
  for everyone else.

## Upgrading

- Nothing to do. Programs that ask over the API scan no more than before: `look` and `operate` are off unless they send them.

## Handoff

Lint, `go vet`, all Go tests and scenarios with the race detector, the document samples and all 122 page tests passed on Linux
x86-64, 2026-12-28.

The owner decided that the box starts ticked. Page tests about proposals in `ask.spec.js` therefore turn the new switch off
first, and the one about scanning also expects the station's own scan before that of the model. Their other checks are as before.

qwen3.5:9b with Ollama 0.40.26, without a graphics card, on a simulated station:

| Question | What happened |
| --- | --- |
| “What are the strongest signals right now besides wifi or fm radio station?”, asked twice | A scan of 1 MHz to 6 GHz, two closer looks at strong signals without a name, and an answer with the right figures. It took 9,000 tokens of context. Its list is not strictly in order: it named one signal of each kind |
| “Which aircraft are near me?” | It read aircraft messages, and named all five with the right heights and speeds. It also said that only 2 of them had a position, which was wrong |
| “which local signals can you find? broader bands, including radio from various sources” | A scan of 1 MHz to 6 GHz and three short readings. One line for each kind, with the right count and strongest frequency, then the aircraft and sensors. It wrote GHz instead of MHz for five frequencies, which are marked now, and dismissed the ships because they are simulated. It wrote for 18 minutes without a graphics card, beside other work |

Open edge cases:

- Not tried with a radio, neither the look nor the live view.
- Words decide whether a question is about now, in English only. Other languages get the older records, and the model may still scan.
- The three short readings and their lengths are a judgement. A ship at anchor speaks every 3 minutes, and may be missed.
- With several radios the short readings still run one after the other.
- In a simulation every scan is full of signals, so the choice of closer looks says little there.

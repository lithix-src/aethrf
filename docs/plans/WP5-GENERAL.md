# WP5 plan: a general scan

**State: built.** [How to use it](../FINDER.md#look-closer-anywhere). Back to the [README](../../README.md). Builds on the
[finder](WP7.md) and the [scan library](WP5-LIBRARY.md). Asked for by the owner on 2026-12-27: “there should also be a general scan option to just have the agent scan available spectrum
decided so we're not too secluded in reading signal”.

## What is there, and what is missing

`reception-check` already looks at everything from 1 MHz to 6 GHz in one scan, and lists what stands out also where the
band table has no name. That is the first half. After it, an agent could go on only where a recipe exists. Making one
needs `manage`, which is far more than a look.

A full look is modelled at 16 seconds. With the real `hackrf_sweep` and a stand-in for the radio it took about 10. Nobody
has timed it with a radio.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| How does someone look at a range that no recipe covers? | One built-in recipe, `look-closer`, and the job says the `range` | Hardware still runs only the station's own recipes. A range is typed and bounded, like `tune` for a broadcast |
| How wide? | 1 to 200 MHz, whole MHz | Wider is what the check does. The radio tool takes whole MHz |
| Who chooses bins and sweeps? | The station, from the width alone | Two looks at the same range can then be compared. Changing them needs `override_rf_params`, as everywhere |
| Who may use it? | Whoever has `finder`, which already allows looking at everything. An owner can name `look-closer` alone | It shows nothing new, only sharper. It measures levels, and never makes sound or reads messages |
| What limits an agent? | What limits every scan: one at a time, its turn in the queue, `max_jobs`, the end of its grant, and at most a minute for each | No second set of rules |
| Can a duty use it? Live? | No | A duty needs a fixed range: save a recipe. Live comes later if someone misses it |
| Who decides where to look? | The agent, with the method `survey-the-air`: 3 to 5 closer looks, unnamed signals first | It should not follow the known kinds only |
| And a person? | On Find: buttons for what the last check could not name, and fields for any range | The same two steps without an agent |

## Tests

[Scenario AB](../specs/SCENARIOS.md#ab-a-general-scan), and one in the browser.

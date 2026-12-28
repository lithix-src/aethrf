# WP5 plan: a snapshot for each kind of signal

**State: built for stored records, waits for the live look.** [How to use it](../SNAPSHOT.md). Back to the
[README](../../README.md). Builds on the [scan library](WP5-LIBRARY.md) and the [general scan](WP5-GENERAL.md). Asked for by
the owner on 2026-12-28: “make sure to optimize, when you think about it yourself for the various types of signals, what
that snapshot would look like and what are the most important aspects to ensure the model looks for along with it's
general scanning”.

## What went wrong before

The owner's first questions to a real model, `qwen3.5:9b`, led to “no strong signals were detected”, although records held
many. It had read the two newest scans only, which covered something else. It also had to compare lists of numbers
itself, which small models do badly.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Who measures and compares? | The station. The model explains | Rules give the same answer each time, can be tested, and cost no tokens |
| What does the model see first? | One sentence with the range, the number of signals and the strongest | The beginning counts most, and an empty result must not grow into “no signals” |
| Where is what to check? | 23 kinds of signals as data, in `internal/library/kinds`, read by the code that judges and by the model | One place. What the model is told is what was tested |
| Which limits may be in it? | Each has a source, or is marked as our judgement | A guess must not look like a fact |
| What if the station cannot measure something? | It is under `needs_processing`, and never under what to look for | A model would claim to have checked it |
| What is strongest? | Level above the noise | The noise differs from band to band |
| What is worth a closer look? | Unnamed, then readable messages, then what does not fit its kind, then doubtful ones; at most 5 | A strong FM station teaches nothing new |
| Does it say on and off? | Only from at least 10 looks over 3 seconds | A scan stores the mean of its sweeps |
| Lines of the receiver? | Counted, and in no ranking | They are no signals |
| How long may it be? | 6,500 characters for a general scan, and 3,500 for a kind. A test checks both | The model has 16,384 tokens for everything, and the local agent cuts a source at 8,000 characters |
| Does it use the receiver? | No. It is a pure package over spectra | Whoever makes the spectra decides that |

## With the live look

`snapshot.Of` takes any number of spectra of the same range, so that the live look hands over what it saw and
gets the same object, with `pattern` filled in. A live look is not part of this plan.

## Tests

[Scenario AE](../specs/SCENARIOS_MORE.md#ae-a-look-that-comes-judged), and tests of the package with made-up signals of the main
kinds in noise like that of a receiver.

## First tries with a model

`qwen3.5:9b`, 2026-12-28, simulated data, each question once, so only hints:

- It never opened the snapshot by itself, and then called an empty range “nothing on the air”. With the snapshot as the first
  source it named the range, and exactly the places in `look_closer`. The local agent should therefore start with it. That is
  a change of its own.
- It took short texts such as “Rare indoors.” out of context. What an empty result means is now in whole sentences that
  stand alone. **Not tried again since.**

## Not in this part

Everything that needs [new processing](../SNAPSHOT.md#what-would-need-new-processing), and showing it on the page.

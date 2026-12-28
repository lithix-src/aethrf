# Try a model

[A connection's test](MODELS.md#4-test-it) shows that a model can work with the station, and not whether its answers are
right. This does: it asks a model questions whose answers are known, and counts. Use it to compare models, or after
changing one. Back to the [README](../README.md).

**State:** built. A full run worked on Linux with Ollama and a very small model. Windows with Rancher Desktop and WSL is **not
tried yet**.

## Run it

You need Docker, Python 3, [Task](TASKS.md#install-it), and Ollama with the model. On Windows, work inside WSL.

```sh
ollama pull qwen3.5:9b
task demo:try-model -- --model qwen3.5:9b
```

| Option | Means | Without it |
| --- | --- | --- |
| `--model` | The name of the model in Ollama | `qwen3.5:9b` |
| `--rounds` | How often each question is asked. Answers vary, so one round says little | 3 |
| `--show` | Print the answers too | Only the results |
| `--image` | The station's image | `aetherrf:local` |

It starts a second station with a simulated receiver in a container of its own, finds Ollama
[as the page does](MODELS.md#2-tell-the-station), and removes the container and its records at the end. **Your own station and its
journal are not touched.** Ollama is shared, so ask your own station's model nothing meanwhile.

If the trial was killed, its container can remain. The next run then says so and how to remove it.

## Read the result

```
qwen3.5:0.8b, 752.39M Q8_0, 1 of 5 right
memory 1.0 GB, on the graphics card 0.3 GB, context 16384
strongest    1/1    65 s    275 tokens written  right, but names no source
aircraft     0/1   444 s   2604 tokens written  wrong aircraft or height
```

This is a part of a real run with a model that is too small, with its thinking switched off, on a computer without a
graphics card. The seconds and tokens are the most in any round.

| Question | Right if the answer |
| --- | --- |
| `strongest` | Names the strongest signal of a record and its level |
| `follow-up` | Names the weakest one, when asked next in the same discussion |
| `aircraft` | Names the highest aircraft and its height. The model has to look for an older record |
| `frequency` | Says what 121.5 MHz is for, after looking it up |
| `two records` | Names the strongest signal of two records, which it has to find |
| `explain` | Is not scored. It shows whether a long answer comes to its end |

| Note | Means |
| --- | --- |
| `right, but names no source` | The answer has no [number](DISCUSS.md#on-the-page) that leads to the data |
| `right, with a figure that is in no source` | The model added a figure of its own |
| `no_text`, `no_answer` and others | It gave [no answer](DISCUSS.md#when-there-is-no-answer), and why |

A program compares names and figures, so it can miss a right answer in unusual words, and cannot see a wrong sentence beside a right
figure. Read some answers with `--show`. The data is made up, and five questions are few: a difference of one or two
right answers between models says nothing.

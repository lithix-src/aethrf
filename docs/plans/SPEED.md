# Speed plan

The owner has one HackRF and asked to go on making AetherRF better on it (2026-12-30). We read that as: what is built
should become faster and lighter. This says what was measured, what was changed, and what was left alone. Back to the
[README](../../README.md).

## What was measured

On a server with four cores at 2.3 GHz, without a radio.

| What | Before | Now |
| --- | --- | --- |
| Start of the page, with a year of records: `GET /v1/finder`, for which it waits | 25 s | 0.07 s |
| Lists of waiting and running jobs, which every open page asks for once a second | 3 times 0.32 s | 3 times less than 0.005 s |
| `GET /v1/visuals` | 0.30 s | 0.01 s |
| Records with sound or video | 0.33 s | less than 0.003 s |
| Reading a clear television channel, for each second of it | 0.40 s | 0.17 s |
| Reading a weak one | 0.58 s | 0.26 s |
| Two weak ones at once | 0.77 s | 0.43 s |
| Code and style of the page on their way to a browser | 530 kB | 210 kB |

The year of records was made up: the four duties of the example configuration, 280,000 observations, of which the newest 90 days
have a spectrum. The journal was 476 MB. For each question, the old and the new program gave the same answers from it.

How the page became quicker over the connection of a phone has [a plan of its own](QUICK_ON_A_PHONE.md).

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Why was the page slow? | Nearly every slow question read the whole journal, because of how it was written | SQLite looks nothing up by what stands in an `OR`, and uses an index of few rows only for a query that repeats the words of that index |
| More indexes? | None. No migration | The indexes that exist are enough. Each more makes every record larger |
| How does it stay quick? | `internal/journal/plans_test.go` asks SQLite how it goes about each frequent question, and fails if it would read all of a table | A test that measures time fails on a busy computer. This one sees it in an empty journal |
| How is television quicker? | Six loops in `internal/vector` do eight numbers at once, in Go assembly. A damaged packet is found with one division instead of 20 sums, and several processors repair the damaged ones | Five loops took most of the time. Go's compiler does not do several numbers at once by itself |
| Older processors, a Raspberry Pi? | The same loops in plain Go. The program finds out at its start. Tests compare both | It stays one static binary without C. There television takes 0.41 s if it is clear and 0.50 s if it is weak |
| Go's own package for this? | Not used | `simd/archsimd` is an experiment that Go may change at any time |
| Optimize with a recorded profile? | No | Clear television became slower with it: 0.49 s |

## What was left alone

- **Listening** takes 0.15 of one processor, **aircraft** 0.23 and **ships** less than 0.27. The station waits with less than 0.01.
- **The video** takes about 0.6 of a processor in FFmpeg. Less would cost quality or a larger recording.
- **Records of one type of signal, without a period**, take up to 2.7 s with a year of records if there is none. The page
  asks for a period where it asks often.
- `GET /v1/highlights` takes 0.23 s, because it works out 20 records anew.

## Measure it yourself

```sh
task image:speed                                                       # television, on your computer
task code:test -- -run '^$' -bench . ./internal/atsc ./internal/demod  # single steps, for developers
```

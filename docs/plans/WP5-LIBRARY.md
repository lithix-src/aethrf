# WP5 plan: a scan library

**State: built.** [How to use it](../LIBRARY.md). Back to the [README](../../README.md). Builds on the [finder](WP7.md), the [MCP part of WP5](WP5-MCP.md) and the
[lookups of WP11](WP11.md#part-2-everything-a-model-can-look-up). Asked for by the owner on 2026-12-27: “known and
useful scan concepts in a configuration library that can help the agent use as a reference to be most efficient and
understand how to do the work to fully read the information”.

## What is missing today

An agent can look up what a frequency is, which recipe fits, and how a value comes about. Nothing tells it how to put
these together: what to read first, how long to listen, when a reading is complete, and what an empty one means. That is
written in documents that a model on the owner's computer never sees.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| What is an entry? | A **method**: one task, with steps, results and limits | Agents get tasks, not signals. The finder already describes signals |
| What is in a step? | A tool, ready arguments, and where each missing value comes from | A small model copies better than it plans |
| Where is it kept? | YAML files in `internal/library/methods`, part of the program, and `scan_library` in the configuration in the same form | A library that can be read and extended without code |
| Can a method name a tool or argument that does not exist? | No. Built-in ones fail the tests, and the owner's stop the start with a clear message | A wrong reference costs a model more than none |
| Are gains and times copied into it? | No. They are taken from the station's recipes when read | A copy would grow old |
| How is it read? | `GET /v1/library` and one tool, first a short list and then one method | It has to fit into 16,000 tokens together with the answer |
| How long may a method be? | 7,500 characters as an answer. A test checks it | The local agent cuts a source at 8,000 |
| How is one found? | By words, or by a frequency through the signals it is made for | The question of a person holds one or the other |
| Is it proven? | Each says whether it was tried with a radio, and what was | Several settings are only a starting point |
| Can agents add to it? | Not now. Only the configuration | Text there steers other agents, so it is the owner's |
| Does the page show it? | Not now. [Methods](../METHODS.md) has all that are built in | The page has buttons for the same tasks |

## Tests

[Scenario Z](../specs/SCENARIOS.md#z-the-scan-library). One test follows every step of every method, as an agent would.

## Not in this part

A scan of a range that no recipe covers. It follows as a change of its own, and `survey-the-air` will then use it.

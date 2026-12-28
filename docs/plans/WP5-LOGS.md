# WP5 plan: logs that agents can read

Back to the [README](../../README.md). Builds on the [MCP part of WP5](WP5-MCP.md) and the [local agent](../DISCUSS.md). Asked
for by the owner on 2026-12-28: “make sure that logging, across the board, is standardized so that the self hosted and
integrated agent can also review logs for when things fail”. [How to use it](../LOGS.md).

## What is missing today

- Each part of the station words its log lines as it likes. The same thing is `job` here and missing there, and nothing has
  a name to look up.
- Much is not logged at all: why a requested scan failed, that the receiver works again, why the model gave no answer, or
  that an agent was turned away.
- Only someone at the computer can read it, with `task station:logs`. No agent can, and `internal` errors send people there.
- `docker compose down` deletes it, and a crash leaves its reason only there.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| What is an entry? | Time, level, part, a stable **code**, a message and named fields | A code can be looked up, counted and tested |
| How is that enforced? | `internal/logs` has a list of all codes and the only fields there are, as Go types. No other package may import a logging library, and a test checks it | Another form does not compile |
| What helps a small model? | Each code has its meaning and what to do, and `GET /v1/logs/problems` joins equal ones | It fits into its context, and it need not know the program |
| Where is it kept? | In memory, and as JSON lines next to the journal of its mode, at most 2 files of 1 MB | Not in the journal: the log has to work when the journal does not. Simulated and real never mix |
| And `task station:logs`? | Stays, with the same entries as text. `log_level` applies to both, but what is kept never has less than `info` | One log, and a quiet screen does not blind an agent |
| What if it cannot be written? | The station goes on, keeps it in memory, and `on_disk` says so | A log must never stop an observation |
| What floods it? | The same entry again within a minute is counted and not written | A port scan must not push out what matters |
| What may never be in it? | Secrets, codes of remotes, serial numbers, places, names of home directories, questions and answers. Taken out before it is written, also on the screen | It will be read by models |
| Who may read it? | `observe`, as for events. Without `audit`, entries about logins, network, tools, models and the jobs of others are left out, and `limited` says so | Agents with a grant must find out why their scan failed, and nothing about others |
| Is it evidence? | No. It says what the program noticed. The journal and the coverage stay the truth | It may have gaps, and it is short |
| Does the page show it? | Not now | The local agent on the page can be asked, and [Station health](../UI.md) has the present state |

## A crash

Go writes the reason of a crash to a file next to the log. The next start turns its first line into an entry, `crashed`, and
empties the file. If the last start in the log has no end, and there is no such file, the entry is `ended_abruptly`.

## Outside of the station's reach

If the configuration is wrong or the container does not start, no station can answer. `aetherrf serve` then prints one line of
the same form, and `task station:problems` shows the container's state and its last lines instead of an answer. What Docker and
Task print by themselves keeps its own form.

## Tests

[Scenario AD](../specs/SCENARIOS.md#ad-reading-the-log), and `internal/logs` for files, rotation and what is taken out.

# WP5 plan, part 5: another service uses the local agent

Back to the [README](../../README.md). Builds on [the local agent](WP11.md#part-4-the-local-agent) and on the
[logins](../CLIENTS.md). The user's document is [Ask from a service](../ASK_FROM_A_SERVICE.md). Proven by
[scenario AG](../specs/SCENARIOS_MORE.md#ag-a-service-asks-the-local-agent).

## Outcome

A service, such as Mycelis, can do over the API what a person does under **Ask the local agent**: ask, ask again, wait,
see the sources, and get the scans that were proposed or started. It has a login of its own and never gets more than that
login allows. Nothing in the station names or needs a particular service.

## What was there, and what was missing

Asking, following, sources and scans were in the API since the page used them. A person at the page can cope with the
rest, and a program could not:

| Missing | Now |
| --- | --- |
| A lost reply led to a second question, and with `operate` to more scans | `Idempotency-Key`, optional, when asking. The same request returns the same discussion |
| Following an answer took a request every second | `wait_seconds` answers when the answer has ended |
| Every refusal was `409 invalid_state`, so a program could not tell “try later” from “never” | `reason` says which |
| The documents said that an agent system may not ask, and the code let it. It could not let the model scan | It may ask with `discuss`, and let the model scan with `submit` |
| `discuss` could be given only in a terminal | A checkbox under **Agents** and under Access & agents |

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| A tool in MCP too? | No | An agent there has a model already. This is for services, which call the API |
| May one agent of a system ask, with a grant? | No, `discuss` stays out of grants | The model runs on the owner's computer and answers one question at a time. The system decides which of its agents may use it |
| How can a broker let the model scan, if it never scans itself? | The station mints a grant for the model in the broker's name, with the broker's own recipes | That is what a broker may do anyway, for any agent. So it gets no new right |
| Who asked within the system? | The station knows the login only. The system keeps the discussion's ID with its own run | Attribution comes from a credential, never from a request |
| `operate` when it is absent? | Always off in the API, whatever the page does by default | No scan because of something that a service never said |
| Is the key required? | No | Programs written before this go on working |
| How long can it wait? | 20 seconds for each request, as in MCP | The server ends any answer after 30 |
| Does it push, with a webhook? | No | The station connects to nothing that the owner did not set up |

## Not in this part

- Anything in Mycelis itself. Its repository is not part of this project.
- A connection from the station to an agent system: [planned](../specs/CONNECTIONS.md).

# WP5 plan, part 1: an MCP endpoint for agents

Back to the [README](../../README.md). Builds on [WP2](WP2.md) and [WP6](WP6.md). The rules
that agents see are in the [MCP contract](../specs/MCP.md). Work package 5 also has other
parts, which are [not in this one](#not-in-this-part).

## Outcome

Any agent that speaks the Model Context Protocol (MCP) can use the station with the login or
grant it already has: read what was measured, request scans, and, if the owner trusts it
that far, run the station. Mycelis/Soma is one such client. The station needs none.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Which protocol version? | `2026-07-28`, the current one. Older clients that still send `initialize` are answered too | Current clients need no session. Many installed ones are older |
| Which transport? | Streamable HTTP at `/mcp`, on the network port that exists already | No second service, port or container |
| Which library? | The official Go SDK, `modelcontextprotocol/go-sdk` | It implements the headers, versions and errors of the protocol, and has conformance tests |
| On or off? | Off. `mcp.enabled` or `AETHERRF_MCP` turns it on | The owner decides. Without it `/mcp` is an unknown path |
| How does a tool do its work? | It sends a request to the station's own API handler, in the same process, with the caller's credential | There is no second set of rules. Whatever the API refuses, a tool cannot do |
| Which logins? | The bearer credentials there are: grants, clients and owners. No OAuth | Authorization is optional in MCP. The station works without a cloud and has no authorization server |
| Which tools does a caller see? | Those that its scopes allow | Fewer tools to read, and none that must fail. MCP allows the list to depend on the credential |
| How big are answers? | Short: the strongest signals, the gaps, the last few records, with counts of what was left out | An agent pays for each word. The API has the full data |
| How does an agent know what to do next? | Every answer has `next_actions`: tools it may call, with arguments, and why | It does not have to guess, and the station never acts by itself |
| How does an agent wait? | `wait_seconds` on `aetherrf_read_jobs`, up to 20 s | One call instead of twenty |
| Retries? | `idempotency_key` is a required argument of a scan | Only the agent knows whether it is retrying |
| Minting grants, enrolling, emergency stop? | Not tools | Secrets must not pass through a model, and the last two stay with owners |
| Live sessions? | Not a tool | They need an open stream. The API has them |
| Web pages as clients? | Any request with an `Origin` header gets `403` | Stops DNS rebinding. Agents are not browsers |
| Runaway agents? | 120 tool calls a minute per credential, in bursts of up to 30 | MCP requires a limit. The receiver has its own queue and budgets |

## Contract first

`api/mcp/*.yaml` defines every tool: name, description, what it needs, and the schemas of its
input and output. The station embeds and serves these files, so the contract cannot differ
from what clients see. Every answer in the tests is checked against them.

`GET /v1/me` gains `grant` for agents: when it ends and how many scans are left. Tools need
it, and so does any other client.

## Files

| Path | Purpose |
| --- | --- |
| `api/mcp/` | The tools |
| `internal/mcp` | Protocol, tools and rate limit. Knows the API only as an HTTP handler |
| `internal/config`, `internal/daemon` | The switch, and serving `/mcp` |
| `tests/scenario/o_mcp_test.go`, `tests/contract/mcp_test.go` | Scenario O, and who may use which tool |
| `tests/docs` | Runs the samples in the documents |
| `docs/workflows/` | Using, operating, connecting agents, developing |

## Edge cases

1. A grant ends between two calls: `401` for the whole request, as in the API.
2. A tool exists but the caller may not use it: a tool error `forbidden` that names the scope.
3. The reply to a scan is lost: the same key returns the same job.
4. The agent stops waiting: the job goes on. Closing the connection cancels nothing.
5. The receiver is busy with work that the caller may not see: `held_by: other`, no details.
6. A stopped station: `next_actions` does not suggest a scan while the owner holds it.
7. A record whose spectrum expired before it was examined: `signals_examined: false`, not an
   empty list alone.
8. MCP is on but the port is closed: a warning in the log. The station runs.

## Added later: the finder

[Work package 7](WP7.md) came after the first tools. Two were added for it.

| Question | Decision | Why |
| --- | --- | --- |
| One tool for search and details? | Yes. `entry_id` returns everything about one kind | 63 kinds with all their text are too long for a list |
| May an agent start a reception check? | Yes, as a scan with the profile `reception-check`. It is suggested only if there was none lately | It is a job like any other. It holds the receiver for longer than most |
| May an agent name the antenna? | Only with `manage`, and the tool says to ask a person | Nobody else can see it |

## Not in this part

Mycelis's own side (`capability_gate.go`, `policy.yaml`, NATS events), connections *from* the
station to agent systems and models ([plan](../specs/CONNECTIONS.md)). Stored
interpretations and the follow-up limit of scenario J [came later](../INTERPRETATIONS.md).

## Verification

```sh
task check
task docs:samples
```

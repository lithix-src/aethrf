# WP5 plan, part 2: connecting an agent from the page

Back to the [README](../../README.md). Builds on [part 1, MCP](WP5-MCP.md). Proven by
[scenario Y](../specs/SCENARIOS.md#y-connecting-an-agent-from-the-page).

## Outcome

An owner opens **Agents**, and has a connected agent without reading a document, editing a file or
restarting the station. Someone who has a model, for example in Ollama, is sent to
[Models](../MODELS.md) before they make a login that they do not need.

## What was in the way

- The form was at the end of Settings, Access & agents.
- Nothing on the page said that MCP was off, and turning it on took a file and a restart.
- It started with “Agent system”, whose login cannot scan. Most people have one agent.
- It ended with a secret, and not with what to do with it, or whether it worked.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Where? | A screen of its own in the menu, `Agents`. Settings, Access & agents stays, for all logins and grants | It is something people look for, not a setting |
| What comes first? | “What do you want to connect?” with an agent program, a model, or a system of agents | A model serves answers and calls nobody, so the station connects to it. The other two connect to the station |
| Who turns MCP on? | Only an owner, with `PUT /v1/admin/agent-access`. It works at once and survives a restart | It opens a way in, like enrolling, which is the owner's too |
| And `mcp.enabled` in the config? | Still works. The latest change wins, as for `ui` and `retention` | One rule for every setting that can be changed in both places |
| Still off by default? | Yes | The owner decides |
| Which level is chosen at first? | `operate`, and one button for everything | An agent that cannot scan surprises people. More is a decision |
| Has it connected? | `last_used_at` of a login, kept in memory only | A read must not write to the journal. Absent means “not since the station started”, not “never” |
| Do grants count as a use of their broker's login? | No | It would say that the system is there when only an agent is |

Later, [part 5](WP5-SERVICE.md) added a checkbox that lets a login ask the local agent.

## Not in this part

- A login with OAuth. Programs that offer nothing else, such as Claude Desktop's own connectors, cannot
  connect.
- Connections from the station to an agent system: [planned](../specs/CONNECTIONS.md).

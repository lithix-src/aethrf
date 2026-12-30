# Agent connections

| Connection | State |
| --- | --- |
| To a self-hosted model | **Built**: set up, see and test it ([Connect a model](../MODELS.md)), and [ask it](../DISCUSS.md). It can [search the internet](../DISCUSS.md#let-it-search-the-internet) and use [tools of the owner's own](../TOOL_SERVERS.md), if an owner allows it |
| To an agent system, such as Mycelis | **Planned, not built** |
| From an agent *to* the station | **Built**: [MCP](MCP.md) and [logins](../CLIENTS.md) |
| From a service *to* the station's local agent | **Built**: [ask from a service](../ASK_FROM_A_SERVICE.md). Mycelis's own side is not part of this repository |

Back to the [README](../../README.md).

## What is true today

AetherRF is a standalone app. Nothing in it needs an agent system or a model:

- the station observes, records and serves its API with no connection configured;
- it connects to nothing until an owner sets up a model, on the page or in the configuration, and nothing in the code
  names a particular agent system;
- any program can connect *to* the station with its own login
  ([Connecting clients](../CLIENTS.md)), and AI agents through MCP
  ([Connect and run an agent](../workflows/AGENTS.md)). Mycelis is one `broker` among others.

## Target

The app's main job is to run its own UI and API. A connection *from* the station to an
agent system or a model is an option that the owner turns on.

| Kind of connection | Examples |
| --- | --- |
| Agent system | Mycelis with Soma, or another agent API |
| Self-hosted model | vLLM; on Windows, tools such as Ollama or LM Studio |

A model can be [set up on the page](../MODELS.md#2-tell-the-station). Otherwise one
section of the [configuration](../CONFIGURATION.md), `agent_connections`, lists every
connection the same way, whatever is at the other end: a name, a type, how to reach it,
and how much it may do. The station accepts the second one today. The type `mycelis` and levels above
`read` are a sketch, and refused:

```yaml
agent_connections:
  - name: soma
    type: mycelis
    url: https://mycelis.lan
    level: full          # read, operate, manage or full
  - name: local-model
    type: openai_compatible
    url: http://127.0.0.1:8000/v1
    model: name-of-your-model
    level: read
```

The levels already exist: they are the [permission levels](AUTH_MATRIX.md#permission-levels)
that clients are enrolled with today. The UI should offer them as one choice, with single
scopes behind it.

vLLM, Ollama and LM Studio all document an
OpenAI-compatible API, so one adapter serves all three.

## Rules the design must keep

1. No connections is a normal state, not an error or a degraded one. The UI must not look
   broken or incomplete without one.
2. A connection that is slow, wrong or gone never delays an observation.
3. A connection gets no authority of its own. Scans it asks for go through the same
   scopes, budgets and queue as everyone else's ([authority matrix](AUTH_MATRIX.md)).
4. What a model says is interpretation. It is stored and shown apart from evidence, and
   never changes it ([scenario J](SCENARIOS.md)).
5. Evidence leaves the station only for connections that the owner set up.
6. Secrets are not echoed by the API or written to logs.

## Next

[Work package 11](../plans/WP11.md) has the reasons behind the connection to a model, and behind what it is for:
[discussing records](../DISCUSS.md). Agent systems such as Mycelis stay in work package 5.

## Open for the rest of work package 5

- The fields for an agent system.
- Which agent APIs come first after Mycelis.

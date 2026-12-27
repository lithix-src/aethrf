# Agent connections

**Planned, not built:** connections *from* the station to an agent system or a model. The
[web page](../UI.md) works without any and shows them as off and not available yet.
**Built:** the other direction. Agents connect *to* the station through [MCP](MCP.md). Back to the [README](../../README.md).

## What is true today

AetherRF is a standalone app. Nothing in it needs an agent system or a model:

- the station observes, records and serves its API with no connection configured;
- there is no setting for one, and nothing in the code names a particular system;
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

One section of the [configuration](../CONFIGURATION.md), `agent_connections`, lists every
connection the same way, whatever is at the other end: a name, a type, how to reach it,
and how much it may do. A sketch, not yet accepted by the station:

```yaml
agent_connections:
  - name: soma
    type: mycelis
    url: https://mycelis.lan
    level: full          # read, operate, manage or full
  - name: local-model
    type: openai_compatible
    url: http://127.0.0.1:8000/v1
    level: read
```

The levels already exist: they are the [permission levels](AUTH_MATRIX.md#permission-levels)
that clients are enrolled with today. The UI should offer them as one choice, with single
scopes behind it.

vLLM, Ollama and LM Studio all document an
OpenAI-compatible API, so one adapter should be able to serve all three.

## Rules the design must keep

1. No connections is a normal state, not an error or a degraded one. The UI must not look
   broken or incomplete without one.
2. A connection that is slow, wrong or gone never delays an observation.
3. A connection gets no authority of its own. Scans it asks for go through the same
   scopes, budgets and queue as everyone else's ([authority matrix](AUTH_MATRIX.md)).
4. What a model says is interpretation. It is stored and shown apart from evidence, and
   never changes it ([scenario J](SCENARIOS.md)).
5. Evidence leaves the station only for connections the owner configured.
6. Secrets are not echoed by the API or written to logs.

## Planned next

[Work package 11](../plans/WP11.md) plans the connection to a self-hosted model in detail: its fields, how a
container reaches it, and what it may see. Agent systems such as Mycelis stay in work package 5.

## Open for the rest of work package 5

- The fields for an agent system.
- Which agent APIs come first after Mycelis.
- Whether a container on Rancher Desktop reaches a model on the same Windows computer.

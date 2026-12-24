# Agent connections

**Planned, not built.** Work package 5 builds the connections, and work package 4 the part
of the UI that works without any. Back to the [README](../../README.md).

## What is true today

AetherRF is a standalone app. Nothing in it needs an agent system or a model:

- the station observes, records and serves its API with no connection configured;
- there is no setting for one, and nothing in the code names a particular system;
- any program can connect *to* the station with its own login
  ([Connecting clients](../CLIENTS.md)). Mycelis would be one `broker` among others.

## Target

The app's main job is to run its own UI and API. A connection *from* the station to an
agent system or a model is an option that the owner turns on.

| Kind of connection | Examples |
| --- | --- |
| Agent system | Mycelis with Soma, or another agent API |
| Self-hosted model | vLLM; on Windows, tools such as Ollama or LM Studio |

One section of the [configuration](../CONFIGURATION.md) lists every connection, each with
its kind, address and credential. vLLM, Ollama and LM Studio all document an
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

## Open for work package 5

- The names and shape of the configuration section.
- Which agent APIs come first after Mycelis.
- How the container reaches a model on the same computer. By default it has
  [no network](../DEPLOYMENT.md).

# Connect an agent

## Added

- **Agents**, a screen of its own: connect an agent from start to finish, with the setup to paste for
  Claude Code, LM Studio, VS Code, another program or your own code, and a sign when it has connected.
  It first asks whether you have an agent or a model, such as one in Ollama, and leads you to Models for
  that. See [The web page](../docs/UI.md#agents).
- **Turn on agent access** there, without editing `.env` or restarting. Over the API it is
  `PUT /v1/admin/agent-access`, for owners only, with the event `agent_access.changed`.
- **Allow everything** chooses all that a login can have, in one click.
- Each login shows when it was last used, as `last_used_at` in `GET /v1/admin/clients`.

## Changed

- “Add a login” in Settings starts with a program or single agent. It started with an agent system,
  whose login cannot scan by itself.

## Upgrading

- Nothing to do. `AETHERRF_MCP` and `mcp.enabled` still work, and the latest change wins.

## Handoff

`task check` and `task ui:test` passed on Linux x86-64. No radio was connected, and no earlier test changed.
[Scenario Y](../docs/specs/SCENARIOS.md#y-connecting-an-agent-from-the-page) covers it. Claude Code 2.1.358
connected with the command that the page gives, and could not before agent access was turned on.

### Not verified

- The setups for LM Studio and VS Code, which follow the documentation of those programs.
- The page and Claude Code on Windows with Rancher Desktop.

### Open edge cases

- `last_used_at` is kept in memory, so a restart forgets it. The page says “Not since the station started”.
- A program that can only sign in with OAuth cannot connect.

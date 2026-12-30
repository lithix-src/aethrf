# Tools of your own for the local agent

## Added

- **Tools of your own**, under Settings, Models: an owner can connect MCP servers, also those that have only the older form, and
  other programs with web addresses. The local agent can then look things up there and do things there. See
  [Tools of your own](../docs/TOOL_SERVERS.md).
- Each tool is off until an owner turns it on: **After a click**, which sends exactly the call that is shown, once, or **By itself**.
  A tool that its server changes is off again.
- For each server, the owner says whether it gets general words only or also what was recorded, whether other logins can use it, and
  whether it may be on the internet. Serial numbers, codes of remotes and tokens are never sent.
- Over the API: `/v1/admin/tool-servers`, `calls` in an answer, `tool_server` in a source, `POST /v1/discussions/{id}/calls/{number}`,
  `discuss.tool_servers` in `/v1/me`, and the event `tool_server.changed`.

## Changed

- `answer` in `/v1/outputs` has a new revision, because an answer can hold what such a tool said.

## Upgrading

- Tokens that you type for such servers are in the file `tool-keys.json` next to the journal, and so also in a
  [backup](../docs/DEPLOYMENT.md#data).

## Handoff

Checked on 2026-12-30 in a cloud container, without a radio: lint, all packages and scenarios with the race detector, the document
samples, the example configuration and all 182 page tests. All passed. After the quicker reading of records and television was merged in,
the packages and scenarios that this change touches passed again. So they did after
the new look and hands free speech, with the page tests of the tools, the models and every screen size.

The code that connects was also tried with programs that are not ours: MCP's example server (`@modelcontextprotocol/server-everything`) over
Streamable HTTP and over SSE, and behind `supergateway` 4.5.0. Its 13 tools were listed, and text, sums, structured answers and a picture
came back as the documents say.

### Not verified

- A real model that uses such tools, and a program at home.
- A server on the internet, and one that signs in with OAuth, which is not supported.

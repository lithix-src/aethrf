// How to connect each kind of program to this station. Only text: the page sends none of it.

const bearer = (secret) => `Bearer ${secret}`;
const json = (value) => JSON.stringify(value, null, 2);
const quoted = (text) => `"${text}"`;

// A login with this right can ask the local agent. The answer is read from the discussion.
const asking = (at, secret, scopes) => (scopes.includes('discuss') ? `

# Ask the local agent. The id in the answer leads to what it says: docs/ASK_FROM_A_SERVICE.md
curl ${at}/v1/discussions -H ${quoted(`Authorization: ${bearer(secret)}`)} -H "Idempotency-Key: question-1" \\
  -d '{"question":"What stands out?"}'
curl "${at}/v1/discussions/ID?wait_seconds=20" -H ${quoted(`Authorization: ${bearer(secret)}`)}` : '');

// Each has a name, where its text belongs, and the text for one address and secret.
export const programs = [
  { id: 'claude', name: 'Claude Code', where: 'Run this in a terminal on the computer where Claude Code is.',
    text: (at, secret) => `claude mcp add --transport http aetherrf ${at}/mcp --header ${quoted(`Authorization: ${bearer(secret)}`)}` },
  { id: 'lmstudio', name: 'LM Studio', where: 'In LM Studio, open the Program tab, choose Install, then Edit mcp.json. If the file has servers already, add only the part “aetherrf”. Cursor reads the same format.',
    text: (at, secret) => json({ mcpServers: { aetherrf: { url: `${at}/mcp`, headers: { Authorization: bearer(secret) } } } }) },
  { id: 'vscode', name: 'VS Code', where: 'Put this in the file .vscode/mcp.json of your folder. Do not share that file: it holds the secret.',
    text: (at, secret) => json({ servers: { aetherrf: { type: 'http', url: `${at}/mcp`, headers: { Authorization: bearer(secret) } } } }) },
  { id: 'other', name: 'Another program', where: 'It must support MCP over Streamable HTTP, and let you set a header. A program that can only sign in with OAuth cannot connect.',
    text: (at, secret) => `Address:  ${at}/mcp\nHeader:   Authorization: ${bearer(secret)}` },
  { id: 'code', name: 'Your own code', where: 'The API needs no MCP. This asks the station how it is.',
    text: (at, secret, scopes) => `curl ${at}/v1/station -H ${quoted(`Authorization: ${bearer(secret)}`)}${asking(at, secret, scopes)}` },
];

// A system of agents keeps its secret, and gives each of its agents a grant.
export const system = (at, secret, recipe, scopes) => `Address of the station:  ${at}
Address for its agents:  ${at}/mcp
Secret of the system:    ${secret}

# For each run, ask for a grant. The agent uses the token from the answer, and never the secret.
curl ${at}/v1/grants -H ${quoted(`Authorization: ${bearer(secret)}`)} -H "Idempotency-Key: run-1-scout" \\
  -d '${JSON.stringify({ agent_id: 'scout', team_id: 'rf', run_id: 'run-1', scopes: ['observe', 'submit', 'cancel'], profiles: [recipe], ttl_seconds: 900, max_jobs: 2 })}'${asking(at, secret, scopes)}`;

export const slug = (name) => name.trim().toLowerCase().replace(/[^a-z0-9_-]+/g, '-').replace(/^-+|-+$/g, '');

// This computer's own address works for nobody else.
export const onlyHere = (host) => /^(localhost|127\.|\[::1\])/.test(host);

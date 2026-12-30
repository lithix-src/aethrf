// The form for one tool server: where it is, how it is spoken to, and what it may get. Nothing is
// contacted before the button is pressed. The token is sent once and never comes back.
import { h, region } from '../lib/dom.js';
import { get, post, replace } from '../lib/api.js';
import { alarm, button, choice, select, toggle } from './fields.js';

export const path = '/v1/admin/tool-servers';
const kinds = [['mcp', 'MCP'], ['mcp_sse', 'MCP, older form (SSE)'], ['http', 'Something else with web addresses']];
const where = { mcp: 'http://192.168.1.20:9000/mcp', mcp_sse: 'http://192.168.1.20:9000/sse', http: 'http://192.168.1.20:8123/api' };
const example = [{ name: 'read_state', description: 'Reads the state of one device, by its ID.', method: 'GET', path: '/states/{id}', parameters: [{ name: 'id', in: 'path', type: 'string', required: true }] }];
const slug = (title) => title.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 28).replace(/-+$/, '') || 'tools';

// name is the short name of a new server, which no other one has.
function name(title, taken) {
  const plain = slug(title);
  let out = plain;
  for (let n = 2; taken.includes(out); n += 1) out = `${plain}-${n}`;
  return out;
}

// form calls done with the server when it is saved and was looked at. old is absent for a new one.
export function form(old, done, cancel) {
  let kind = old?.kind || 'mcp';
  let shares = old?.shares || 'words';
  const on = { allow_public: old?.allow_public || false, everyone: old?.everyone || false };
  let busy = false;
  let problem = '';
  const text = (props) => h('input', { type: 'text', autocapitalize: 'off', spellcheck: 'false', autocomplete: 'off', ...props });
  const title = text({ maxlength: 60, value: old?.title || '', placeholder: 'Such as Workshop', autocapitalize: 'sentences' });
  const url = text({ maxlength: 300, value: old?.url || '', placeholder: where[kind] });
  const token = text({ type: 'password', autocomplete: 'new-password', maxlength: 4000, placeholder: old?.has_token ? 'Set. Leave empty to keep it' : 'Leave empty if it needs none' });
  const header = text({ maxlength: 60, value: old?.token_header || '', placeholder: 'Authorization, with Bearer' });
  const operations = h('textarea', { rows: 10, spellcheck: 'false', class: 'mono', 'aria-label': 'What it can do, as JSON' }, JSON.stringify(old?.operations || example, null, 2));
  const field = (label, input) => h('label', { class: 'field' }, h('span', {}, label), input);
  const flip = (key, label, about) => h('div', {}, toggle(label, on[key], (next) => { on[key] = next; parts.update(); }), h('p', { class: 'dim small' }, about));

  async function save() {
    if (busy) return;
    problem = '';
    const body = { title: title.value.trim(), kind, url: url.value.trim(), shares, ...on };
    if (!body.title || !body.url) problem = 'It needs a name and an address.';
    if (token.value.trim()) body.token = token.value.trim();
    if (header.value.trim()) body.token_header = header.value.trim();
    if (kind === 'http' && !problem) try { body.operations = JSON.parse(operations.value); } catch { problem = 'What it can do is not valid JSON.'; }
    if (problem) { foot.update(); return; }
    busy = true;
    foot.update();
    try {
      const at = `${path}/${old?.name || name(body.title, (await get(path)).tool_servers.map((s) => s.name))}`;
      await replace(at, body);
      token.value = '';
      done(await post(`${at}/look`));
    } catch (err) { problem = err.message; }
    busy = false;
    foot.update();
  }

  const parts = region({ class: 'stack' }, () => [kind, shares, on.allow_public, on.everyone], () => [
    kind === 'http' && h('div', { class: 'stack' }, field('What it can do, as JSON', operations), h('p', { class: 'dim small' }, 'Each entry is one request, with a description that tells the model when to use it. The names in braces are filled in by the model. docs/TOOL_SERVERS.md explains every field.')),
    h('div', {}, h('p', {}, 'What may be sent there'), choice('What may be sent there', [{ value: 'words', label: 'General words' }, { value: 'records', label: 'Also what was recorded' }], shares, (v) => { shares = v; parts.update(); }),
      h('p', { class: 'dim small' }, shares === 'words' ? 'A few words per value, as in a search. No positions and no long texts.' : 'Also long texts, positions and figures. Choose this for programs of your own.', ' Serial numbers, codes of remotes and tokens are never sent.')),
    flip('everyone', 'For everyone who may ask', 'Off: only when an owner asks. On: also for the questions of other logins, who then see what it answers.'),
    flip('allow_public', 'It may be on the internet', 'Off: only this computer and private networks. On: anywhere, with https. What is sent then leaves your network.')]);
  const foot = region({ class: 'stack' }, () => [busy, problem], () => [problem && alarm(problem),
    h('div', { class: 'actions' }, button(busy ? 'Looking' : 'Save and look at its tools', save, { tone: 'primary', disabled: busy }), button('Cancel', cancel, { disabled: busy }))]);

  return h('div', { class: 'stack', 'data-testid': 'tool-form', role: 'group', 'aria-label': old ? `Change ${old.title}` : 'Connect a tool server' },
    field('Name', title), select('How it is reached', kinds, kind, (v) => { kind = v; url.placeholder = where[v]; parts.update(); }), field('Address', url),
    h('p', { class: 'dim small' }, 'If the station runs in Docker, a program on the same computer is at host.docker.internal.'),
    field('Token', token), h('details', {}, h('summary', {}, 'The token goes into a header of its own'), field('Name of the header', header)), parts, foot);
}

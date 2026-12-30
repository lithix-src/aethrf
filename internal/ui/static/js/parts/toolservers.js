// "Tools of your own": programs that an owner connected for the local agent. Opening this card connects
// to nothing. Every tool is off until an owner turns it on.
import { h, region, swap } from '../lib/dom.js';
import { get, post, remove, replace } from '../lib/api.js';
import { plural, when } from '../lib/format.js';
import { isOwner } from '../lib/store.js';
import { alarm, badge, button, card, confirm, facts, note, select } from './fields.js';
import { form, path } from './toolform.js';

export const loadTools = () => get(path).then((r) => r.tool_servers);

const uses = [['off', 'Off'], ['ask', 'After a click'], ['itself', 'By itself']];
const kinds = { mcp: 'MCP', mcp_sse: 'MCP, older form', http: 'Web addresses' };

export function toolServers(all) {
  let editing = ''; // The name of a server, or 'new'.
  let busy = '';
  const problem = h('div', {});
  const count = () => all.reduce((n, s) => n + s.tools.filter((t) => t.use !== 'off').length, 0);
  const mark = region({}, () => [count(), all.length], () => badge(count() ? 'data' : '', count() ? `${count()} on` : all.length ? 'All off' : 'None'));
  const list = region({ class: 'stack' }, () => [all, editing, busy], () => [
    h('p', { class: 'soft' }, 'Connect MCP servers and other programs of your own, and the local agent can work with them while it answers.'),
    all.map((s) => (editing === s.name ? form(s, saved, close) : server(s))),
    editing === 'new' ? form(null, saved, close) : isOwner() && all.length < 10 && h('div', { class: 'actions' }, button('Connect a tool server', () => edit('new'), { tone: all.length ? '' : 'primary', mark: 'plus' })),
    h('p', { class: 'dim small' }, 'After an answer from such a tool, the agent starts no scan by itself in that discussion. A call that needs your click is sent once, exactly as you see it.'),
    !isOwner() && h('p', { class: 'dim small' }, 'Only an owner can change this.')]);
  const draw = () => { mark.update(); list.update(); };
  const edit = (name) => { editing = name; swap(problem); draw(); };
  const close = () => edit('');
  const put = (s) => { all = [...all.filter((x) => x.name !== s.name), s].sort((a, b) => a.name.localeCompare(b.name)); };
  const saved = (s) => { put(s); close(); };

  async function attempt(name, work) {
    busy = name;
    draw();
    try { await work(); swap(problem); } catch (err) { swap(problem, alarm(err.message)); }
    busy = '';
    draw();
  }
  const look = (s) => attempt(s.name, async () => put(await post(`${path}/${s.name}/look`)));
  const use = (s, tool, to) => attempt('', async () => put(await replace(`${path}/${s.name}/tools`, { tools: s.tools.map((t) => ({ name: t.name, use: t.name === tool ? to : t.use })) })));
  async function forget(s) {
    if (!await confirm(`Forget ${s.title}?`, 'The station forgets its address, its token and which tools were on. What it answered stays with the discussions.', 'Forget it')) return;
    await attempt(s.name, async () => { await remove(`${path}/${s.name}`); all = all.filter((x) => x.name !== s.name); });
  }

  const tool = (s, t) => h('li', { 'data-testid': 'own-tool', 'data-use': t.use }, h('div', {}, h('strong', {}, t.title),
    t.changed && h('p', { class: 'warn small' }, 'It changed since you turned it on, so it is off. Read it again.'),
    h('p', { class: 'soft small clip' }, t.description || 'It has no description.'),
    h('p', { class: 'dim small' }, t.says_it_only_reads ? 'It says that it only reads.' : 'It may change something.'),
    h('details', {}, h('summary', {}, 'What the model is told'), h('pre', { class: 'given', tabindex: '0' }, `${t.name}\n${t.description}\n\n${JSON.stringify(t.parameters, null, 2)}`))),
  select(`Use ${t.title}`, uses, t.use, (to) => use(s, t.name, to), { disabled: !isOwner() || busy !== '' }));

  const server = (s) => h('section', { class: 'stack own-server', 'data-testid': 'tool-server', 'aria-label': s.title }, h('h3', {}, s.title),
    facts([['Address', h('span', { class: 'mono' }, s.url)], ['Reached by', kinds[s.kind]], ['Gets', s.shares === 'words' ? 'General words' : 'Also what was recorded'], ['For', s.everyone ? 'Everyone who may ask' : 'Owners'],
      ['Token', s.has_token ? 'Set, never shown' : 'None'], s.allow_public && ['On the internet', 'Allowed', 'warn'], s.looked_at && ['Looked at', when(s.looked_at, true)]]),
    s.problem && note(s.problem.detail, s.problem.advice || '', 'warn', 'warn'),
    s.tools.length > 0 ? h('ul', { class: 'list own-tools' }, s.tools.map((t) => tool(s, t))) : !s.problem && h('p', { class: 'soft' }, s.looked_at ? 'It has no tools.' : 'Look at its tools, and turn on those that you want.'),
    s.left_out && h('p', { class: 'dim small' }, `Left out: ${plural(s.left_out, 'tool')} with descriptions that are too long for a model, or beyond 100.`),
    isOwner() && h('div', { class: 'actions' }, button(busy === s.name ? 'Looking' : 'Look again', () => look(s), { disabled: busy !== '' }), button('Change', () => edit(s.name)), button('Forget', () => forget(s), { tone: 'quiet-danger', 'aria-label': `Forget ${s.title}` })));

  return card({ is: 'set', 'data-testid': 'tool-servers' }, h('details', {}, h('summary', {}, h('h2', {}, 'Tools of your own'), mark), h('div', { class: 'stack' }, list, problem)));
}

// "Agents": from nothing to a connected agent on one screen. Looking at it changes nothing.
import { h, region, swap } from '../lib/dom.js';
import { onlyHere, programs, slug, system } from '../lib/agents.js';
import { post, replace } from '../lib/api.js';
import { can, isOwner, refresh, state } from '../lib/store.js';
import { asksToo, locatesToo, reportsToo, clients, lately, levelPicks, permissions, pick } from '../parts/access.js';
import { alarm, badge, button, card, choice, confirm, copy, link, note, page } from '../parts/fields.js';

const things = [
  ['standalone', 'An agent program', 'Such as Claude Code, LM Studio, or your own program. It reads and scans with a login.'],
  ['model', 'A model', 'Such as one in Ollama or vLLM. It answers when it is asked, and connects to nothing by itself.'],
  ['broker', 'A system of agents', 'Such as Mycelis with Soma. It starts many agents and gives each one a short permission of its own.'],
];

const access = () => Boolean(state.config?.network.mcp);
const agents = () => state.clients.filter((c) => c.kind !== 'owner');
const step = (number, title, ...rest) => h('header', {}, h('h2', {}, `${number}. ${title}`), rest);

function accessCard(problem) {
  const turn = async (mcp) => {
    if (!mcp && !await confirm('Turn off agent access?', 'Agents lose their connection at once. Their logins stay, and other programs can still use the API.', 'Turn off')) return;
    try { await replace('/v1/admin/agent-access', { mcp }); swap(problem); await refresh(); } catch (err) { swap(problem, alarm(err.message)); }
  };
  return region({}, access, () => card({ is: 'set', 'data-testid': 'agent-access' }, step(2, 'Let agents connect', badge(access() ? 'good' : '', access() ? 'On' : 'Off')),
    h('p', { class: 'soft' }, access() ? 'Agents with a login can connect. Nobody can without one.' : 'The station refuses every agent until you turn this on. It stays on, also after a restart. An agent still needs a login.'),
    h('div', { class: 'actions' }, access() ? button('Turn off', () => turn(false)) : button('Turn on agent access', () => turn(true), { tone: 'primary' }))));
}

function setupCard(made, done) {
  const at = location.origin;
  const text = h('pre', { class: 'secret', 'data-testid': 'setup-text' });
  const where = h('p', { class: 'soft' });
  const show = (id) => {
    const p = programs.find((one) => one.id === id);
    swap(where, p.where);
    swap(text, p.text(at, made.secret, made.scopes));
  };
  const single = made.kind === 'standalone';
  if (single) show(programs[0].id);
  else {
    swap(where, 'Give the first and third line to the system. How it asks for a permission for each agent is below.');
    swap(text, system(at, made.secret, made.profiles.find((p) => p !== 'finder') || 'fm_baseline', made.scopes));
  }
  const used = () => state.clients.find((c) => c.id === made.id)?.last_used_at;
  const status = region({ 'data-testid': 'agent-state', role: 'status' }, () => [Boolean(used()), access()], () => {
    if (used()) return note(`${made.name} is connected`, single ? 'Now ask it something, such as “What is the status of the radio station?”' : 'It used its login. Its agents appear under Settings, Access & agents, as soon as they have a grant.', 'good', 'check');
    if (!access()) return note('Agent access is off', 'Turn it on in step 2. Until then only your own code can connect, through the API.', 'warn', 'warn');
    return note(`Waiting for ${made.name}`, 'This changes by itself when it connects. Some programs connect only after a restart, or when you first ask something.');
  });
  return { status, el: card({ is: 'set', 'data-testid': 'agent-setup' }, step(4, `Set up ${made.name}`),
    note('Copy this now', 'It holds the secret of the login, which is shown only once. Whoever has it can use the login.', 'warn', 'lock'),
    single && choice('Program', programs.map((p) => ({ value: p.id, label: p.name })), programs[0].id, show, { class: 'choice wrap' }),
    where, text, h('div', { class: 'actions' }, copy(() => text.textContent), button('Done', done)),
    onlyHere(location.hostname) && h('p', { class: 'dim small' }, 'This address works only for programs on this computer. One in a container or on another computer needs a tunnel or an encrypted port: docs/CLIENTS.md says how.'),
    status) };
}

function loginCard(kind, made, problem) {
  const want = { level: 'operate' };
  const finder = h('input', { type: 'checkbox' });
  const asks = h('input', { type: 'checkbox' });
  const locates = h('input', { type: 'checkbox' });
  const reports = h('input', { type: 'checkbox' });
  const name = h('input', { type: 'text', required: true, maxlength: 63, autocomplete: 'off', placeholder: 'my-agent' });
  const picks = levelPicks(want.level, (level) => { want.level = level; });
  const everything = () => { want.level = 'full'; picks.querySelector('[value="full"]').checked = true; finder.checked = true; };
  const submit = async (event) => {
    event.preventDefault();
    try {
      const login = await post('/v1/admin/clients', { name: slug(name.value), kind, ...permissions(want.level, finder.checked, asks.checked, locates.checked, reports.checked) });
      name.value = '';
      swap(problem);
      await refresh();
      made(login);
    } catch (err) { swap(problem, alarm(err.message)); }
  };
  return card({ is: 'set' }, step(3, 'Give it a login', button('Allow everything', everything)), h('form', { class: 'stack', onsubmit: submit },
    h('label', { class: 'field' }, h('span', {}, 'Name'), name), h('p', { class: 'label' }, 'What it may do'), picks,
    h('label', { class: 'check' }, finder, 'It may also scan everything in the finder, such as aircraft and ships.'),
    h('label', { class: 'check' }, asks, asksToo),
    h('label', { class: 'check' }, locates, locatesToo),
    h('label', { class: 'check' }, reports, reportsToo),
    h('p', { class: 'dim small' }, 'No agent can add logins, use the emergency stop or go live. You can revoke a login at any time.'),
    h('div', { class: 'actions' }, h('button', { class: 'button primary' }, 'Create login'))));
}

const modelCard = () => card({ is: 'set', 'data-testid': 'use-model' }, step(2, 'Let the station connect to it'),
  h('p', {}, 'A model in Ollama, LM Studio or vLLM needs no login. It is the other way round: you tell the station where the model is.'),
  h('p', { class: 'soft' }, 'If you want your model to use the station by itself, you also need a program that runs it as an agent. LM Studio can do that. Then choose “An agent program” above.'),
  h('p', { class: 'soft' }, 'Once it is connected, you can ask it about what the station records, at the top of the first page.'),
  h('div', { class: 'actions' }, link('#/settings/models', 'Connect a model', 'primary', 'link')));

export async function render() {
  const problem = h('div', {});
  const regions = [];
  const flow = h('div', { class: 'stack' });
  const list = region({}, () => lately(agents()), () => clients(problem, agents(), 'No agent has a login yet.'));
  const el = h('div', {}, page(`Agents / ${state.station.station_id}`, 'Connect an agent'));
  if (!isOwner()) el.append(h('div', { class: 'stack' }, note('Only the owner can connect an agent', 'Open the page with the owner’s link, which “task ui” prints on the station.', '', 'lock')));

  function start(kind) {
    regions.length = 0;
    swap(problem);
    if (kind === 'model') { swap(flow, modelCard()); return; }
    const allow = accessCard(problem);
    regions.push(allow);
    const last = h('div', {});
    const login = loginCard(kind, (made) => {
      const setup = setupCard(made, () => { regions.length = 1; swap(last); });
      regions.splice(1, 1, setup.status);
      swap(last, setup.el);
      last.scrollIntoView({ block: 'nearest' });
    }, problem);
    swap(flow, allow, login, last);
  }

  if (isOwner()) {
    start('standalone');
    el.append(h('div', { class: 'stack' }, card({ is: ['act', 'Choose'] }, step(1, 'What do you have?'), pick('thing', things, 'standalone', start)), problem, flow));
  }
  if (can('audit')) {
    el.append(card({ is: 'station', class: 'after' }, h('header', {}, h('h2', {}, 'Agents and programs with a login'), link('#/settings/access', 'All logins and grants', 'quiet')), list));
  }
  return { el, update: () => { list.update(); for (const r of regions) r.update(); } };
}

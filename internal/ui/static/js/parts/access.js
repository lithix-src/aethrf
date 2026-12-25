// Who may use this station: logins for programs and agent systems, and what they gave to
// their agents.
import { h, region, swap, ticking } from '../lib/dom.js';
import { countdown, plural } from '../lib/format.js';
import { post } from '../lib/api.js';
import { isOwner, now, refresh, state, title } from '../lib/store.js';
import { alarm, badge, button, card, confirm, note, toggle } from './fields.js';

const levels = {
  read: ['Read', 'See readings, history and coverage.'], operate: ['Operate', 'Also start and stop its own scans.'],
  manage: ['Manage', 'Also change schedules, recipes and how long data is kept, and see everything.'], full: ['Full', 'Everything a login can be given, with manual radio settings.'],
};
const kinds = [['broker', 'Agent system', 'Gives its agents short, limited grants. It never scans by itself.'], ['standalone', 'Program or single agent', 'Reads and scans by itself.']];

function pick(name, options, chosen, change) {
  return h('div', { class: 'picks', role: 'radiogroup', 'aria-label': name }, options.map(([value, label, text]) => h('label', { class: 'pick' }, h('strong', {}, label),
    h('input', { type: 'radio', name, checked: value === chosen, onchange: () => change(value) }), h('span', { class: 'small' }, text))));
}

const connections = () => card({ 'data-testid': 'connections' }, h('header', {}, h('h2', {}, 'Agent connections'), badge('', 'Off')),
  h('div', { class: 'setting' }, h('p', { class: 'soft' }, 'Let this station connect to agent systems and models of your choice, also ones you host yourself. The station never needs one.'), toggle('Agent connections', false, () => {}, { hidden: true, disabled: true })),
  note('Not available yet', 'This version cannot connect out to an agent system. An agent system can already connect to the station: add a login for it below.'));

function enroll(problem) {
  const want = { kind: 'broker', level: 'operate' };
  const finder = h('input', { type: 'checkbox' });
  const name = h('input', { type: 'text', required: true, maxlength: 63, autocomplete: 'off', placeholder: 'home-agents' });
  const result = h('div', {});
  const submit = async (event) => {
    event.preventDefault();
    try {
      const made = await post('/v1/admin/clients', { name: name.value.trim().toLowerCase().replace(/[^a-z0-9_-]+/g, '-'), ...want, ...(finder.checked && { profiles: [...state.profiles.map((p) => p.id), 'finder'] }) });
      name.value = '';
      swap(problem);
      swap(result, h('div', { class: 'note good' }, h('div', {}, h('strong', {}, `Login for ${made.name}. Copy it now: it is shown only once.`), h('div', { class: 'secret', 'data-testid': 'secret' }, made.secret),
        h('div', { class: 'actions' }, button('Copy', (e) => navigator.clipboard.writeText(made.secret).then(() => { e.target.textContent = 'Copied'; }, () => { e.target.textContent = 'Select the text to copy it'; })), button('Done', () => swap(result))))));
      await refresh();
    } catch (err) { swap(problem, alarm(err.message)); }
  };
  return card({}, h('h2', {}, 'Add a login'), h('form', { class: 'stack', onsubmit: submit }, h('label', { class: 'field' }, h('span', {}, 'Name'), name),
    h('p', { class: 'label' }, 'What connects'), pick('kind', kinds, want.kind, (v) => { want.kind = v; }), h('p', { class: 'label' }, 'What it may do'),
    pick('level', state.levels.map((l) => [l.level, ...levels[l.level]]), want.level, (v) => { want.level = v; }),
    h('label', { class: 'check' }, finder, 'It may also scan everything in the finder, from 1 MHz to 6 GHz.'),
    h('p', { class: 'dim small' }, 'No login can add or remove logins, or use the emergency stop. That stays with you. It may use every recipe the station has today.'),
    h('div', { class: 'actions' }, h('button', { class: 'button primary' }, 'Add login'))), result);
}

const act = (problem, what, text, path) => async () => {
  if (!await confirm(what, text, 'Revoke now')) return;
  try { await post(path); swap(problem); await refresh(); } catch (err) { swap(problem, alarm(err.message)); }
};

const scopes = (list) => h('span', { class: 'mono small' }, list.join(', '));
const kindOf = { broker: 'Agent system', standalone: 'Program', owner: 'Owner' };

function clients(problem) {
  const active = state.clients.filter((c) => c.state === 'active');
  if (!active.length) return h('p', { class: 'soft' }, 'No login exists.');
  return h('div', { class: 'scroll' }, h('table', {}, h('thead', {}, h('tr', { class: 'label' }, ['Name', 'Kind', 'May', ''].map((t) => h('th', {}, t)))), h('tbody', {}, active.map((c) => h('tr', { 'data-testid': 'client' },
    h('td', {}, h('strong', {}, c.name)), h('td', { class: 'soft' }, kindOf[c.kind]), h('td', {}, c.kind === 'owner' ? 'Everything' : c.level ? badge('data', c.level) : scopes(c.scopes)),
    h('td', {}, c.id === state.me.client_id ? badge('good', 'This login') : isOwner() && button('Revoke', act(problem, `Revoke ${c.name}?`, 'It is signed out at once. Its scans and everything it gave to agents stop too.', `/v1/admin/clients/${c.id}/revoke`))))))));
}

function grants(problem) {
  const order = { active: 0, exhausted: 1 };
  const list = [...state.grants].sort((a, b) => (order[a.state] ?? 2) - (order[b.state] ?? 2)).slice(0, 30);
  if (!list.length) return h('p', { class: 'soft' }, 'No agent holds a grant. An agent system creates them for its agents.');
  const live = (g) => g.state === 'active' || g.state === 'exhausted';
  return h('div', { class: 'scroll' }, h('table', {}, h('thead', {}, h('tr', { class: 'label' }, ['Agent and run', 'Recipes', 'May', 'Scans', 'Ends in', ''].map((t) => h('th', {}, t)))), h('tbody', {}, list.map((g) => h('tr', { 'data-testid': 'grant' },
    h('td', {}, h('strong', {}, g.agent_id), h('div', { class: 'soft small' }, `${g.run_id} · team ${g.team_id}`)), h('td', {}, g.profiles.map((p) => h('div', { title: title(p), class: 'mono small' }, p))), h('td', {}, scopes(g.scopes)), h('td', { class: 'mono' }, `${g.jobs_used} of ${g.max_jobs}`),
    h('td', { class: 'mono' }, live(g) ? ticking(() => countdown(Date.parse(g.expires_at) - now())) : '–'),
    h('td', {}, h('div', { class: 'actions end' }, badge(g.state === 'active' ? 'good' : '', g.state), live(g) && isOwner() && button('Revoke', act(problem, `Revoke the grant of ${g.agent_id}?`, `Run ${g.run_id} loses access at once. Its waiting scans are cancelled and a running one is stopped.`, `/v1/grants/${g.id}/revoke`)))))))));
}

export function access() {
  const problem = h('div', {});
  const logins = region({}, () => state.clients, () => clients(problem));
  const given = region({}, () => state.grants, () => grants(problem));
  const count = region({}, () => state.grants.filter((g) => g.state === 'active').length, () => badge('', plural(state.grants.filter((g) => g.state === 'active').length, 'active grant')));
  const net = state.config.network;
  const el = h('div', { class: 'stack' }, problem, connections(),
    card({}, h('header', {}, h('h2', {}, 'Logins'), badge('', net.open ? `Network port ${net.listen}` : 'Network port closed')), logins,
      h('p', { class: 'dim small' }, net.open && /^(127\.|localhost|\[::1\])/.test(net.listen) ? 'The port answers only on this computer.' : 'Every request needs a login.')),
    isOwner() ? enroll(problem) : note('', 'Only the owner can add or revoke logins.', '', 'lock'),
    card({}, h('header', {}, h('h2', {}, 'Agent grants'), count), given));
  return { el, update: () => [logins, given, count].forEach((r) => r.update()) };
}

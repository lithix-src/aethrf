// Who may use this station: logins for programs and agent systems, and what they gave to
// their agents.
import { slug } from '../lib/agents.js';
import { h, region, swap, ticking } from '../lib/dom.js';
import { countdown, plural, when } from '../lib/format.js';
import { post } from '../lib/api.js';
import { isOwner, now, refresh, state, title } from '../lib/store.js';
import { alarm, badge, button, card, confirm, copy, link, note, table } from './fields.js';

const levels = {
  read: ['Read', 'See readings, history and coverage.'], operate: ['Operate', 'Also start and stop its own scans.'],
  manage: ['Manage', 'Also change schedules and recipes, and see everything.'], full: ['Full', 'Everything a login can be given, with manual radio settings.'],
};
const kinds = [['standalone', 'Program or single agent', 'Reads and scans by itself.'], ['broker', 'Agent system', 'Gives its agents short, limited grants. It never scans by itself.']];

export function pick(name, options, chosen, change) {
  return h('div', { class: 'picks', role: 'radiogroup', 'aria-label': name }, options.map(([value, label, text]) => h('label', { class: 'pick' }, h('strong', {}, label),
    h('input', { type: 'radio', name, value, checked: value === chosen, onchange: () => change(value) }), h('span', { class: 'small' }, text))));
}

export const levelPicks = (chosen, change) => pick('level', state.levels.map((l) => [l.level, ...levels[l.level]]), chosen, change);

// permissions is what the form asks for a login: a level, or its scopes if the login may also
// ask the owner's model know where we are or report as a source, which no level includes. All of the finder is a list of recipes.
export const permissions = (level, finder, asks, locates, reports) => ({
  ...(asks || locates || reports ? { scopes: [...state.levels.find((l) => l.level === level).scopes, ...(asks ? ['discuss'] : []), ...(locates ? ['locate'] : []), ...(reports ? ['report'] : [])] } : { level }),
  profiles: [...state.profiles.map((p) => p.id), ...(finder ? ['finder'] : [])],
});

export const asksToo = 'It may also ask the local agent, the model that you connect. With Operate or more it can let that agent scan.';
export const reportsToo = 'It may also report what it finds itself, as another source beside the station’s radios. For a phone, or a program of yours.';
export const locatesToo = 'It may also know where we are, if someone shares that on the map. Off is best for anything that you do not trust with that.';

const connections = (models) => card({ is: 'station', 'data-testid': 'connections' }, h('header', {}, h('h2', {}, 'Connections from the station'), badge(models.length ? 'data' : '', models.length ? plural(models.length, 'model') : 'Off')),
  h('p', { class: 'soft' }, 'The station can connect to a model that you run yourself. It never needs one. Agents connect the other way round, with a login: Agents has the steps.'),
  h('div', { class: 'actions' }, link('#/settings/models', 'Models', '', 'link'), link('#/agents', 'Connect an agent', '', 'agent')));

function enroll(problem) {
  const want = { kind: 'standalone', level: 'operate' };
  const finder = h('input', { type: 'checkbox' });
  const asks = h('input', { type: 'checkbox' });
  const locates = h('input', { type: 'checkbox' });
  const reports = h('input', { type: 'checkbox' });
  const name = h('input', { type: 'text', required: true, maxlength: 63, autocomplete: 'off', placeholder: 'home-agents' });
  const result = h('div', {});
  const submit = async (event) => {
    event.preventDefault();
    try {
      const made = await post('/v1/admin/clients', { name: slug(name.value), kind: want.kind, ...permissions(want.level, finder.checked, asks.checked, locates.checked, reports.checked) });
      name.value = '';
      swap(problem);
      swap(result, h('div', { class: 'note good' }, h('div', {}, h('strong', {}, `Login for ${made.name}. Copy it now: it is shown only once.`), h('div', { class: 'secret', 'data-testid': 'secret' }, made.secret),
        h('div', { class: 'actions' }, copy(() => made.secret), button('Done', () => swap(result))))));
      await refresh();
    } catch (err) { swap(problem, alarm(err.message)); }
  };
  return card({ is: 'set' }, h('h2', {}, 'Add a login'), h('form', { class: 'stack', onsubmit: submit }, h('label', { class: 'field' }, h('span', {}, 'Name'), name),
    h('p', { class: 'label' }, 'What connects'), pick('kind', kinds, want.kind, (v) => { want.kind = v; }), h('p', { class: 'label' }, 'What it may do'),
    levelPicks(want.level, (v) => { want.level = v; }),
    h('label', { class: 'check' }, finder, 'It may also scan everything in the finder, from 1 MHz to 6 GHz.'),
    h('label', { class: 'check' }, asks, asksToo),
    h('label', { class: 'check' }, locates, locatesToo),
    h('label', { class: 'check' }, reports, reportsToo),
    h('p', { class: 'dim small' }, 'No login can add or remove logins, or use the emergency stop. That stays with you. It may use every recipe the station has today.'),
    h('div', { class: 'actions' }, h('button', { class: 'button primary' }, 'Add login'))), result);
}

const act = (problem, what, text, path) => async () => {
  if (!await confirm(what, text, 'Revoke now')) return;
  try { await post(path); swap(problem); await refresh(); } catch (err) { swap(problem, alarm(err.message)); }
};

const scopes = (list) => h('span', { class: 'mono small' }, list.join(', '));
const kindOf = { broker: 'Agent system', standalone: 'Program', owner: 'Owner' };

// lately is what the table shows, so that it is drawn anew only when that changes.
export const lately = (list) => list.map((c) => [c.id, c.state, c.last_used_at && when(c.last_used_at)]);

export function clients(problem, list = state.clients, none = 'No login exists.') {
  const active = list.filter((c) => c.state === 'active');
  if (!active.length) return h('p', { class: 'soft' }, none);
  return table(['Name', 'Kind', 'May', 'Last used', ''], active.map((c) => h('tr', { 'data-testid': 'client' },
    h('td', {}, h('strong', {}, c.name)), h('td', { class: 'soft' }, kindOf[c.kind]), h('td', {}, c.kind === 'owner' ? 'Everything' : c.level ? badge('data', c.level) : scopes(c.scopes)),
    h('td', { class: 'soft' }, c.last_used_at ? when(c.last_used_at) : 'Not since the station started'),
    h('td', {}, c.id === state.me.client_id ? badge('good', 'This login') : isOwner() && button('Revoke', act(problem, `Revoke ${c.name}?`, 'It is signed out at once. Its scans and everything it gave to agents stop too.', `/v1/admin/clients/${c.id}/revoke`))))), { class: 'one-line' });
}

function grants(problem) {
  const order = { active: 0, exhausted: 1 };
  const list = [...state.grants].sort((a, b) => (order[a.state] ?? 2) - (order[b.state] ?? 2)).slice(0, 30);
  if (!list.length) return h('p', { class: 'soft' }, 'No agent holds a grant. An agent system creates them for its agents.');
  const live = (g) => g.state === 'active' || g.state === 'exhausted';
  return table(['Agent and run', 'Recipes', 'May', 'Scans', 'Ends in', ''], list.map((g) => h('tr', { 'data-testid': 'grant' },
    h('td', {}, h('strong', {}, g.agent_id), h('div', { class: 'soft small' }, `${g.run_id} · team ${g.team_id}`)), h('td', {}, g.profiles.map((p) => h('div', { title: title(p), class: 'mono small' }, p))), h('td', {}, scopes(g.scopes)), h('td', { class: 'mono' }, `${g.jobs_used} of ${g.max_jobs}`),
    h('td', { class: 'mono' }, live(g) ? ticking(() => countdown(Date.parse(g.expires_at) - now())) : '–'),
    h('td', {}, h('div', { class: 'actions end' }, badge(g.state === 'active' ? 'good' : '', g.state), live(g) && isOwner() && button('Revoke', act(problem, `Revoke the grant of ${g.agent_id}?`, `Run ${g.run_id} loses access at once. Its waiting scans are cancelled and a running one is stopped.`, `/v1/grants/${g.id}/revoke`)))))));
}

export function access(models) {
  const problem = h('div', {});
  const logins = region({}, () => lately(state.clients), () => clients(problem));
  const given = region({}, () => state.grants, () => grants(problem));
  const count = region({}, () => state.grants.filter((g) => g.state === 'active').length, () => badge('', plural(state.grants.filter((g) => g.state === 'active').length, 'active grant')));
  const net = state.config.network;
  const el = h('div', { class: 'stack' }, problem, connections(models),
    card({ is: 'station' }, h('header', {}, h('h2', {}, 'Logins'), badge('', net.open ? `Network port ${net.listen}` : 'Network port closed')), logins,
      h('p', { class: 'dim small' }, net.open && /^(127\.|localhost|\[::1\])/.test(net.listen) ? 'The port answers only on this computer.' : 'Every request needs a login.')),
    isOwner() ? enroll(problem) : note('', 'Only the owner can add or revoke logins.', '', 'lock'),
    card({ is: 'station' }, h('header', {}, h('h2', {}, 'Agent grants'), count), given));
  return { el, update: () => [logins, given, count].forEach((r) => r.update()) };
}

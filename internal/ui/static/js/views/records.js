// Every stored observation, newest first.
import { h, swap } from '../lib/dom.js';
import { db, megahertz, when, zone } from '../lib/format.js';
import { get } from '../lib/api.js';
import { who } from '../lib/people.js';
import { profile, simulated, state } from '../lib/store.js';
import { alarm, badge, button, card, link, page, select } from '../parts/fields.js';

const PAGE = 50;

// origin finds out who asked for an observation. A caller who may not see the job gets null.
export async function origin(o) {
  if (o.duty_id) return { name: 'Standing duty', detail: o.duty_id, kind: 'duty' };
  try { return who(await get(`/v1/jobs/${o.job_id}`)); } catch { return null; }
}

export async function render({ query, go }) {
  const recipe = query.get('recipe') || '';
  const rows = h('tbody', {});
  const problem = h('div', {});
  const older = button('Show older', () => more());
  let token;

  async function more() {
    older.disabled = true;
    try {
      const found = await get('/v1/observations', { profile_id: recipe, limit: PAGE, page_token: token });
      const by = await Promise.all(found.observations.map(origin));
      token = found.next_page_token;
      rows.append(...found.observations.map((o, i) => row(o, by[i], go)));
      older.hidden = !token;
    } catch (err) {
      swap(problem, alarm(err.message));
    }
    older.disabled = false;
  }
  await more();
  const table = rows.children.length ? h('div', { class: 'scroll' }, h('table', {}, h('thead', {}, h('tr', { class: 'label' }, [`Time (${zone()})`, 'Recipe', 'Requested by', 'Strongest', ''].map((t) => h('th', {}, t)))), rows))
    : h('p', { class: 'soft' }, 'No observation is stored yet. The first sweep will appear here.');
  return {
    el: h('div', {}, page('Records / evidence', 'Stored observations', state.profiles.length > 1 && select('Recipe', [['', 'All recipes'], ...state.profiles.map((p) => [p.id, p.title || p.id])], recipe, (id) => go(`/records${id ? `?recipe=${id}` : ''}`)), link('#/history', 'History', '', 'history')),
      card({}, table, problem, h('div', { class: 'actions' }, older))),
  };
}

function row(o, by, go) {
  const name = o.profile.title || profile(o.profile.id)?.title || o.profile.id;
  return h('tr', { class: 'go', 'data-testid': 'record', onclick: () => go(`/record/${o.id}`) },
    h('td', { class: 'mono' }, when(o.started_at, true)), h('td', {}, h('a', { href: `#/record/${o.id}` }, name)),
    h('td', { class: 'soft' }, by ? `${by.name}${by.detail ? ` · ${by.detail}` : ''}` : 'Another caller'),
    h('td', { class: 'mono' }, o.summary ? `${megahertz(o.summary.peak_hz)} MHz ${db(o.summary.peak_db)}` : 'No summary'),
    h('td', {}, o.config_source === 'manual_override' && badge('warn', 'Manual override'), by?.kind === 'agent' && badge('agent', 'Agent'), simulated() && badge('simulated', 'Simulated')));
}

// What people and agents made of a record. It is no evidence, so it has a place of its own, and a
// scan that it recommends starts only on a click.
import { h, swap } from '../lib/dom.js';
import { get, post, remove } from '../lib/api.js';
import { why } from '../lib/faults.js';
import { megahertz, when } from '../lib/format.js';
import { intention } from '../lib/scan.js';
import { isOwner, mayScan, mayUse, state } from '../lib/store.js';
import { alarm, badge, button, card, confirm, link } from './fields.js';

const path = (record) => `/v1/observations/${record}/interpretations`;
export const interpretationsOf = (record) => get(path(record)).then((r) => r.interpretations);

const authors = {
  local_agent: (x) => ['Local agent', `${x.model} answered ${when(x.written_at || x.created_at, true)}`],
  agent: (x) => ['Agent', `${x.agent_id || 'An agent'} wrote this ${when(x.created_at, true)}. Nobody checked its figures`],
  login: (x) => ['Login', `Written ${when(x.created_at, true)}. Nobody checked its figures`],
};

const marks = {
  source: (p) => h('span', { class: 'soft' }, p.text),
  unknown_source: (p) => h('del', { title: 'There is no such source' }, p.text),
  not_found: (p) => h('mark', { title: 'This figure is in none of the sources' }, p.text),
};

// A source from another station is not in the records here, even if one has the same ID.
const OTHER = 'aetherrf_read_other_station';
const recordOf = (s) => (s.tool === OTHER ? undefined : s.shows?.observation_id || s.arguments?.observation_id);

function source(s) {
  const { observation_id, frequency_hz } = s.tool === OTHER ? {} : s.arguments || {};
  return h('li', {}, h('span', {}, `[${s.number}] ${s.title}`),
    s.outside ? h('a', { href: s.outside.url, target: '_blank', rel: 'noopener noreferrer' }, 'From the internet')
      : observation_id ? h('a', { href: `#/record/${observation_id}` }, 'Open the record')
        : frequency_hz && h('a', { href: `#/find?q=${megahertz(frequency_hz)}` }, `About ${megahertz(frequency_hz)} MHz`));
}

const states = { queued: 'Approved. It waits for the receiver.', running: 'Approved. Scanning now.', stopping: 'Stop requested.', succeeded: 'Approved, and done.' };

function followUp(x, f) {
  const scan = intention();
  const said = (a) => a && [`${states[a.state] || `Approved, without a record. ${why(a.reason)}`} `, a.observation_id && h('a', { href: `#/record/${a.observation_id}` }, 'Open its record')];
  const outcome = h('div', { role: 'status', class: 'small' }, said(f.approved));
  const start = button(f.approved ? 'Scan again' : 'Approve this scan', () => {
    start.disabled = true;
    scan.run({ profile_id: f.profile_id, start_within_seconds: 600, interpretation_id: x.id, ...(f.range && { range: f.range }) }, (step) => {
      start.disabled = !['refused', 'unsure'].includes(step.phase) && !step.over;
      swap(outcome, h('span', {}, step.text, ' '), step.job?.observation_id && h('a', { href: `#/record/${step.job.observation_id}` }, 'Open its record'));
    });
  }, { mark: 'plus' });
  return h('li', { 'data-testid': 'follow-up' }, h('div', {}, h('strong', {}, `It recommends a scan: ${f.title}`), h('div', { class: 'soft' }, f.why), outcome),
    mayScan() && mayUse({ id: f.profile_id }) ? start : h('span', { class: 'dim small' }, 'Your login may not start it'));
}

// interpretationsCard shows them with a way to go on. load() reads them again.
export function interpretationsCard(record, found, plan) {
  const body = h('div', { class: 'stack' });
  const problem = h('div', {});
  const mine = (x) => isOwner() || x.client_id === state.me.client_id;

  async function drop(x) {
    if (!(await confirm('Remove this?', 'It is deleted for good. The record stays, and so do the scans that followed.', 'Remove it'))) return;
    try { await remove(`${path(record)}/${x.id}`); await load(); } catch (err) { swap(problem, alarm(err.message)); }
  }

  function one(x) {
    const [who, detail] = authors[x.author](x);
    return h('article', { class: 'turn', 'data-testid': 'kept' }, h('div', { class: 'actions' }, badge('agent', who), h('span', { class: 'soft small' }, `${detail}.`)),
      x.question && h('p', { class: 'asked' }, x.question),
      h('p', { class: 'said' }, x.parts.map((p) => (marks[p.kind] ? marks[p.kind](p) : p.text))),
      x.cut && h('p', { class: 'small soft' }, 'The answer had reached its limit and ends too early.'),
      x.sources.length > 0 && h('details', {}, h('summary', {}, 'Its sources'), h('ul', { class: 'list' }, x.sources.map(source))),
      x.follow_ups.length > 0 && h('ul', { class: 'list' }, x.follow_ups.map((f) => followUp(x, f))),
      mine(x) && h('div', { class: 'actions' }, button('Remove', () => drop(x), { tone: 'small quiet-danger' })));
  }

  const draw = (all) => swap(body, all?.length ? all.map(one) : h('p', { class: 'soft' }, all
    ? 'No agent has commented on this observation. What an agent writes, and an answer of the local agent that you keep, appears here, apart from the measurement and never mixed into it.'
    : 'What was kept with this record could not be read.'));
  async function load() {
    try { draw(await interpretationsOf(record)); swap(problem); } catch (err) { swap(problem, alarm(err.message)); }
  }
  draw(found);
  const el = card({ class: 'agent', 'data-testid': 'interpretation' }, h('header', {}, h('h2', {}, 'What agents made of it'), badge('agent', 'Not evidence')),
    body, problem, h('hr'), h('div', { class: 'setting' }, h('span', { class: 'soft' }, 'You decide if a closer look is worth the receiver’s time.'), link(plan, 'Plan follow-up')));
  return { el, load };
}

// keeper offers to keep one answer of the discussion d, with the record that it is about or, without
// one, with the first that it names as a source or that was scanned for it. kept() is called afterwards.
export function keeper(d, t, { record, kept }) {
  const cited = t.parts.filter((p) => p.kind === 'source').map((p) => d.sources[p.source - 1]).map(recordOf).filter(Boolean);
  const to = record || d.about.observation_id || cited[0] || t.scans?.find((s) => s.observation_id)?.observation_id;
  if (t.state !== 'answered' || !to) return null;
  const outcome = h('span', { role: 'status', class: 'soft small' }, 'Everyone who may read the record can read it then.');
  const keep = button(record ? 'Keep with this record' : 'Keep with its record', async () => {
    keep.disabled = true;
    try {
      await post(path(to), { discussion_id: d.id, turn: d.turns.indexOf(t) + 1 });
      swap(outcome, 'Kept. ', !record && h('a', { href: `#/record/${to}` }, 'Open the record'));
      kept?.();
    } catch (err) { keep.disabled = false; swap(outcome, err.message); }
  }, { tone: 'small' });
  return h('div', { class: 'actions', 'data-testid': 'keep' }, keep, outcome);
}

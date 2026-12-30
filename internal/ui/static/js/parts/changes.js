// What changed in a scan: first what the station cannot explain, then what it can. The
// judgement and the words come from the station, so the page and the API agree.
import { h } from '../lib/dom.js';
import { change, db, megahertz, plural, when } from '../lib/format.js';
import { get } from '../lib/api.js';
import { badge, card, link } from './fields.js';
import { goLive, listenButton } from './golive.js';

export const changesOf = (id, baseline) => get(`/v1/observations/${id}/changes`, { baseline_id: baseline });

const kinds = { appeared: 'New signal', disappeared: 'Signal missing', stronger: 'Stronger', weaker: 'Weaker' };
const subjects = { all_signals: 'Most signals at once', background: 'Background noise' };
const MOST = 2;

export const nameOf = (c) => (c.subject === 'signal' ? `${megahertz(c.frequency_hz)} MHz · ${kinds[c.kind]}` : `${subjects[c.subject]} · ${kinds[c.kind]}`);

function timing(c) {
  if (!c.since) return null;
  const first = c.kind === 'appeared' ? `First seen ${when(c.since)}.` : `Missing since ${when(c.since)}.`;
  return h('p', { class: 'dim small' }, c.unwatched ? `${first} Nobody was watching between ${when(c.unwatched.from)} and ${when(c.unwatched.to)}, so it may have happened then.` : first);
}

export function offers(c, recipe, primary) {
  const make = {
    listen: () => listenButton(c.frequency_hz, undefined, primary ? 'primary' : ''),
    watch_live: () => goLive(recipe, 'See the signal live', ''),
    scan_again: () => link(`#/plan${c.frequency_hz ? `?hz=${c.frequency_hz}` : ''}`, 'Scan again', '', 'plus'),
    view_history: () => c.frequency_hz && link(`#/history?recipe=${recipe.id}&hz=${c.frequency_hz}&span=24h`, 'See its history', '', 'history'),
  };
  return h('div', { class: 'actions' }, c.actions.map((a) => make[a]?.()));
}

const row = (c, recipe, first) => h('li', { class: 'change', 'data-explained': String(c.explained), 'data-reason': c.reason }, h('div', { class: 'stack' },
  h('header', {}, h('div', {}, h('strong', {}, nameOf(c)), c.title && h('span', { class: 'soft small' }, `Probably: ${c.title}`)), badge(c.explained ? 'good' : 'warn', c.explained ? 'Explained' : 'Not explained')),
  h('p', {}, c.detail), timing(c),
  h('p', { class: 'mono dim small' }, `Now ${db(c.level_db)}, before ${db(c.before_db)}: ${change(c.change_db)}`),
  offers(c, recipe, first)));

// list shows the changes of one comparison.
export function list(found, recipe) {
  const open = found.changes.filter((c) => !c.explained);
  const known = found.changes.filter((c) => c.explained);
  const rows = (from) => h('ul', { class: 'list changes' }, from.map((c, i) => row(c, recipe, i === 0)));
  return [h('p', { 'data-testid': 'changes-summary' }, found.summary),
    open.length > 0 && rows(open.slice(0, MOST)),
    open.length > MOST && h('details', {}, h('summary', {}, `${open.length - MOST} more without an explanation`), rows(open.slice(MOST))),
    known.length > 0 && h('details', { open: !open.length && known.length <= MOST, 'data-testid': 'explained' }, h('summary', {}, plural(known.length, 'explained change')), rows(known))];
}

export const changesCard = (found, recipe) => found && card({ is: 'measured', 'data-testid': 'changes' }, h('h2', {}, 'What changed'), list(found, recipe));

// The frame around everything that was read from messages. Each kind has the same parts, so
// that they are easy to compare, and a name and columns of its own, so that they are easy to
// tell apart: who it was, what each value means, when it was received and how sure it is.
import { h } from '../lib/dom.js';
import { get } from '../lib/api.js';
import { when } from '../lib/format.js';
import { aircraft } from './aircraft.js';
import { badge } from './fields.js';
import { ships } from './ships.js';

// kinds have the names that the API uses, in the order in which the page offers them.
export const kinds = { aircraft, ships };

export const senders = async (o) => (o.decoded?.count ? (await get(`/v1/observations/${o.id}/${o.decoded.kind}`))[o.decoded.kind] : null);

export const counted = (kind, n) => (n ? `${n} ${n === 1 ? kinds[kind].many.replace(/ships$/, 'ship') : kinds[kind].many}` : kinds[kind].none);

export const tag = (kind) => badge('good', kinds[kind].title);

function table(kind, list) {
  const { columns, row } = kinds[kind];
  return h('div', { class: 'scroll' }, h('table', { class: 'wide', 'data-testid': kind }, h('thead', {}, h('tr', { class: 'label' }, columns.map((t) => h('th', {}, t)))), h('tbody', {}, list.map((one) => h('tr', {}, row(one))))));
}

// heard says between which times these came in.
function heard(list) {
  const first = list.reduce((t, a) => (a.first_heard_at < t ? a.first_heard_at : t), list[0].first_heard_at);
  const last = list.reduce((t, a) => (a.last_heard_at > t ? a.last_heard_at : t), list[0].last_heard_at);
  return h('p', { class: 'soft small', 'data-testid': 'heard' }, when(first, true) === when(last, true) ? `Received at ${when(last, true)}.` : `Received between ${when(first, true)} and ${when(last, true)}.`);
}

export const messages = (kind, list, { open = false } = {}) => [heard(list), table(kind, list), h('p', { class: 'dim small' }, kinds[kind].note),
  h('details', { open, 'data-testid': 'meaning' }, h('summary', {}, 'What the values mean, and how sure they are'), h('div', { class: 'guide small' },
    kinds[kind].meaning.map(([name, text]) => h('p', {}, h('strong', {}, `${name}. `), text)),
    h('p', {}, h('strong', {}, 'How sure. '), 'Only messages that arrived whole count, and only senders with at least two of them are listed. So these were really sent. Whether they are true, only the sender knows. “Not received” means that the sender did not say it, or that the message was damaged. It is never a zero.')))];

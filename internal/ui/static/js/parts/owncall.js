// A call of a tool that the owner connected: what was sent, what became of it, and the button that
// sends one that waits.
import { h, swap } from '../lib/dom.js';
import { post } from '../lib/api.js';
import { alarm, button } from './fields.js';

const states = { waiting: 'Not sent yet', sending: 'On its way', done: 'Done', failed: 'Did not work', unknown: 'Not known whether it was done' };
const values = (a) => { const all = Object.entries(a); return all.length ? h('dl', { class: 'sent' }, all.map(([k, v]) => h('div', {}, h('dt', {}, k), h('dd', {}, typeof v === 'string' ? v : JSON.stringify(v))))) : h('p', { class: 'dim small' }, 'Without any values'); };

// ownCall draws one of the discussion d. sent(d) gets the discussion after a click, and goOn asks the model to continue.
export function ownCall(d, c, { sent, goOn }) {
  const problem = h('div', { role: 'status' });
  const send = button(`Send it to ${c.title}`, async () => {
    send.disabled = true;
    swap(problem, h('p', { class: 'soft small' }, 'On its way…'));
    try { sent(await post(`/v1/discussions/${d.id}/calls/${c.number}`)); } catch (err) { swap(problem, alarm(err.message)); send.disabled = false; }
  }, { tone: 'primary' });
  const more = d.state !== 'answering';
  const last = d.turns.at(-1).calls?.some((x) => x.number === c.number);
  return h('li', { 'data-testid': 'own-call', 'data-state': c.state }, h('div', {}, h('strong', {}, `${c.state === 'waiting' ? 'It wants to use' : 'It used'} ${c.tool} on ${c.title}`), values(c.arguments),
    h('div', { class: 'soft small' }, `${states[c.state]}${c.source ? `: source ${c.source}` : ''}. ${c.detail || ''}`), problem),
  c.state === 'waiting' ? sent && more && send : c.approved_at && goOn && more && last && button('Go on with the result', () => goOn('Go on with the result.')));
}

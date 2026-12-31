// The strongest signals of all bands in the newest look at each, for the column beside the chat. Choosing one shows
// it, and only the button to listen or to watch uses the receiver.
import { h, region } from '../lib/dom.js';
import { get } from '../lib/api.js';
import { channel, tvChannel } from '../lib/bands.js';
import { db, megahertz, when } from '../lib/format.js';
import { state } from '../lib/store.js';
import { card, link } from './fields.js';
import { listenButton } from './golive.js';
import { watchButton } from './screen.js';

const MOST = 5; // The rest is on a page of its own.

// A station has the frequency of its channel, and anything else the one where it stood out.
export const at = (one) => (channel(one.frequency_hz) > 0 ? channel(one.frequency_hz) : one.frequency_hz);
export const named = (one) => `${megahertz(at(one), 25_000).replace(/0$/, '')} MHz`;
// plays is the button to hear or to see a signal, if it is a public broadcast.
export const plays = (one) => one.playable && (channel(one.frequency_hz) > 0 ? listenButton(at(one), 'Listen', 'small') : tvChannel(one.frequency_hz) && watchButton(one.frequency_hz, 'Watch', 'small'));

// strongest shows them. choose(hz) is called for a click, and chosen() is the frequency that is selected now.
export function strongest({ choose, chosen }) {
  let found = null;
  let seen;
  let closed = false;
  const same = (hz) => Math.abs(hz - (chosen() || 0)) < 150_000;
  const row = (one) => h('li', { 'data-testid': 'signal' }, h('button', { type: 'button', class: 'signal', 'aria-pressed': String(same(one.frequency_hz)), onclick: () => choose(one.frequency_hz) },
    h('strong', {}, `${named(one)} `), h('span', { class: 'mono' }, db(one.level_db)), h('span', { class: 'dim small' }, one.title)), plays(one));
  const el = region({}, () => [found && [found.signals_total, found.signals.map((s) => [s.frequency_hz, s.level_db]), found.signals.findIndex((s) => same(s.frequency_hz))]], () => found && card({ is: ['measured', 'Detected now'], 'data-testid': 'signals' },
    h('header', {}, h('h2', {}, 'Strongest signals'), found.signals.length > 0 && h('span', { class: 'dim small' }, `newest ${when(found.signals.map((s) => s.measured_at).sort().at(-1))}`)),
    found.signals.length ? h('ul', { class: 'list strongest' }, found.signals.map(row)) : h('p', { class: 'soft small' }, found.looked.length ? 'Nothing stood out in the newest look.' : 'Nobody has looked in the last day.'),
    link('#/signals', found.signals_total > found.signals.length ? `All ${found.signals_total} detected signals` : 'All detected signals', 'small', 'arrow')));
  const redraw = el.update;
  async function load() {
    seen = state.latest?.id;
    try { found = await get('/v1/signals', { limit: MOST }); } catch { return; } // Asked again with the next record.
    if (!closed) redraw();
  }
  el.update = () => { if (seen !== state.latest?.id && !state.silentSince) load(); redraw(); };
  el.start = load;
  el.close = () => { closed = true; };
  return el;
}

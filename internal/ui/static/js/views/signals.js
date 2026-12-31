// Everything that was detected in the newest look at each frequency, with what one can do about each signal. The
// station ranks it (GET /v1/signals). Only the buttons to listen or to watch use the receiver.
import { h, swap } from '../lib/dom.js';
import { get } from '../lib/api.js';
import { db, hertz, plural, when, zone } from '../lib/format.js';
import { state } from '../lib/store.js';
import { canAsk } from '../parts/ask.js';
import { alarm, badge, card, choice, link, page, select, table } from '../parts/fields.js';
import { listenNote } from '../parts/golive.js';
import { at, named, plays } from '../parts/strongest.js';

const MOST = 100; // The station gives no more.
const periods = [['1', 'Last hour'], ['24', 'Last 24 hours'], ['168', 'Last 7 days']];
const heard = { heard: ['good', 'Heard'], none_heard: ['', 'None heard'], not_listened: ['', 'Not looked for'] };
const columns = () => ['Frequency', 'Probably', 'Level', 'Above the noise', `Measured (${zone()})`, 'You can'];

export async function render({ query, go }) {
  const chosen = { hours: query.get('hours') || '24', type: query.get('type') || '', by: query.get('by') || 'strength' };
  const to = (change) => go(`/signals?${new URLSearchParams(Object.entries({ ...chosen, ...change }).filter(([, v]) => v))}`);
  const list = h('div', { class: 'stack' });
  const problem = h('div', {});
  let seen;
  let closed = false;

  const row = (s) => h('tr', { 'data-testid': 'signal' },
    h('td', {}, h('a', { href: `#/look?frequency_hz=${at(s)}` }, h('strong', {}, named(s)))),
    h('td', {}, s.title, s.basis !== 'band_plan' && [' ', badge('good', s.basis === 'decoded' ? 'Read' : 'Recognized')]),
    h('td', { class: 'mono' }, db(s.level_db)), h('td', { class: 'mono' }, `${Math.round(s.above_noise_db)} dB`),
    h('td', { class: 'soft' }, when(s.measured_at, true)),
    h('td', {}, h('div', { class: 'look-row' }, plays(s), canAsk() && link(`#/station?ask=${at(s)}`, 'Ask', 'small', 'agent'), link(`#/record/${s.observation_id}`, 'Record', 'small', 'records'))));

  function draw(found) {
    const some = found.signals.filter((s) => !chosen.type || s.type === chosen.type);
    if (chosen.by === 'frequency') some.sort((a, b) => a.frequency_hz - b.frequency_hz);
    swap(list,
      card({ is: ['measured', 'Detected'] }, h('div', { class: 'filters' },
        select('Kind', [['', `Every kind (${found.signals_total})`], ...found.kinds.map((k) => [k.type, `${k.title} (${k.signals})`])], chosen.type, (type) => to({ type })),
        select('Measured in the', periods, chosen.hours, (hours) => to({ hours })),
        choice('Order', [{ value: 'strength', label: 'Strongest first' }, { value: 'frequency', label: 'By frequency' }], chosen.by, (by) => to({ by }))),
      some.length ? table(columns(), some.map(row), { 'data-testid': 'detected' })
        : h('p', { class: 'soft' }, found.looked.length ? 'Nothing stood out here in the newest look. That does not mean that nothing was there.' : 'Nobody has looked in this time.'),
      found.signals_total > found.signals.length && h('p', { class: 'dim small' }, `The ${found.signals.length} strongest of ${found.signals_total}.`), listenNote(),
      h('p', { class: 'dim small' }, 'What a signal probably is comes from its frequency. At each frequency only the newest look counts, so what is gone since is not here.')),
      card({ is: 'heard' }, h('h2', {}, 'Read from messages'), h('p', { class: 'soft small' }, 'Aircraft, ships and sensors send short messages that rarely stand out in a scan.'), h('ul', { class: 'list' }, found.messages.map((m) => h('li', { 'data-testid': 'messages' },
        h('div', {}, h('strong', {}, m.title, ' ', badge(...heard[m.state])), h('span', { class: 'soft small' }, m.summary)), m.observation_id && link(`#/record/${m.observation_id}`, 'Record', 'small', 'records'))))),
      found.looked.length > 0 && card({ is: 'know' }, h('details', {}, h('summary', {}, `Where the station looked: ${plural(found.looked.length, 'range')}`), h('ul', { class: 'list' }, found.looked.map((l) => h('li', {},
        h('div', {}, h('strong', {}, `${hertz(l.from_hz)} to ${hertz(l.to_hz)}`), h('span', { class: 'soft small' }, `${l.band}. ${plural(l.signals, 'signal')}, ${when(l.at, true)}`)), link(`#/record/${l.observation_id}`, 'Record', 'small', 'records')))))));
  }

  async function load() {
    seen = state.latest?.id;
    try {
      const found = await get('/v1/signals', { limit: MOST, from: new Date(Date.now() - chosen.hours * 3600_000).toISOString() });
      if (closed) return;
      swap(problem);
      draw(found);
    } catch (err) { swap(problem, alarm(err.message)); }
  }
  await load();
  return {
    el: h('div', {}, page('Station / detected signals', 'Detected signals', link('#/station', 'Station', '', 'pulse'), link('#/find', 'Find a kind of signal', '', 'search')), problem, list),
    // What someone works with in the list is not taken away.
    update() { if (seen !== state.latest?.id && !state.silentSince && !list.contains(document.activeElement)) load(); },
    close() { closed = true; },
  };
}

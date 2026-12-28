// What an FM station says about itself in text. A stranger wrote it, so it is only ever shown
// as text: h() makes text nodes, and a web address in it is not a link.
import { h } from '../lib/dom.js';
import { clock, plural } from '../lib/format.js';
import { badge } from './fields.js';

const SHOWN = 5;

const line = (one, now) => h('li', {}, h('div', {}, h('strong', {}, one.title || one.text), one.title && one.artist && h('span', { class: 'soft' }, ` by ${one.artist}`),
  one.title && h('div', { class: 'dim small' }, one.text)),
h('span', { class: 'mono dim small' }, now ? 'now' : one.first_received_at === one.last_received_at ? clock(one.first_received_at) : `${clock(one.first_received_at)} to ${clock(one.last_received_at)}`));

const latest = (texts) => texts.toSorted((a, b) => Date.parse(b.last_received_at) - Date.parse(a.last_received_at));

// newestOf returns what is sent now, without its times, to see whether it changed.
export function newestOf(said) {
  const one = latest(said.texts)[0];
  return one && [one.text, one.title, one.artist];
}

// stationText shows what was said. In a live view the last text is what the station sends now.
export function stationText(said, { live = false } = {}) {
  if (!said) return null;
  const newest = latest(said.texts);
  const some = said.name || said.program_type || newest.length;
  if (!some) return h('p', { class: 'dim small', 'data-testid': 'station-text' }, live ? 'No text from this station so far. It can take half a minute, and not every station sends any.' : 'This station sent no text that could be read, such as its name. It may send none, or be too weak.');
  const list = (all) => h('ul', { class: 'list' }, all.map((one, i) => line(one, live && all === first && i === 0)));
  const first = newest.slice(0, live ? 1 : SHOWN);
  const rest = newest.slice(first.length);
  return h('div', { class: 'stack', 'data-testid': 'station-text' },
    h('div', { class: 'actions tags' }, h('span', { class: 'label' }, 'The station says'), said.name && h('strong', {}, said.name), said.program_type && badge('', said.program_type), said.call_sign && badge('data', `Call sign ${said.call_sign}, worked out`)),
    first.length > 0 && list(first), rest.length > 0 && h('details', {}, h('summary', {}, `${plural(rest.length, 'earlier text')}${said.texts_left_out ? `, and ${said.texts_left_out} more that were not kept` : ''}`), list(rest)),
    h('p', { class: 'dim small' }, 'The station sent this text, and nobody checked it.', said.call_sign && ' The call sign is worked out from its number, and is wrong if it sends another one.'));
}

// What the shown frequencies are normally used for, in the words of the station's table.
import { h } from '../lib/dom.js';
import { bandAt, bandsIn, channel, outputOf } from '../lib/bands.js';
import { hertz, megahertz } from '../lib/format.js';
import { badge } from './fields.js';

const TOP = 3;

// about explains a range: the bands that fill most of it.
export function about(low, high) {
  const found = bandsIn(low, high);
  if (!found.length) return h('p', { class: 'soft', 'data-testid': 'band' }, 'The station’s table does not say what this range is used for.');
  return h('ul', { class: 'list bands', 'data-testid': 'band' }, found.slice(0, TOP).map((b) => h('li', {}, h('div', {}, h('strong', {}, b.title), h('span', { class: 'soft' }, b.about)),
    h('span', { class: 'mono dim small' }, `${megahertz(b.from_hz, 1e4).replace(/\.?0+$/, '')} – ${hertz(b.to_hz)}`))),
  found.length > TOP && h('li', { class: 'dim small' }, `And ${found.length - TOP} more bands in this range.`));
}

// place explains one frequency.
export function place(hz) {
  const b = bandAt(hz);
  return h('div', { 'data-testid': 'place' }, h('p', {}, badge('', b.type === 'unknown' ? 'Unknown band' : `Probably: ${b.title}`)), h('p', { class: 'soft small' }, b.about),
    h('p', { class: 'dim small' }, channel(hz) ? 'This is a public broadcast, so the station can play it.' : outputOf(b.type)));
}

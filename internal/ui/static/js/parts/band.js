// What the shown frequencies are normally used for, in the words of the station's table.
import { h } from '../lib/dom.js';
import { bandAt, bandsIn, channel, guideTo, outputOf, patterns, soundOf, tvChannel } from '../lib/bands.js';
import { hertz, megahertz } from '../lib/format.js';
import { badge } from './fields.js';

const TOP = 3;

// guide says how to read a type of signal and what to do with it. Plain words come first.
export function guide(b, open = false) {
  const g = guideTo(b.type);
  return h('details', { open, class: 'small', 'data-testid': 'guide' }, h('summary', {}, 'How to read this'), h('div', { class: 'guide' },
    h('p', {}, h('strong', {}, 'What it looks like'), g.look), h('p', {}, h('strong', {}, 'How it behaves'), patterns[b.pattern]), h('p', {}, h('strong', {}, 'What you can do'), g.next),
    h('details', {}, h('summary', {}, 'Technical details'), h('p', { class: 'soft' }, g.technical))));
}

// about explains a range: the bands that fill most of it.
export function about(low, high) {
  const found = bandsIn(low, high);
  if (!found.length) return h('p', { class: 'soft', 'data-testid': 'band' }, 'The station’s table does not say what this range is used for.');
  return h('ul', { class: 'list bands', 'data-testid': 'band' }, found.slice(0, TOP).map((b, i) => h('li', {}, h('div', {}, h('strong', {}, b.title), h('span', { class: 'soft' }, b.about), guide(b, i === 0 && found.length === 1)),
    h('span', { class: 'mono dim small' }, `${megahertz(b.from_hz, 1e4).replace(/\.?0+$/, '')} – ${hertz(b.to_hz)}`))),
  found.length > TOP && h('li', { class: 'dim small' }, `And ${found.length - TOP} more bands in this range.`));
}

// place explains one frequency.
export function place(hz) {
  const b = bandAt(hz);
  return h('div', { 'data-testid': 'place' }, h('p', {}, badge('', b.type === 'unknown' ? 'Unknown band' : `Probably: ${b.title}`)), h('p', { class: 'soft small' }, b.about),
    h('p', { class: 'dim small' }, channel(hz) ? 'This is a public broadcast, so the station can play it.' : tvChannel(hz) ? 'This is public television, so the station can show it.' : outputOf(b.type)),
    !channel(hz) && h('p', { class: 'dim small', 'data-testid': 'silent' }, h('strong', {}, 'Sound: '), soundOf(b.type)), guide(b));
}

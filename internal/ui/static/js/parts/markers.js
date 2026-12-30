// The markers of aircraft and ships, for every map of the page.
import { h, s, ticking } from '../lib/dom.js';
import { clock, span, when } from '../lib/format.js';
import { now, simulated } from '../lib/store.js';
import { badge, button, facts, link } from './fields.js';
import { kinds, tag } from './messages.js';
import { lookAt } from './stations.js';
import { shapes } from './worldmap.js';

const fresh = (p) => now() - p.at <= kinds[p.kind].place.fresh;

// markers turns places of lib/positions.js into what worldMap draws.
export const markers = (list) => list.map((p) => {
  const { name, direction, shape } = kinds[p.kind].place;
  const turn = direction(p.sender);
  return { key: p.key, kind: p.kind, lat: p.sender.latitude, lon: p.sender.longitude, name: name(p.sender), turn, shape: shape(p.sender, turn), fresh: fresh(p), label: `${name(p.sender)}, ${kinds[p.kind].title}, position from ${when(p.at, true)}${p.by ? `, heard by ${p.by.name}` : ''}` };
});

// sender says who one is, and what it said about itself.
export function sender(p) {
  const { columns, row, note } = kinds[p.kind];
  return [h('header', {}, h('h2', {}, kinds[p.kind].place.name(p.sender)), h('div', { class: 'actions tags' }, tag(p.kind), p.by && badge('', p.by.name), !p.record && badge('data', 'Live'), simulated() && badge('simulated', 'Simulated'))),
    h('p', { class: 'soft' }, 'Was here ', ticking(() => `${span(now() - p.at)} ago`), `, at ${clock(p.at, true)}. The map does not guess where it went.`),
    facts(row(p.sender).map((td, i) => [columns[i], [...td.childNodes]])),
    h('p', { class: 'dim small' }, note),
    p.by ? h('div', { class: 'actions' }, h('span', { class: 'soft small' }, `Heard by ${p.by.name}, another station.`), button('Open the record there', () => lookAt(p.by, `#/record/${p.record}`), { mark: 'records' })) : p.record ? h('div', {}, link(`#/record/${p.record}`, 'Open the record', '', 'records')) : h('p', { class: 'dim small' }, 'From the live session. It becomes a record when you stop it.')];
}

const key = (shape, group, age, text) => h('span', {}, s('svg', { viewBox: '-12 -12 24 24', class: 'marks', 'aria-hidden': 'true' }, s('g', { 'data-kind': group, 'data-age': age }, s('path', { d: shapes[shape] }))), text);

// mapKey explains the markers of these kinds.
export function mapKey(wanted) {
  const old = [wanted.includes('aircraft') && '1 minute (aircraft)', wanted.includes('ships') && '10 minutes (ships)'].filter(Boolean).join(' and ');
  return h('div', { class: 'map-key' }, wanted.includes('aircraft') && key('plane', 'aircraft', 'new', 'Aircraft'), wanted.includes('ships') && [key('boat', 'ships', 'new', 'Ship'), key('fixed', 'ships', 'new', 'Buoy or station')],
    key('dot', wanted[0], 'new', 'Direction not received'), key(wanted.includes('aircraft') ? 'plane' : 'boat', wanted[0], 'old', `Outline: older than ${old}`));
}

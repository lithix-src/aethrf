// The markers of aircraft and ships, for every map of the page.
import { h, s, ticking } from '../lib/dom.js';
import { clock, span, when } from '../lib/format.js';
import { now, simulated } from '../lib/store.js';
import { age, away, far, fromUs, us } from '../lib/us.js';
import { badge, facts, link } from './fields.js';
import { kinds, tag } from './messages.js';
import { shapes } from './worldmap.js';

// isNew says whether a position is so new that its sender is probably still about there.
export const isNew = (p) => now() - p.at <= kinds[p.kind].place.fresh;

// markers turns places of lib/positions.js into what worldMap draws.
export const markers = (list) => list.map((p) => {
  const { name, direction, shape } = kinds[p.kind].place;
  const turn = direction(p.sender);
  return { key: p.key, kind: p.kind, lat: p.sender.latitude, lon: p.sender.longitude, name: name(p.sender), turn, shape: shape(p.sender, turn), fresh: isNew(p), label: `${name(p.sender)}, ${kinds[p.kind].title}, position from ${when(p.at, true)}` };
});

// ours is the marker for us, if someone shared where we are, and one for a place that was looked up. here is true if this device
// is there and on the map itself.
export const ours = (goal, here = false) => [
  us.place && !here && { key: 'us', kind: 'us', shape: 'us', lat: us.place.latitude, lon: us.place.longitude, name: 'We are here', fresh: true, reach: us.place.accuracy_m, label: `We are here, within ${far(us.place.accuracy_m)}, shared ${age()} ago` },
  goal && { key: 'goal', kind: 'goal', shape: 'fixed', lat: goal.latitude, lon: goal.longitude, name: goal.name, fresh: true, label: `${goal.name}, ${away(goal.distance_m, goal.direction)}` },
].filter(Boolean);

// sender says who one is, and what it said about itself.
export function sender(p) {
  const { columns, row, note } = kinds[p.kind];
  return [h('header', {}, h('h2', {}, kinds[p.kind].place.name(p.sender)), h('div', { class: 'actions tags' }, tag(p.kind), !p.record && badge('data', 'Live'), simulated() && badge('simulated', 'Simulated'))),
    h('p', { class: 'soft' }, 'Was here ', ticking(() => `${span(now() - p.at)} ago`), `, at ${clock(p.at, true)}. The map does not guess where it went.`),
    fromUs(p.sender) && h('p', { 'data-testid': 'from-us' }, 'It was ', h('strong', {}, fromUs(p.sender)), ' of us.'),
    facts(row(p.sender).map((td, i) => [columns[i], [...td.childNodes]])),
    h('p', { class: 'dim small' }, note),
    p.record ? h('div', {}, link(`#/record/${p.record}`, 'Open the record', '', 'records')) : h('p', { class: 'dim small' }, 'From the live session. It becomes a record when you stop it.')];
}

export const key = (shape, group, age, text) => h('span', {}, s('svg', { viewBox: '-12 -12 24 24', class: 'marks', 'aria-hidden': 'true' }, s('g', { 'data-kind': group, 'data-age': age }, s('path', { d: shapes[shape] }))), text);

// mapKey explains the markers of these kinds.
export function mapKey(wanted) {
  const old = [wanted.includes('aircraft') && '1 minute (aircraft)', wanted.includes('ships') && '10 minutes (ships)'].filter(Boolean).join(' and ');
  return h('div', { class: 'map-key' }, wanted.includes('aircraft') && key('plane', 'aircraft', 'new', 'Aircraft'), wanted.includes('ships') && [key('boat', 'ships', 'new', 'Ship'), key('fixed', 'ships', 'new', 'Buoy or station')],
    key('dot', wanted[0], 'new', 'Direction not received'), key(wanted.includes('aircraft') ? 'plane' : 'boat', wanted[0], 'old', `Outline: older than ${old}`));
}

// Where the aircraft and ships were that the station heard. Opening, moving and filtering it
// reads records only. Its two Read buttons use the receiver.
import { h, region, s, ticking } from '../lib/dom.js';
import { reads } from '../lib/bands.js';
import { why } from '../lib/faults.js';
import { clock, plural, span, when } from '../lib/format.js';
import { finish, forget, going, join, live, mayFinish, watch } from '../lib/live.js';
import { located, ofRecord, recent, withLive } from '../lib/positions.js';
import { allRunning, now, profile, simulated, state } from '../lib/store.js';
import { alarm, badge, button, card, facts, link, page, select } from '../parts/fields.js';
import { blockedLive, goLive, trouble } from '../parts/golive.js';
import { counted, kinds, messages, tag } from '../parts/messages.js';
import { shapes, worldMap } from '../parts/worldmap.js';

const periods = [['0.25', 'Last 15 minutes'], ['1', 'Last hour'], ['24', 'Last 24 hours'], ['168', 'Last 7 days']];
const kept = { view: null }; // Where someone moved the map, for as long as the page is open.
const LISTED = 50;

const word = (kind, n) => counted(kind, n).toLowerCase();
const both = (texts) => texts.filter(Boolean).join(' and ');

export async function render({ query, go }) {
  const record = query.get('record') || '';
  const kind = located.includes(query.get('kind')) ? query.get('kind') : '';
  const hours = periods.some(([value]) => value === query.get('hours')) ? query.get('hours') : '1';
  const to = (change) => go(`/map?${new URLSearchParams(Object.entries({ kind, hours, ...change }).filter(([, v]) => v))}`);
  const wanted = kind ? [kind] : located;
  const reading = () => going() && located.includes(reads(profile(live.job?.profile_id)));
  const load = () => (record ? ofRecord(record) : recent(Number(hours), kind, now()));

  const theirs = allRunning().find((j) => j.live && mayFinish(j) && located.includes(reads(profile(j.profile_id))));
  if (!record && !going() && theirs) join(theirs);

  let found = await load();
  let latest = state.latest?.id;
  let chosen = '';
  let problem = '';
  let closed = false;
  const places = () => (record ? found.list : withLive(found.list, kind).filter((p) => p.at >= now() - Number(hours) * 3600_000));
  const map = worldMap(record ? { view: null } : kept, (key) => { chosen = chosen === key ? '' : key; draw(); });

  const fresh = (p) => now() - p.at <= kinds[p.kind].place.fresh;
  const marks = (list) => list.map((p) => {
    const { name, direction, shape } = kinds[p.kind].place;
    const turn = direction(p.sender);
    return { key: p.key, kind: p.kind, lat: p.sender.latitude, lon: p.sender.longitude, name: name(p.sender), turn, shape: shape(p.sender, turn), fresh: fresh(p), label: `${name(p.sender)}, ${kinds[p.kind].title}, position from ${when(p.at, true)}` };
  });

  // Why there is nothing to see. Each reason means something else.
  function reason() {
    const some = wanted.map((k) => [k, found.looked[k]]).filter(([, l]) => l);
    const sum = (field) => some.reduce((n, [, l]) => n + l[field], 0);
    if (!record && reading() && (!kind || reads(profile(live.job.profile_id)) === kind)) return ['Reading now, and no position yet', kinds[reads(profile(live.job.profile_id))].hint];
    if (!sum('records')) return record ? ['No positions in this record', 'It was not made to read the messages of aircraft or ships.'] : [`Nobody has looked for ${wanted.join(' or ')} in this period`, 'So the station does not know whether any were there. Read them live, or choose a longer period.'];
    if (!sum('senders')) return ['None was heard', 'The station looked. That does not mean that nothing was there: the antenna needs a clear view.'];
    return ['None said where it was', `${both(some.map(([k, l]) => l.senders > 0 && word(k, l.senders)))} heard. A position needs a few more messages than a name does.`];
  }
  const empty = region({ class: 'map-empty', 'data-testid': 'why-empty' }, () => places().length === 0 && reason(), () => { const [title, text] = places().length ? [] : reason(); return title && [h('strong', {}, title), h('p', { class: 'small' }, text)]; });

  const selected = region({ class: 'card', 'data-testid': 'chosen' }, () => places().find((p) => p.key === chosen) || '', () => {
    const p = places().find((one) => one.key === chosen);
    if (!p) return [h('h2', {}, 'Who is that?'), h('p', { class: 'soft' }, 'Click a marker to see what it said about itself.')];
    const { columns, row, note } = kinds[p.kind];
    return [h('header', {}, h('h2', {}, kinds[p.kind].place.name(p.sender)), h('div', { class: 'actions tags' }, tag(p.kind), !p.record && badge('data', 'Live'), simulated() && badge('simulated', 'Simulated'))),
      h('p', { class: 'soft' }, 'Was here ', ticking(() => `${span(now() - p.at)} ago`), `, at ${clock(p.at, true)}. The map does not guess where it went.`),
      facts(row(p.sender).map((td, i) => [columns[i], [...td.childNodes]])),
      h('p', { class: 'dim small' }, note),
      p.record ? h('div', {}, link(`#/record/${p.record}`, 'Open the record', '', 'records')) : h('p', { class: 'dim small' }, 'From the live session. It becomes a record when you stop it.')];
  });

  const unplaced = () => both(wanted.map((k) => found.looked[k] && found.looked[k].senders > found.looked[k].with_position && word(k, found.looked[k].senders - found.looked[k].with_position)));
  const looked = region({ class: 'card' }, () => [found.looked, found.omitted], () => [h('h2', {}, 'What this is from'),
    facts(wanted.filter((k) => found.looked[k] || !record).map((k) => {
      const l = found.looked[k];
      return [kinds[k].title, l?.records ? [plural(l.records, 'record'), h('div', { class: 'dim small' }, `the last at ${when(l.last_ended_at)}`)] : 'Nobody looked', l?.records ? '' : 'warn'];
    })),
    unplaced() && h('p', { class: 'soft small', 'data-testid': 'unplaced' }, `Not on the map: ${unplaced()} heard without a position.`),
    found.omitted > 0 && h('p', { class: 'soft small' }, `Only the newest positions are shown. ${found.omitted} more are in the records.`),
    h('p', { class: 'dim small' }, 'Sensors and remotes send no position, so they are never here.')]);

  // The buttons that use the receiver. The page stays here, and the map fills.
  const start = region({ class: 'card' }, () => [going(), blockedLive(), trouble(), live.job?.id, state.finds.length, live.phase === 'over' && live.end], () => {
    const recipes = ['aircraft-positions', 'ship-positions'].map((id) => state.finds.find((e) => e.id === id)?.decoder).filter((r) => r && wanted.includes(reads(r)));
    const stands = recipes.map((r) => blockedLive(r)).find(Boolean) || trouble();
    return [h('h2', {}, 'Look now'), h('p', { class: 'soft' }, 'These use the receiver until you stop. It can read one kind at a time.'),
      recipes.length ? h('div', { class: 'actions' }, recipes.map((r) => goLive(r, `Read ${reads(r)} live`, reading() ? '' : 'primary', { stay: true }))) : h('p', { class: 'soft small' }, 'This station has no decoder for these messages.'),
      recipes.length > 0 && stands && h('p', { class: 'soft small' }, stands),
      live.phase === 'over' && live.end && h('p', { class: 'soft small' }, live.end.observation_id ? ['The live session was saved. ', h('a', { href: `#/record/${live.end.observation_id}` }, 'Open its record')] : `The live session ended and nothing was kept. ${live.end.reason ? why(live.end.reason) : ''}`)];
  });
  const bar = region({}, () => [reading(), live.phase, live.job?.id, live.status?.ends_at], () => reading() && h('div', { class: 'live-bar', 'data-testid': 'live-bar' },
    h('div', { class: 'actions' }, h('span', { class: `dot ${live.phase === 'on' ? 'busy' : 'fault'}` }), h('strong', { role: 'status' }, live.phase === 'on' ? `Reading ${reads(profile(live.job.profile_id))} live` : live.phase === 'ending' ? 'Stopping' : live.phase === 'lost' ? 'Connection lost, trying again' : 'Waiting for the receiver'),
      live.status && h('span', { class: 'soft small' }, `Ends by itself at ${clock(live.status.ends_at)}, or soon after this page is closed.`)),
    live.job && mayFinish(live.job) && button(live.phase === 'ending' ? 'Stopping' : 'Stop', () => finish(), { tone: 'danger', mark: 'stop', disabled: live.phase === 'ending' })));
  const wrong = region({}, () => [problem, live.problem], () => (problem || live.problem) && alarm(problem || live.problem));

  let open = false; // The tables are drawn anew while live, and must not fold up what someone reads.
  const tables = region({ class: 'stack after', onclick: (e) => { if (e.target.closest('[data-testid="meaning"] summary')) open = !open; } }, () => places().map((p) => p.sender), () => wanted.map((k) => {
    const list = places().filter((p) => p.kind === k).map((p) => p.sender);
    return list.length > 0 && card({}, h('header', {}, h('h2', {}, `${kinds[k].title} on the map`), badge('good', String(list.length))), messages(k, list.slice(0, LISTED), { open }),
      list.length > LISTED && h('p', { class: 'soft small' }, `The newest ${LISTED} of ${list.length}. The others are on the map.`));
  }));

  const key = (shape, group, age, text) => h('span', {}, s('svg', { viewBox: '-12 -12 24 24', class: 'marks', 'aria-hidden': 'true' }, s('g', { 'data-kind': group, 'data-age': age }, s('path', { d: shapes[shape] }))), text);
  const legend = h('div', { class: 'map-key' }, wanted.includes('aircraft') && key('plane', 'aircraft', 'new', 'Aircraft'), wanted.includes('ships') && [key('boat', 'ships', 'new', 'Ship'), key('fixed', 'ships', 'new', 'Buoy or station')],
    key('dot', wanted[0], 'new', 'Direction not received'), key(kind === 'ships' ? 'boat' : 'plane', wanted[0], 'old', `Outline: older than ${both([wanted.includes('aircraft') && '1 minute (aircraft)', wanted.includes('ships') && '10 minutes (ships)'])}`));

  const parts = [bar, wrong, empty, selected, looked, start, tables];
  function draw() {
    map.show(marks(places()), chosen);
    parts.forEach((r) => r.update());
  }
  async function again() {
    try { const next = await load(); problem = ''; found = next; } catch (err) { problem = err.message; }
    if (!closed) draw();
  }
  let before = live.phase;
  const off = record ? () => {} : watch((what) => {
    if (what !== 'state') return;
    const ended = live.phase === 'over' && before !== 'over';
    before = live.phase;
    // What was on the map stays until the station has said what became a record.
    if (ended) again(); else draw();
  });
  draw();
  return {
    el: h('div', {}, page(record ? 'Map / positions as they were sent' : 'Map / last known positions', record ? 'Positions in one record' : 'Aircraft and ships', record ? [link(`#/record/${record}`, 'The record', '', 'records'), link('#/map', 'All recent positions', '', 'map')] : link('#/records?holds=aircraft', 'Records', '', 'records')),
      bar, wrong, h('div', { class: 'split' }, card({}, !record && h('div', { class: 'filters' }, select('Show', [['', 'Aircraft and ships'], ['aircraft', 'Only aircraft'], ['ships', 'Only ships']], kind, (k) => to({ kind: k })), select('Period', periods, hours, (n) => to({ hours: n }))),
        h('div', { class: 'map-frame' }, map.el, empty), legend, h('p', { class: 'dim small' }, 'What each one said about itself, at the last place it named. Coasts and towns are exact to about a kilometer, from Natural Earth. The map is part of the station and loads nothing from the internet.')),
      h('div', { class: 'stack' }, selected, !record && start, looked)), tables),
    update() {
      if (!record && state.latest?.id !== latest) { latest = state.latest?.id; again(); } else draw();
    },
    close() { closed = true; off(); map.close(); if (live.phase === 'over') forget(); },
  };
}

// Where the aircraft and ships were that the station heard. Opening, moving and filtering it
// reads records only. Its two Read buttons use the receiver. What is new stays in sight: the list is beside the map.
import { h, narrow, region } from '../lib/dom.js';
import { reads } from '../lib/bands.js';
import { why } from '../lib/faults.js';
import { clock, plural, when } from '../lib/format.js';
import { finish, forget, going, join, live, mayFinish, watch } from '../lib/live.js';
import { located, ofRecord, recent, withLive } from '../lib/positions.js';
import { base, me } from '../lib/me.js';
import { mayKnow, us } from '../lib/us.js';
import { allRunning, now, profile, state } from '../lib/store.js';
import { alarm, badge, button, card, facts, link, page, select } from '../parts/fields.js';
import { blockedLive, goLive, trouble } from '../parts/golive.js';
import { heardList } from '../parts/heardlist.js';
import { mapSide } from '../parts/mapside.js';
import { key as sign, mapKey, markers, ours, sender } from '../parts/markers.js';
import { counted, kinds, messages } from '../parts/messages.js';
import { otherPeople, sharers, someone } from '../parts/others.js';
import { whereWeAre } from '../parts/us.js';
import { found as foundThere, marks, meshKey, otherSources } from '../parts/mesh.js';
import { mesh } from '../lib/mesh.js';
import { between, own, same, whereAmI } from '../parts/whereami.js';
import { worldMap } from '../parts/worldmap.js';

const periods = [['0.25', 'Last 15 minutes'], ['1', 'Last hour'], ['24', 'Last 24 hours'], ['168', 'Last 7 days']];
const kept = { view: null }; // Where someone moved the map, for as long as the page is open.
const LISTED = 50;

const word = (kind, n) => counted(kind, n).toLowerCase();
const both = (texts) => texts.filter(Boolean).join(' and ');

export async function render({ query, go }) {
  const record = query.get('record') || '';
  const kind = located.includes(query.get('kind')) ? query.get('kind') : '';
  const hours = periods.some(([value]) => value === query.get('hours')) ? query.get('hours') : '1';
  const to = (change) => go(`/map?${new URLSearchParams(Object.entries({ kind, hours, panel: query.get('panel'), ...change }).filter(([, v]) => v))}`);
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
  const map = worldMap(record ? { view: null } : kept, (key) => choose(chosen === key ? '' : key));
  const frame = h('div', { class: 'map-frame' }, map.el);
  const here = !record && mayKnow() && whereWeAre(map, () => frame, () => draw(), query.get('near') || '');
  const line = !record && whereAmI(map, frame, () => draw(), !query.get('near'));
  const others = !record && otherSources(() => draw());

  const them = !record && mayKnow() && otherPeople((p) => { map.see([us.place, p.place].filter(Boolean).map((at) => ({ lat: at.latitude, lon: at.longitude }))); choose(`them:${p.id}`); }, () => draw());

  // Why there is nothing to see. Each reason means something else.
  function reason() {
    const some = wanted.map((k) => [k, found.looked[k]]).filter(([, l]) => l);
    const sum = (field) => some.reduce((n, [, l]) => n + l[field], 0);
    if (!record && reading() && (!kind || reads(profile(live.job.profile_id)) === kind)) return ['Reading now, and no position yet', kinds[reads(profile(live.job.profile_id))].hint];
    if (!sum('records')) return record ? ['No positions in this record', 'It was not made to read the messages of aircraft or ships.'] : [`Nobody has looked for ${wanted.join(' or ')} in this period`, 'So the station does not know whether any were there. Read them live, or choose a longer period.'];
    if (!sum('senders')) return ['None was heard', 'The station looked. That does not mean that nothing was there: the antenna needs a clear view.'];
    return ['None said where it was', `${both(some.map(([k, l]) => l.senders > 0 && word(k, l.senders)))} heard. A position needs a few more messages than a name does.`];
  }
  // The list says it too, so it does not cover the person who looks at themselves.
  const bare = () => places().length === 0 && !me.at;
  const empty = region({ class: 'map-empty', 'data-testid': 'why-empty' }, () => bare() && reason(), () => { const [title, text] = bare() ? reason() : []; return title && [h('strong', {}, title), h('p', { class: 'small' }, text)]; });

  const picked = region({ class: 'map-picked', role: 'region', 'aria-label': 'Who was picked', 'data-testid': 'chosen' }, () => [places().find((p) => p.key === chosen) || '', us.place, them && sharers().find((p) => p.key === chosen), chosen.startsWith('mesh') && [chosen, mesh.now?.places], chosen === 'me' && me.at, chosen === 'station' && base.place], () => {
    const p = places().find((one) => one.key === chosen);
    const what = (line && line.about(chosen)) || (!record && foundThere(chosen)) || (them && someone(chosen)) || (p && sender(p));
    return what && [button('Close', () => choose(''), { tone: 'small close', 'aria-label': 'Close what was picked' }), what];
  });

  const unplaced = () => both(wanted.map((k) => found.looked[k] && found.looked[k].senders > found.looked[k].with_position && word(k, found.looked[k].senders - found.looked[k].with_position)));
  const looked = region({ class: 'stack' }, () => [found.looked, found.omitted], () => [h('h2', {}, 'What this is from'),
    facts(wanted.filter((k) => found.looked[k] || !record).map((k) => {
      const l = found.looked[k];
      return [kinds[k].title, l?.records ? [plural(l.records, 'record'), h('div', { class: 'dim small' }, `the last at ${when(l.last_ended_at)}`)] : 'Nobody looked', l?.records ? '' : 'warn'];
    })),
    found.omitted > 0 && h('p', { class: 'soft small' }, `Only the newest positions are shown. ${found.omitted} more are in the records.`),
    h('p', { class: 'dim small' }, 'Sensors and remotes send no position, so they are never here.')]);

  // The buttons that use the receiver. The page stays here, and the map fills.
  const start = region({ class: 'now' }, () => [reading(), going(), blockedLive(), trouble(), live.job?.id, live.phase, live.status?.ends_at, state.finds.length, live.phase === 'over' && live.end], () => {
    if (reading()) return liveBar();
    const recipes = ['aircraft-positions', 'ship-positions'].map((id) => state.finds.find((e) => e.id === id)?.decoder).filter((r) => r && wanted.includes(reads(r)));
    const stands = recipes.map((r) => blockedLive(r)).find(Boolean) || trouble();
    const ended = live.phase === 'over' && live.end;
    return [ended ? h('span', { class: 'soft small' }, ended.observation_id ? ['The live session was saved. ', h('a', { href: `#/record/${ended.observation_id}` }, 'Open its record')] : `The live session ended and nothing was kept. ${ended.reason ? why(ended.reason) : ''}`)
      : h('span', { class: `soft small ${stands || !recipes.length ? '' : 'hint'}` }, !recipes.length ? 'This station has no decoder for these messages.' : stands || 'Uses the receiver until you stop'),
    recipes.map((r) => goLive(r, `Read ${reads(r)} live`, 'primary', { stay: true }))];
  });
  const liveBar = () => h('div', { class: 'live-bar', 'data-testid': 'live-bar' },
    h('div', { class: 'actions' }, h('span', { class: `dot ${live.phase === 'on' ? 'busy' : 'fault'}` }), h('strong', { role: 'status' }, live.phase === 'on' ? `Reading ${reads(profile(live.job.profile_id))} live` : live.phase === 'ending' ? 'Stopping' : live.phase === 'lost' ? 'Connection lost, trying again' : 'Waiting for the receiver'),
      live.status && h('span', { class: 'soft small' }, `Until ${clock(live.status.ends_at)}, or until this page is closed`)),
    live.job && mayFinish(live.job) && button(live.phase === 'ending' ? 'Stopping' : 'Stop', () => finish(), { tone: 'danger', mark: 'stop', disabled: live.phase === 'ending' }));
  const wrong = region({}, () => [problem, live.problem], () => (problem || live.problem) && alarm(problem || live.problem));

  // Every value of everyone, in a window over the page. It is drawn anew while live, and must not fold up what someone reads.
  let open = false;
  let tables = null;
  function showTables() {
    tables = region({ class: 'stack', onclick: (e) => { if (e.target.closest('[data-testid="meaning"] summary')) open = !open; } }, () => places().map((p) => p.sender), () => wanted.map((k) => {
      const list = places().filter((p) => p.kind === k).map((p) => p.sender);
      return list.length > 0 && card({ is: 'heard' }, h('header', {}, h('h2', {}, `${kinds[k].title} on the map`), badge('good', String(list.length))), messages(k, list.slice(0, LISTED), { open }),
        list.length > LISTED && h('p', { class: 'soft small' }, `The newest ${LISTED} of ${list.length}. The others are on the map.`));
    }));
    const box = h('dialog', { class: 'broad', 'aria-label': 'Everything they said', onclose: () => { box.remove(); tables = null; } }, h('div', { class: 'actions end' }, button('Close', () => box.close())), tables);
    document.body.append(box);
    box.showModal();
  }

  const list = heardList({ pick: (key) => choose(chosen === key ? '' : key, true), table: showTables, why: reason, records: !record });
  const squares = !record && meshKey();
  const mapHelp = h('div', { class: 'stack' }, h('h2', {}, 'The markers'), mapKey(wanted), line && h('div', { class: 'map-key' }, sign('me', 'me', 'new', 'You, on this device'), sign('station', 'station', 'new', 'The station')), squares, h('p', { class: 'dim small' }, 'What each one said about itself, at the last place it named. Coasts and towns are exact to about a kilometer, from Natural Earth. The map is part of the station and loads nothing from the internet.'), looked);
  const side = mapSide([{ id: 'heard', title: 'Heard', el: list.el, count: () => places().length },
    here && { id: 'us', title: 'Us', el: here.el, needs: here.needs },
    them && { id: 'people', title: 'People', el: them.el, count: () => sharers().length, hidden: () => them.el.hidden },
    others && { id: 'sources', title: 'Sources', el: others.el, count: () => mesh.now?.sources.length },
    { id: 'key', title: 'Key', el: mapHelp }].filter(Boolean), query.get('panel') || (query.get('near') ? 'us' : 'heard'), (panel) => {
    // The address remembers the part that is open, and the page is not made anew for it.
    query.set('panel', panel);
    history.replaceState(null, '', `#/map?${query}`);
  });

  // choose shows who is on the map. find also brings them into sight, for a click in the list.
  let from = null; // Where the focus goes back to.
  let was = null; // And how far down the page was.
  function choose(key, find = false) {
    if (key && !chosen) from = document.activeElement;
    chosen = key;
    if (key === 'us' || key === 'goal') side.show('us');
    const p = find && places().find((one) => one.key === key);
    if (p) map.see([{ lat: p.sender.latitude, lon: p.sender.longitude }]);
    draw();
    if (!picked.childElementCount) {
      if (!key && from?.isConnected) from.focus({ preventScroll: true });
      if (!key && was !== null) scrollTo(0, was);
      was = null;
      return;
    }
    picked.scrollTop = 0;
    // On a phone it lies over the lower part of the screen, so the map goes to the upper one, and back afterwards.
    if (narrow()) { was ??= scrollY; frame.scrollIntoView({ block: 'start' }); } else map.clear(picked.offsetWidth, picked.offsetHeight);
  }

  frame.append(empty, picked);

  const parts = [start, wrong, empty, picked, looked];
  function draw() {
    map.show([...(record ? [] : marks()), ...ours(here && here.goal(), same()), ...(them ? sharers() : []), ...markers(places()), ...(line ? own() : [])], chosen, line && between());
    parts.forEach((r) => r.update());
    list.update({ places: places(), chosen, left: unplaced() && `Not on the map: ${unplaced()} heard without a position.` });
    if (tables) tables.update();
    if (squares) squares.update();
    side.update();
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
    el: h('div', { class: 'map-page', onkeydown: (e) => { if (e.key === 'Escape' && chosen) choose(''); } }, h('div', { class: 'map-top' }, page(record ? 'Map / positions as they were sent' : 'Map / last known positions', record ? 'Positions in one record' : 'Aircraft and ships', record ? [link(`#/record/${record}`, 'The record', '', 'records'), link('#/map', 'All recent positions', '', 'map')] : []),
        !record && h('div', { class: 'map-bar' }, select('Show', [['', 'Aircraft and ships'], ['aircraft', 'Only aircraft'], ['ships', 'Only ships']], kind, (k) => to({ kind: k })), select('Period', periods, hours, (n) => to({ hours: n })), start)), wrong,
      h('div', { class: 'map-room' }, h('div', { class: 'map-main' }, line && line.el, frame), side.el)),
    update() {
      if (!record && state.latest?.id !== latest) { latest = state.latest?.id; again(); } else draw();
      if (line) line.update();
      if (here) { here.update(); them.update(); }
      if (others) others.update();
    },
    close() { closed = true; if (line) line.close(); if (here) { here.close(); them.close(); } if (others) others.close(); off(); map.close(); document.querySelector('dialog.broad')?.close(); if (live.phase === 'over') forget(); },
  };
}

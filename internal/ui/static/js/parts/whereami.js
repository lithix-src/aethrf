// The line above the map: where you are, seen from the station. It asks once where the station is, right there.
import { h, region } from '../lib/dom.js';
import { span, when } from '../lib/format.js';
import { again, apart, base, before, halt, loadBase, me, put, short, sizes, start, stop, unput } from '../lib/me.js';
import { canAsk, distance, mayKnow, mayShare, us } from '../lib/us.js';
import { alarm, button, select } from './fields.js';

const LATER = 'aetherrf.station-later';
const AGAIN = 15_000;
const OLD = 90_000;
const spot = (p) => ({ lat: p.latitude, lon: p.longitude });

// own is this device and the station, for worldMap.
export const own = () => [
  base.place && { key: 'station', kind: 'station', shape: 'station', lat: base.place.latitude, lon: base.place.longitude, name: 'Station', fresh: true, reach: base.place.accuracy_m, label: `The station, within ${short(base.place.accuracy_m)}` },
  me.at && { key: 'me', kind: 'me', shape: 'me', lat: me.at.latitude, lon: me.at.longitude, name: 'You', fresh: Date.now() - me.at.when < OLD, reach: me.at.accuracy_m, label: `You, within ${short(me.at.accuracy_m)}` },
].filter(Boolean);
export const between = () => (me.at && base.place ? [spot(base.place), spot(me.at)] : null);
// same is true if the place that was shared is the one of this device, which is on the map already.
export const same = () => Boolean(me.at && us.place && distance(me.at, us.place) <= me.at.accuracy_m + us.place.accuracy_m);

// whereAmI needs the map, its frame, and what to do after a change. alone is true if nothing else was asked for,
// so that the map may start at the two of them.
export function whereAmI(map, frame, changed, alone) {
  let [placing, aiming, busy, wrong, exact, asked, closed] = [false, false, false, '', 'close', 0, false];
  let seen = null; // The view that this chose. Once someone moved the map, it stays where they put it.

  const both = () => { const two = own().map(({ lat, lon }) => ({ lat, lon })); if (two.length) seen = map.see(two, 15); };
  function moved() {
    if (closed) return;
    if (me.at && (seen === null ? alone : map.view() === seen && !map.holds(own()))) both();
    draw();
  }
  const begin = () => { alone = true; seen = null; start(moved); draw(); };
  function aim(on) { aiming = on; frame.classList.toggle('aiming', on); draw(); }
  const later = () => { placing = false; localStorage.setItem(LATER, 'yes'); draw(); };
  async function set(found, source) {
    [busy, wrong] = [true, ''];
    draw();
    try { await put(found, source, exact); placing = false; if (aiming) aim(false); both(); } catch (err) { wrong = err.message; }
    busy = false;
    if (!closed) draw();
  }
  async function forget() { try { await unput(); localStorage.setItem(LATER, 'yes'); } catch (err) { wrong = err.message; } draw(); }

  const asks = () => mayShare() && base.loaded && (placing || (me.at && !base.place && localStorage.getItem(LATER) !== 'yes'));
  const show = (text, tone) => canAsk() && button(me.asking ? 'Asking this device' : text, begin, { tone, mark: 'map', disabled: me.asking });

  function question() {
    if (aiming) return [h('p', {}, 'Move the map until the cross is where the station is.'), h('div', { class: 'actions' }, button('It is here', () => set(map.middle(), 'map'), { tone: 'primary', disabled: busy }), button('Cancel', () => { placing = false; aim(false); }))];
    return [h('p', {}, h('strong', {}, 'Where is the station? '), 'Say it once. Only the station keeps it, until you change it.'),
      h('div', { class: 'actions' }, me.at && button('It is here with me', () => set(me.at, 'device'), { tone: 'primary', disabled: busy }), button('Point at it on the map', () => aim(true))),
      h('div', { class: 'actions how' }, select('How exact', sizes.map(([id, text]) => [id, text]), exact, (id) => { exact = id; }), button('Not now', later))];
  }
  function answer() {
    const from = apart();
    const old = me.at && Date.now() - me.at.when >= OLD ? `, ${span(Date.now() - me.at.when)} ago` : '';
    if (from) return [h('p', { role: 'status' }, 'You are ', h('strong', {}, from.direction ? `${from.far} ${from.direction}` : `within ${from.far}`), ` of the station${old}`), button(h('span', {}, 'Show both'), both, { tone: 'small', mark: 'map', title: 'Show both', 'aria-label': 'Show both' })];
    const place = mayShare() && base.loaded && !base.place && button('Where is the station?', () => { placing = true; draw(); }, { tone: 'small' });
    if (me.at) return [h('p', { role: 'status' }, 'You are on the map', old), place];
    return [show('Show where I am', 'primary'), place, !canAsk() && h('p', { class: 'soft small' }, 'To see yourself here, ', h('a', { href: '#/settings/phone' }, 'open the encrypted page'), '.')];
  }
  const line = region({ class: 'where-am-i', 'data-testid': 'where-am-i' }, () => [me.at, me.asking, me.at && Date.now() - me.at.when >= OLD && Math.floor(Date.now() / 60_000), me.problem, base.place, base.loaded, placing, aiming, busy, wrong, localStorage.getItem(LATER)],
    () => [h('div', { class: asks() ? 'asks' : 'says-where' }, asks() ? question() : answer()), (wrong || me.problem) && alarm(wrong || me.problem)]);

  // about says what is known of one of the two, when someone clicked it.
  function about(key) {
    if (key === 'me' && me.at) return [h('header', {}, h('h2', {}, 'You')), h('p', { class: 'soft' }, `This device, within ${short(me.at.accuracy_m)}. It follows you while the map is open.`),
      h('p', { class: 'dim small' }, 'Only this page knows it. Nothing of it is sent, unless you share it under “Us”.'), h('div', { class: 'actions' }, button('Stop showing me', () => { stop(); draw(); }, { mark: 'stop' }))];
    if (key === 'station' && base.place) return [h('header', {}, h('h2', {}, 'The station')), h('p', { class: 'soft' }, `Within ${short(base.place.accuracy_m)}, as someone said ${when(base.place.set_at)}.`),
      h('p', { class: 'dim small' }, 'Only the station keeps it, for those who may know where we are.'),
      mayShare() && h('div', { class: 'actions' }, button('Change it', () => { placing = true; wrong = ''; draw(); }), button('Remove it', forget, { tone: 'danger' }))];
    return null;
  }

  async function look() {
    asked = Date.now();
    if (!mayKnow()) return;
    try { await loadBase(); } catch { /* The next one may arrive. */ }
    if (!closed) draw();
  }
  function draw() { if (closed) return; line.update(); changed(); }
  look();
  if (canAsk()) before().then((on) => { if (on && !closed && !me.on) { start(moved); draw(); } });
  return {
    el: line, about,
    update() { line.update(); again(moved); if (Date.now() - asked > AGAIN) look(); },
    close() { closed = true; halt(); },
  };
}

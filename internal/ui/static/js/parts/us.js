// The card “Where we are” of the map: sharing our own place, ending that, and what is near us.
import { h, region, ticking } from '../lib/dom.js';
import { asked as wasFar, came, stayed } from '../lib/along.js';
import { get } from '../lib/api.js';
import { span } from '../lib/format.js';
import { now } from '../lib/store.js';
import { age, ask, away, canAsk, exactly, exactness, far, follow, forgetUs, load, mayShare, setExactly, share, stopFollowing, us } from '../lib/us.js';
import { alarm, button, card, select } from './fields.js';

const AGAIN = 15_000;
const what = { station: 'Station', towns: 'Town', airports: 'Airport', ports: 'Port', aircraft: 'Aircraft', ships: 'Ship', contacts: 'Person' };
const fixed = ['towns', 'airports', 'ports'];

// directions hands a place over to the maps app of the device, on a click and not before.
const directions = (one) => h('a', { class: 'button small', target: '_blank', rel: 'noopener noreferrer', 'aria-label': `Directions to the ${what[one.kind].toLowerCase()} ${one.name}`,
  href: `https://www.google.com/maps/dir/?${new URLSearchParams({ api: '1', destination: `${one.latitude.toFixed(5)},${one.longitude.toFixed(5)}` })}` }, 'Directions');

// whereWeAre needs the map, tells it when something changed, and takes the name of a place to look for.
export function whereWeAre(map, frame, changed, wanted) {
  let found = { around: [] };
  let name = wanted;
  let goal = null;
  let wrong = '';
  let aiming = false;
  let asked = 0;
  let turn = 0;
  let closed = false;

  async function look() {
    const mine = ++turn;
    asked = Date.now();
    try {
      await load();
      const next = us.place ? await get('/v1/place/around', name ? { name, limit: 5 } : { limit: 1 }) : { around: [] };
      if (mine !== turn || closed) return;
      [found, wrong] = [next, ''];
      goal = goal && (found.around.find((one) => one.kind === goal.kind && one.name === goal.name) || goal);
    } catch (err) { if (mine === turn) wrong = err.message; }
    if (!closed && mine === turn) draw();
  }
  const does = (f) => async () => { const doing = f(); draw(); await doing; if (!closed) { await look(); if (us.place) show(null); } };
  function show(one) {
    goal = one;
    draw();
    map.see([us.place, one].filter(Boolean).map((p) => ({ lat: p.latitude, lon: p.longitude })));
  }
  function aim(on) { aiming = on; frame().classList.toggle('aiming', on); if (on) frame().scrollIntoView({ block: 'nearest' }); draw(); }
  const here = async () => {
    us.problem = '';
    stopFollowing();
    try { await share(map.middle(), 'map'); } catch (err) { us.problem = err.message; }
    aim(false);
    await look();
  };

  const state = region({ class: 'stack', role: 'status' }, () => [us.place && [us.place.accuracy_m, us.place.source, us.place.shared_at], us.following], () => (us.place
    ? h('p', { class: 'soft' }, h('strong', {}, us.following ? 'Sharing while this page is open. ' : 'The station knows where we are. '), us.place.source === 'map' ? 'Pointed at on the map' : 'From a device', `, within ${far(us.place.accuracy_m)}, `, ticking(() => `${age() || '0 s'} ago`), '. It forgets that after 24 hours.')
    : h('p', { class: 'soft' }, 'The station does not know where we are. If you share it, the map and the local agent say how far away things are and in which direction.')));

  const controls = region({ class: 'stack' }, () => [Boolean(us.place), us.following, us.asking, aiming, mayShare()], () => {
    const forget = us.place && button('Forget it', does(forgetUs), { tone: 'danger' });
    if (!mayShare()) return null;
    if (aiming) return h('div', { class: 'actions' }, button('We are here', here, { tone: 'primary' }), button('Cancel', () => aim(false)), h('span', { class: 'soft small' }, 'Move the map until the cross is where we are.'));
    return [h('div', { class: 'actions' },
      canAsk() && !us.following && button(us.asking ? 'Asking this device' : us.place ? 'Update it' : 'Use my location', does(ask), { tone: us.place ? '' : 'primary', mark: 'map', disabled: us.asking }),
      canAsk() && !us.following && button('Keep sharing', does(async () => follow()), { disabled: us.asking }),
      us.following && button('Stop', () => { stopFollowing(); draw(); }, { mark: 'stop' }),
      !us.following && button('Point at it on the map', () => aim(true)), forget),
    !canAsk() && h('p', { class: 'soft small', 'data-testid': 'not-encrypted' }, 'A browser gives a location only to an encrypted page. ', h('a', { href: '#/settings/phone' }, 'Open the station that way'), ', or point at the place on the map.'),
    us.following ? h('p', { class: 'dim small' }, 'It pauses while the page is out of sight, and ends when it is closed.')
      : select('How exact', exactness.map(([id, text]) => [id, text]), exactly(), setExactly)];
  });

  // Only the person knows whether the station is with them, and nothing looks anew without a yes.
  const yes = async () => { try { await came(); } catch (err) { us.problem = err.message; } draw(); };
  const along = region({}, () => [Math.round(wasFar(us.following) / 1000)], () => wasFar(us.following) > 0 && h('div', { class: 'stack tight', role: 'status', 'data-testid': 'along' },
    h('p', {}, h('strong', {}, 'Did the station come along? '), `You are about ${far(wasFar(us.following))} from where it was. If it did, the lists of channels start empty and it looks anew, about 3 minutes.`),
    h('div', { class: 'actions' }, button('Yes, look anew here', yes, { tone: 'primary' }), button('No, it stayed', () => { stayed(); draw(); }))));

  const field = h('input', { type: 'text', value: name, maxlength: 60, placeholder: 'Town, airport, port, flight' });
  const search = h('form', { class: 'inline look-for', onsubmit: (e) => { e.preventDefault(); name = field.value.trim(); goal = null; look(); } }, h('label', { class: 'field' }, h('span', {}, 'How far is it to'), field), h('button', { class: 'button' }, 'Look'));
  const near = region({ class: 'stack' }, () => [found.around, Boolean(us.place), goal?.name], () => us.place && [
    h('ul', { class: 'list near', 'data-testid': 'around' }, found.around.map((one) => h('li', {},
      h('button', { type: 'button', class: 'plain', 'aria-pressed': String(goal?.name === one.name && goal?.kind === one.kind), onclick: () => show(one) }, h('strong', {}, one.name), h('span', { class: 'soft small' }, `${what[one.kind]}, ${away(one.distance_m, one.direction)}`), one.seen_at && h('span', { class: 'dim small' }, 'Was there ', ticking(() => `${span(now() - Date.parse(one.seen_at))} ago`))),
      fixed.includes(one.kind) && directions(one)))),
    !found.around.length && name && h('p', { class: 'soft small' }, `Nothing here is called “${name}”. The built-in map knows larger towns, airports and ports.`),
    h('p', { class: 'dim small' }, 'In a straight line. Directions opens Google Maps and gives it the destination, and nothing about us.')]);
  const trouble = region({}, () => [us.problem, wrong], () => (us.problem || wrong) && alarm(us.problem || wrong));

  const parts = [state, along, controls, trouble, near];
  function draw() {
    if (closed) return;
    parts.forEach((r) => r.update());
    search.hidden = !us.place;
    changed();
  }
  look().then(() => { if (wanted && found.around[0]) show(found.around[0]); });
  return {
    el: card({ is: ['station', 'Us'], 'data-testid': 'us' }, h('h2', {}, 'Where we are'), state, along, controls, trouble, search, near),
    goal: () => goal,
    needs: () => (wasFar(us.following) > 0 ? 'Did the station come along?' : ''),
    update() { parts.forEach((r) => r.update()); if (Date.now() - asked > AGAIN) look(); },
    close() { closed = true; },
  };
}

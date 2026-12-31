// This device as a source of the station's mesh: whether it reaches the station, and what its owner receives. It
// begins with a press, works only while the page is in sight, and ends with the page.
import { get, NoAnswer, post, remove, replace } from './api.js';
import { isOwner, state } from './store.js';

export const part = { on: false, busy: false, awake: false, name: '', id: '', sentAt: 0, waiting: 0, problem: '', placeless: '', hint: '', asked: null };
export const mayReport = () => state.me?.kind !== 'broker' && (isOwner() || Boolean(state.me?.scopes.includes('report')));
export const mesh = { now: null };

const KEY = 'aetherrf.source';
const EVERY = 60_000; // How often it checks.
const AGAIN = 300_000; // It says the same again only after this.
const VAGUE = 2_000; // Meters. A vaguer place would name the wrong square.
const OLD = 120_000;
const MOST = 200; // Reports that wait for a network.

const kept = () => { try { return JSON.parse(localStorage.getItem(KEY)) || {}; } catch { return {}; } };
export const isPhone = () => matchMedia('(pointer: coarse)').matches;
export const usualName = () => kept().name || (isPhone() ? 'My phone' : 'This computer');

let [watcher, timer, lock, at, last, working] = [null, 0, null, null, null, null];
let queue = [];
let toldAt = 0;

// An owner can ask a device for less, and never for more. See PUT /v1/me/device.
const refused = (sense) => Boolean(part.asked?.paused || part.asked?.off.includes(sense));
const pace = () => Math.max(AGAIN, (part.asked?.pace_seconds || 0) * 1000);

// itself is what this device says it does. It names nothing about the device.
const itself = () => {
  const sense = (name, can = true) => ({ sense: name, state: refused(name) ? 'off' : can ? 'on' : 'cannot' });
  return { kind: 'page', pace_seconds: pace() / 1000, paused: Boolean(part.asked?.paused), senses: [sense('connection'), sense('signal'), sense('place', Boolean(at) || !part.placeless)] };
};

// tell says it, and learns what is asked of it. If that changes something, it says so once more.
async function tell() {
  if (Date.now() - toldAt < AGAIN) return;
  try {
    const told = itself();
    part.asked = await replace('/v1/me/device', told);
    if (JSON.stringify(itself()) !== JSON.stringify(told)) part.asked = await replace('/v1/me/device', itself());
    toldAt = Date.now();
  } catch (err) { if (!(err instanceof NoAnswer)) throw err; }
}

// The browser moves a place to the middle of a square of about 1 km, so the station never gets more.
const middle = (v) => Number((Math.round(v * 100) / 100 + 0).toFixed(2));
export function square(now = Date.now()) {
  if (refused('place') || !at || now - at.when > OLD || at.accuracy > VAGUE) return undefined;
  return { latitude: middle(at.latitude), longitude: middle(at.longitude), accuracy_m: Math.ceil(at.accuracy) + 800 };
}

const keep = (coords) => { at = { latitude: coords.latitude, longitude: coords.longitude, accuracy: coords.accuracy, when: Date.now() }; };

// still asks again where a device is that rests: the browser tells by itself only of a move.
const still = () => (watcher === null || (at && Date.now() - at.when < EVERY) ? null : new Promise((resolve) => {
  navigator.geolocation.getCurrentPosition(({ coords }) => { if (part.on) keep(coords); resolve(); }, resolve, { maximumAge: 30_000, timeout: 10_000 });
}));

const ways = { cellular: 'cellular', wifi: 'wifi', ethernet: 'wired' };

// look finds out how the station can be reached. Nobody can say why it does not answer while there is a
// network, so then there is no finding.
async function look() {
  const net = navigator.connection;
  const began = performance.now();
  try {
    await get('/v1/health');
  } catch (err) {
    if (!(err instanceof NoAnswer)) throw err;
    if (navigator.onLine === false || net?.type === 'none') return { kind: 'connection', state: 'nothing', basis: 'device' };
    part.hint = 'The station does not answer, although this device has a network. So nothing is reported.';
    return null;
  }
  return { kind: 'connection', state: 'found', basis: 'measured', delay_ms: Math.min(60_000, Math.round(performance.now() - began)),
    ...(ways[net?.type] && { via: ways[net.type] }), ...(net?.downlink > 0 && { speed_kbps: Math.round(net.downlink * 1000) }) };
}

function put(findings) {
  queue.push({ found_at: new Date().toISOString(), ...(square() && { place: square() }), findings });
  queue = queue.slice(-MOST);
  part.waiting = queue.length;
}

async function send() {
  while (part.on && queue.length) {
    const next = queue[0];
    try {
      await post(`/v1/mesh/sources/${part.id}/reports`, next);
      Object.assign(part, { sentAt: Date.now(), problem: '' });
    } catch (err) {
      if (err instanceof NoAnswer) return; // It waits until there is a network again.
      if (err.code === 'not_found') { stop(); part.problem = 'This device was removed from the sources. Press “Take part” to begin again.'; return; }
      part.problem = err.message;
    }
    queue = queue.filter((one) => one !== next);
    part.waiting = queue.length;
  }
}

async function check() {
  if (!part.on || document.hidden) return;
  part.hint = '';
  await tell();
  if (refused('connection')) return;
  await still();
  const found = await look();
  if (found && part.on) {
    const place = square();
    const same = last && last.state === found.state && last.via === found.via && last.lat === place?.latitude && last.lon === place?.longitude;
    const waited = !last || Date.now() - last.when >= pace();
    if (waited || (!same && !part.asked?.pace_seconds)) {
      last = { state: found.state, via: found.via, lat: place?.latitude, lon: place?.longitude, when: Date.now() };
      put([found]);
    }
  }
  if (found?.state === 'found') await send();
}

// work does one check at a time.
const work = () => { working ||= check().catch((err) => { part.problem = err.message; }).finally(() => { working = null; }); return working; };

async function stayAwake() {
  if (!part.on || !part.awake || document.hidden || lock) return;
  try {
    lock = await navigator.wakeLock.request('screen');
    lock.addEventListener('release', () => { lock = null; });
  } catch { part.awake = false; }
}
export const canStayAwake = () => 'wakeLock' in navigator;
export async function keepAwake(on) {
  part.awake = on;
  if (on) await stayAwake(); else await lock?.release();
}

document.addEventListener('visibilitychange', () => { if (!document.hidden) { stayAwake(); work(); } });

const fresh = () => `device-${[...crypto.getRandomValues(new Uint8Array(6))].map((b) => b.toString(16).padStart(2, '0')).join('')}`;

export async function takePart(name) {
  if (part.on || part.busy) return;
  Object.assign(part, { busy: true, problem: '', placeless: '', hint: '' });
  try {
    let id = kept().id || fresh();
    const join = () => replace(`/v1/mesh/sources/${id}`, { name, kind: isPhone() ? 'phone' : 'computer' });
    // Another login used this browser before, and what it reported stays its own.
    await join().catch((err) => { if (err.code !== 'forbidden' || !kept().id) throw err; id = fresh(); return join(); });
    localStorage.setItem(KEY, JSON.stringify({ id, name }));
    Object.assign(part, { on: true, id, name });
    [last, queue, at, part.waiting, part.asked, toldAt] = [null, [], null, 0, null, 0];
    await new Promise((resolve) => { // The first place, or none.
      if (!isSecureContext || !navigator.geolocation) { part.placeless = 'A browser gives a location only to an encrypted page. This device reports without its place.'; resolve(); return; }
      const wait = setTimeout(resolve, 10_000);
      watcher = navigator.geolocation.watchPosition(({ coords }) => {
        const before = square();
        keep(coords);
        clearTimeout(wait);
        resolve();
        const here = square();
        if (last && here && (here.latitude !== before?.latitude || here.longitude !== before?.longitude)) work();
      }, (err) => { if (err.code === 1) part.placeless = 'The browser did not allow the location. This device reports without its place.'; clearTimeout(wait); resolve(); }, { maximumAge: 30_000 });
    });
    if (!part.on) return;
    timer = setInterval(work, EVERY);
    await work();
    if (part.awake) await stayAwake();
  } catch (err) {
    part.problem = err.message;
  } finally { part.busy = false; }
}

export function stop() {
  if (watcher !== null) navigator.geolocation.clearWatch(watcher);
  clearInterval(timer);
  lock?.release();
  [watcher, timer, at, last, queue] = [null, 0, null, null, []];
  Object.assign(part, { on: false, waiting: 0, hint: '', placeless: '' });
}

// leave also deletes everything that a source reported.
export async function leave(id) {
  if (id === part.id) stop();
  await working;
  await remove(`/v1/mesh/sources/${id}`);
}

// say reports what someone receives at the place where this device is.
export async function say(hz, received) {
  await tell();
  if (refused('signal')) throw new Error('An owner asked this device not to report that. See Settings, Devices.');
  put([{ kind: 'signal', state: received ? 'found' : 'nothing', basis: 'person', frequency_hz: hz }]);
  await send();
}

export async function loadMesh() { mesh.now = await get('/v1/mesh', { hours: 168 }); return mesh.now; }
export const signedOut = () => { stop(); mesh.now = null; part.problem = ''; };

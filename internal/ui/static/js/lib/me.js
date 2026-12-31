// Where this device is, for the map that it shows, and where the station is. The first never leaves the page: the
// distance between the two is worked out here. The station keeps the second, because someone said it.
import { get, remove, replace } from './api.js';
import { distance, mayKnow, reasons, rounded, toward } from './us.js';

export const me = { at: null, on: false, asking: false, problem: '' };
export const base = { place: null, loaded: false };

const KEY = 'aetherrf.on-the-map';
const STILL = 30_000; // A browser tells by itself only of a move, so a device that rests is asked again after this.
const VAGUE = 1_000; // Meters. A device that knows less than that is no help to say where the station is.
let watcher = null;
let tried = 0;

const keep = ({ coords }) => { Object.assign(me, { asking: false, problem: '', at: { latitude: coords.latitude, longitude: coords.longitude, accuracy_m: Math.max(1, Math.ceil(coords.accuracy)), when: Date.now() } }); };
const options = { enableHighAccuracy: true, maximumAge: 5_000, timeout: 20_000 };

// start asks the browser, which asks the person. told is called after every answer.
export function start(told) {
  halt();
  Object.assign(me, { on: true, asking: true, problem: '' });
  tried = Date.now();
  watcher = navigator.geolocation.watchPosition((found) => { keep(found); localStorage.setItem(KEY, 'on'); told(); }, (e) => {
    me.asking = false;
    if (e.code === 1) { stop(); me.problem = reasons[1]; } else if (!me.at) me.problem = reasons[e.code];
    told();
  }, options);
}

// again asks once more, for a device that did not move since.
export function again(told) {
  if (!me.on || document.hidden || Date.now() - Math.max(tried, me.at?.when || 0) < STILL) return;
  const mine = watcher;
  tried = Date.now();
  navigator.geolocation.getCurrentPosition((found) => { if (mine === watcher && me.on) { keep(found); told(); } }, () => {}, options);
}

// halt is for a page that closes. The next one goes on by itself. After stop someone has to press again.
export function halt() {
  if (watcher !== null) navigator.geolocation.clearWatch(watcher);
  watcher = null;
  Object.assign(me, { at: null, on: false, asking: false });
}
export function stop() { halt(); me.problem = ''; localStorage.removeItem(KEY); }

// before is true if someone turned it on here earlier, and the browser would not ask them.
export async function before() {
  if (localStorage.getItem(KEY) !== 'on') return false;
  try { return (await navigator.permissions.query({ name: 'geolocation' })).state === 'granted'; } catch { return false; }
}

export async function loadBase() {
  if (!mayKnow()) return;
  base.place = (await get('/v1/station/place')).place || null;
  base.loaded = true;
}

export const sizes = [['close', 'To about 100 m', 0.001], ['exact', 'As exact as it can', 0], ['near', 'To about 1 km', 0.01], ['area', 'To about 10 km', 0.1]];

// put says where the station is: here, or at a place on the map.
export async function put(found, source, exact) {
  const accuracy = found.accuracy ?? found.accuracy_m;
  if (accuracy > VAGUE) throw new Error(source === 'map' ? 'That is too far off to help. Zoom in further first.' : 'This device does not know well enough where it is. Point at the station on the map, or do this with a phone beside it.');
  base.place = (await replace('/v1/station/place', { ...rounded({ ...found, accuracy }, sizes.find(([id]) => id === exact)[2]), source })).place;
}
export async function unput() { await remove('/v1/station/place'); base.place = null; }

const feet = (m) => { const f = m / 0.3048; return (Math.round(f / (f < 1000 ? 10 : 100)) * (f < 1000 ? 10 : 100)).toLocaleString('en-US'); };
const few = (n) => Number(n.toFixed(n < 10 ? 1 : 0)).toLocaleString('en-US');
// short is a distance that someone can walk by.
export const short = (m) => (m < 995 ? `${Math.max(10, Math.round(m / 10) * 10)} m (${feet(m)} feet)` : `${few(m / 1000)} km (${few(m / 1609.344)} miles)`);

// apart says where this device is, seen from the station. Closer than both are exact there is no direction.
export function apart() {
  if (!me.at || !base.place) return null;
  const [m, sure] = [distance(base.place, me.at), base.place.accuracy_m + me.at.accuracy_m];
  return m > sure ? { m, far: short(m), direction: toward(base.place, me.at) } : { m, far: short(sure), direction: '' };
}

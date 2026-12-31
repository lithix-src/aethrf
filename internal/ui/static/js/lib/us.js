// Where we are, if someone shared it. The station keeps it, and this page only repeats it. The
// browser rounds a location before it leaves, so the station never gets more than was chosen.
import { arrived, forgetStation } from './along.js';
import { get, replace, remove } from './api.js';
import { isOwner, now, state } from './store.js';
import { span } from './format.js';

export const us = { place: null, following: false, asking: false, problem: '' };
export const mayKnow = () => isOwner() || Boolean(state.me?.scopes.includes('locate'));
export const mayShare = () => mayKnow() && state.me.kind !== 'broker';
// A browser gives its location only to a page that came encrypted, or from the computer itself.
export const canAsk = () => isSecureContext && 'geolocation' in navigator;

export const exactness = [['exact', 'As exact as it can', 0], ['near', 'To about 1 km', 0.01], ['area', 'To about 10 km', 0.1]];
const KEY = 'aetherrf.exactness';
export const exactly = () => (exactness.some(([id]) => id === localStorage.getItem(KEY)) ? localStorage.getItem(KEY) : 'near');
export const setExactly = (id) => localStorage.setItem(KEY, id);

const ROUGH = 0.1; // Degrees, of where the station was. About 10 km.
const WORST = 100_000;
const EVERY = 60_000; // While following, at least this often, and sooner after a move.
const SOONEST = 15_000;
const MOVED = 25;
const rad = Math.PI / 180;
const step = (n, size) => Number((Math.round(n / size) * size).toFixed(5));

// rounded moves a location to the middle of a square of the chosen size, and says how far off that can be.
export function rounded({ latitude, longitude, accuracy }, size) {
  if (!size) return { latitude: step(latitude, 1e-5), longitude: step(longitude, 1e-5), accuracy_m: Math.ceil(accuracy) };
  const lat = step(latitude, size);
  const wide = size / Math.max(0.05, Math.cos(lat * rad));
  const lon = Math.max(-180, Math.min(180, step(longitude, wide)));
  return { latitude: lat, longitude: lon, accuracy_m: Math.ceil(accuracy + size * 79_000) };
}

export function distance(a, b) {
  const [p, q] = [a.latitude * rad, b.latitude * rad];
  const half = Math.sin((q - p) / 2) ** 2 + Math.cos(p) * Math.cos(q) * Math.sin(((b.longitude - a.longitude) * rad) / 2) ** 2;
  return 2 * 6_371_008.8 * Math.asin(Math.min(1, Math.sqrt(half)));
}

const winds = ['north', 'northeast', 'east', 'southeast', 'south', 'southwest', 'west', 'northwest'];
export function toward(a, b) {
  const [p, q, turn] = [a.latitude * rad, b.latitude * rad, (b.longitude - a.longitude) * rad];
  const angle = Math.atan2(Math.sin(turn) * Math.cos(q), Math.cos(p) * Math.sin(q) - Math.sin(p) * Math.cos(q) * Math.cos(turn)) / rad;
  return winds[Math.round((angle + 360) / 45) % 8];
}

const few = (n) => Number(n.toFixed(n < 10 ? 1 : 0)).toLocaleString('en-US');
export const far = (m) => (m < 1000 ? `${Math.max(100, Math.round(m / 100) * 100)} m` : `${few(m / 1000)} km (${few(m / 1609.344)} miles)`);
export const away = (m, direction) => (direction ? `${far(m)} ${direction}` : `within ${far(m)}, too close to say in which direction`);

// fromUs says how far away something is that said where it is. It is empty if nobody shared where we are.
export function fromUs(there) {
  if (!us.place || there.latitude === undefined) return '';
  const m = distance(us.place, there);
  const sure = us.place.accuracy_m + 100;
  return m > sure ? away(m, toward(us.place, there)) : away(sure);
}

export async function load() {
  if (!mayKnow()) { us.place = null; return; }
  us.place = (await get('/v1/place')).place || null;
}

let sending = null; // Forgetting waits for it, so that nothing arrives afterwards.
export async function share(found, source) {
  const place = rounded(found, exactness.find(([id]) => id === exactly())[2]);
  if (place.accuracy_m > WORST) throw new Error(`This device knows only within ${far(place.accuracy_m)} where it is. That is too far off to help. Point at the place on the map instead.`);
  sending = replace('/v1/place', { ...place, source });
  us.place = (await sending).place;
  await arrived(place, rounded(found, ROUGH), distance).catch(() => {}); // Then it asks after the next one.
}

export const reasons = { 1: 'The browser did not allow it. Allow the location for this page in the browser’s settings, and try again.', 2: 'This device cannot tell where it is at the moment.', 3: 'This device did not find out where it is in time. Try again, or point at the place on the map.' };

// ask gets the location once.
export async function ask() {
  us.problem = '';
  us.asking = true;
  try {
    const at = await new Promise((resolve, reject) => { navigator.geolocation.getCurrentPosition(resolve, (e) => reject(new Error(reasons[e.code])), { enableHighAccuracy: exactly() === 'exact', timeout: 20_000, maximumAge: us.place ? 0 : 30_000 }); });
    await share(at.coords, 'device');
  } catch (err) { us.problem = err.message; } finally { us.asking = false; }
}

let watcher = null;
let last = { at: 0, coords: null };

// follow shares again after a move, on every screen, until the page closes or someone stops it.
export function follow() {
  stopFollowing();
  us.problem = '';
  us.following = true;
  watcher = navigator.geolocation.watchPosition(async ({ coords }) => {
    const [at, before] = [Date.now(), last];
    if (before.coords && (at - before.at < SOONEST || (at - before.at < EVERY && distance(before.coords, coords) < MOVED))) return;
    last = { at, coords };
    const mine = watcher;
    try { await share(coords, 'device'); us.problem = ''; } catch (err) { if (mine === watcher) us.problem = err.message; }
  }, (e) => { us.problem = reasons[e.code]; if (e.code === 1) stopFollowing(); }, { enableHighAccuracy: exactly() === 'exact', maximumAge: 10_000 });
}

export function stopFollowing() {
  if (watcher !== null) navigator.geolocation.clearWatch(watcher);
  [watcher, last, us.following] = [null, { at: 0, coords: null }, false];
}

export async function forgetUs() {
  stopFollowing();
  us.problem = '';
  forgetStation();
  await sending?.catch(() => {});
  try { await remove('/v1/place'); us.place = null; } catch (err) { us.problem = err.message; }
}

export const signedOut = () => { stopFollowing(); forgetStation(); Object.assign(us, { place: null, problem: '' }); };
export const age = () => (us.place ? span(now() - Date.parse(us.place.shared_at)) : '');

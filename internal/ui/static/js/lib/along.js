// Whether the station came along when a person is somewhere else. Only a person knows that, so this only
// finds out when to ask. Where the station was is remembered on this device alone, to about 10 km.
import { get } from './api.js';
import { begin } from './fresh.js';
import { can, isOwner, mayScan, now } from './store.js';

const KEY = 'aetherrf.station-was';
const FAR = 10_000; // Meters.
const ARRIVED = 10 * 60_000; // While someone keeps sharing, this long at one place.
const NEAR = 2_000;

let spot = null; // Where the person is now, and since when.
let metres = 0; // How far that is from where the station was. 0 if there is nothing to ask.

const read = () => { try { return JSON.parse(localStorage.getItem(KEY)) || {}; } catch { return {}; } };
const write = (kept) => localStorage.setItem(KEY, JSON.stringify(kept));
const between = (measure, a, b) => Math.max(0, measure(a, b) - a.accuracy_m - b.accuracy_m);
const mayAsk = () => mayScan() && (isOwner() || can('manage'));

// arrived is told each place that this device shares, and that place to about 10 km.
export async function arrived(place, rough, measure) {
  if (!spot || between(measure, spot, place) > NEAR) spot = { ...place, since: Date.now() };
  metres = 0;
  const { station, stayed } = read();
  if (!station || !mayAsk()) { if (!station) write({ station: { ...rough, at: now() } }); return; }
  if (between(measure, station, place) <= FAR || (stayed && between(measure, stayed, place) <= FAR)) return;
  const mine = spot;
  const { moved_at: at } = await get('/v1/refresh');
  if (mine !== spot) return;
  // Someone said it already, on another device.
  if (at && Date.parse(at) > station.at) write({ station: { ...rough, at: now() } });
  else [metres, spot.rough] = [measure(station, place), rough];
}

// asked is how far it is, if it is time to ask.
export const asked = (following) => (metres && (!following || Date.now() - spot.since >= ARRIVED) ? metres : 0);

export async function came() {
  await begin(true);
  write({ station: { ...spot.rough, at: now() } });
  metres = 0;
}
export function stayed() {
  write({ ...read(), stayed: spot.rough });
  metres = 0;
}
export function forgetStation() {
  localStorage.removeItem(KEY);
  [spot, metres] = [null, 0];
}

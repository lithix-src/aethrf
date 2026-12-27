// Works out what changed at one frequency, and when, from stored sweeps alone.
import { comparable, ENOUGH, levelAt, quantile } from './spectra.js';

const good = (v) => !Number.isNaN(v);

// follow compares the sweeps of a window with those before it. Both lists are oldest first.
export function follow(hz, window, before) {
  const latest = window.at(-1);
  if (!latest) return { points: [], reference: [], typical: null };
  const point = (s) => ({ t: s.from, db: levelAt(s, hz), id: s.id });
  const alike = (s) => s.source === 'profile_default' && comparable(s, latest);
  const points = window.filter(alike).map(point);
  let reference = before.filter(alike).map(point);
  // A young station has nothing from before. Its first half then serves as the reference.
  const within = reference.length < ENOUGH && points.length >= 2 * ENOUGH;
  if (within) reference = points.slice(0, Math.floor(points.length / 2));
  const levels = reference.map((p) => p.db).filter(good);
  const out = { points, reference, within, left: window.length - points.length, typical: null, now: points.findLast((p) => good(p.db)) };
  if (levels.length < ENOUGH || !out.now) return out;
  out.typical = { low: quantile(levels, 0.1), mid: quantile(levels, 0.5), high: quantile(levels, 0.9) };
  out.change = out.now.db - out.typical.mid;
  out.shift = shift(within ? [] : reference, points, out.typical);
  return out;
}

// shift finds the unbroken run of sweeps, up to the latest, that lie outside the typical
// range on one side.
function shift(reference, points, typical) {
  const margin = Math.max(3, (typical.high - typical.low) / 2);
  const side = (db) => (db > typical.high + margin ? 1 : db < typical.low - margin ? -1 : 0);
  const all = [...reference, ...points].filter((p) => good(p.db));
  const way = side(all.at(-1).db);
  if (!way) return null;
  let first = all.length - 1;
  while (first > 0 && side(all[first - 1].db) === way) first--;
  return { up: way > 0, since: all[first].t, last: all.at(-1).t, count: all.length - first, whole: first === 0 };
}

const JUMP = 10; // The station highlights records with the same limits: internal/changes/jumps.go.
const HOLD = 3;
const RECENT = 12;

// jumps finds where a level moved and then stayed for at least HOLD sweeps. Points are oldest first.
export function jumps(points) {
  const all = points.filter((p) => good(p.db));
  const middle = (list) => quantile(list, 0.5);
  const out = [];
  let held = [];
  for (let k = 0; k < all.length; k++) {
    const { db } = all[k];
    const was = middle(held);
    if (held.length < HOLD) { held.push(db); continue; }
    if (Math.abs(db - was) < JUMP) { held = [...held.slice(1 - RECENT), db]; continue; }
    const next = all.slice(k, k + HOLD).map((p) => p.db);
    if (next.length < HOLD) break;
    if (!next.every((v) => (v - was) * (db - was) > 0 && Math.abs(v - was) >= JUMP)) continue;
    out.push({ t: all[k].t, before: was, after: middle(next), up: db > was });
    held = next;
    k += HOLD - 1;
  }
  return out;
}

// company counts, for each jump, the other frequencies that jumped the same way within one sweep.
export function company(found, others, cadence) {
  return found.map((j) => ({ ...j, with: others.filter((list) => list.some((o) => o.up === j.up && Math.abs(o.t - j.t) < 1.5 * cadence)).length, of: others.length }));
}

// outages joins neighboring blind segments of one cause, since a faulty radio is retried
// at every slot.
export function outages(segments, blind) {
  const out = [];
  for (const g of segments.filter((s) => blind.includes(s.state))) {
    const last = out.at(-1);
    if (last && last.state === g.state && last.reason === g.reason && g.from - last.to < 1000) last.to = g.to;
    else out.push({ ...g });
  }
  return out;
}

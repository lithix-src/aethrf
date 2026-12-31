// What the page knows about the station right now. It asks again every second, only with
// reads. Views never poll by themselves.
import { get, NoAnswer, Refused } from './api.js';

export const state = {
  me: null, station: null, radios: [], duties: [], profiles: [], jobs: [], latest: null, classes: [], levels: [],
  plan: { bands: [], types: [] }, finds: [], config: null, clients: [], grants: [], silentSince: 0,
};

let skew = 0;
let timer = 0;
let round = 0;
let generation = 0;
const listeners = new Set();

export const now = () => Date.now() + skew;
export const can = (scope) => state.me?.scopes.includes(scope) ?? false;
export const isOwner = () => state.me?.kind === 'owner';
export const mayScan = () => can('submit') && state.me.kind !== 'broker';
// Live view holds the receiver until someone ends it, so it needs a permission of its own.
export const mayGoLive = () => mayScan() && (isOwner() || can('live'));
export const mayUse = (recipe) => isOwner() || Boolean(state.me?.profiles?.includes(recipe?.id) || (state.me?.profiles?.includes('finder') && /^(find-|reception-check$|look-closer$)/.test(recipe?.id)));
export const listener = () => state.profiles.find((p) => p.broadcast_audio && mayUse(p));
export const canListen = () => state.classes.some((c) => c.class === 'broadcast_audio' && c.available);
// The same for television.
export const viewer = () => state.profiles.find((p) => p.broadcast_tv && mayUse(p));
export const canWatch = () => state.classes.some((c) => c.class === 'broadcast_tv' && c.available);
export const advanced = () => Boolean(state.config?.ui.advanced_rf_controls);
export const simulated = () => state.station?.mode === 'simulation';
// working is about the first radio, main. mayWork is true while any radio may work.
export const working = () => !['error', 'unavailable'].includes(state.station?.receiver.state);
export const mayWork = () => state.radios.some((r) => !['error', 'unavailable'].includes(r.state));
export const activeDuties = () => state.duties.filter((d) => d.state === 'active');
export const profile = (id) => state.profiles.find((p) => p.id === id) || state.finds.flatMap((e) => [e.recipe, e.decoder]).find((p) => p?.id === id);
const shorts = { 'reception-check': 'Reception check', 'look-closer': 'Closer look', 'find-aircraft-short': 'Aircraft messages, short', 'find-ship-short': 'Ship messages (AIS), short', 'find-devices-433-short': 'Sensors and remotes, 433.92 MHz, short' };
export const title = (id) => profile(id)?.title || shorts[id] || id;
// Each radio does one thing at a time. The first of these started first.
export const allRunning = () => state.jobs.filter((j) => j.state === 'running' || j.state === 'stopping').sort((a, b) => (a.started_at || '').localeCompare(b.started_at || ''));
export const running = () => allRunning()[0];
export const waiting = () => state.jobs.filter((j) => j.state === 'queued').reverse();
export const nextDuty = () => activeDuties().sort((a, b) => a.next_due_at.localeCompare(b.next_due_at))[0];

export function subscribe(f) {
  listeners.add(f);
  return () => listeners.delete(f);
}

const quietly = (promise, fallback) => promise.catch((err) => {
  if (err instanceof Refused && err.status !== 401) return fallback;
  throw err;
});

// slow asks for what changes rarely. `known` is when it is clear who is signed in.
async function slow(known) {
  const [duties, profiles, latest] = await Promise.all([get('/v1/duties'), get('/v1/profiles'), get('/v1/observations', { limit: 1 }), audit(known)]);
  Object.assign(state, { duties: duties.duties, profiles: profiles.profiles, latest: latest.observations[0] || null });
}

async function audit(known) {
  await known;
  if (!can('audit')) return;
  const [config, clients, grants] = await Promise.all([get('/v1/admin/configuration'), get('/v1/admin/clients'), get('/v1/admin/grants')]);
  Object.assign(state, { config, clients: clients.clients, grants: grants.grants });
}

async function fast() {
  const [station, { receivers }, ...lists] = await Promise.all([
    get('/v1/station'), get('/v1/receivers'),
    ...['queued', 'running', 'stopping'].map((job) => quietly(get('/v1/jobs', { state: job }), { jobs: [] })),
  ]);
  skew = Date.parse(station.now) - Date.now();
  Object.assign(state, { station, radios: receivers, jobs: lists.flatMap((l) => l.jobs) });
}

// refresh asks for everything now, for example after something was changed.
export async function refresh() {
  await fast();
  await slow();
  notify();
}

// whoAmI asks again who the station takes this page for, after root was unlocked or locked.
export async function whoAmI() {
  state.me = await get('/v1/me');
  await refresh();
}

function notify() { for (const f of listeners) f(); }

// Each question wakes the radio of a phone, so there it asks less often while nothing goes on.
const fingers = matchMedia('(hover: none) and (pointer: coarse)');
const resting = () => fingers.matches && !state.silentSince && !state.jobs.length && !state.radios.some((r) => r.active_job_id);

async function poll(mine) {
  const working = () => state.radios.map((r) => r.active_job_id).join();
  const active = working();
  try {
    await fast();
    if (round++ % 4 === 0 || active !== working()) await slow();
    state.silentSince = 0;
  } catch (err) {
    if (err instanceof NoAnswer) state.silentSince ||= Date.now();
    else if (!(err instanceof Refused)) throw err;
  }
  if (mine !== generation) return;
  notify();
  timer = setTimeout(() => poll(mine), document.hidden ? 5000 : resting() ? 3000 : 1000);
}

export async function start() {
  stop();
  // All at once, because over a phone's connection each step takes as long as a whole answer.
  const me = get('/v1/me').then((found) => { state.me = found; });
  const [about, plan, finder] = await Promise.all([get('/v1/capabilities'), get('/v1/bands'), get('/v1/finder'), me, fast(), slow(me)]);
  Object.assign(state, { plan, finds: finder.entries, classes: about.profile_classes, levels: about.permission_levels });
  notify();
  round = 1;
  const mine = ++generation;
  timer = setTimeout(() => poll(mine), 1000);
}

export function stop() {
  generation++;
  clearTimeout(timer);
}

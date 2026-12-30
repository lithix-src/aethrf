// The broadcasts that this page plays beside the one of live.js. They have no sound, because two at
// once are noise: hear() makes one of them the main one, and that one takes its place here. Each is a
// session of its own for the station. Nothing here starts by itself either.
import { get, lines, newKey, NoAnswer, post, Refused } from './api.js';
import { why } from './faults.js';
import { before, going, hearing, join, letGo, live, mayFinish, watch, watching } from './live.js';
import { onRadio } from './radios.js';
import { speaker } from './sound.js';
import { allRunning, profile, refresh, state } from './store.js';
import { smallTube, tube } from './tube.js';

// A browser keeps only six connections to one address open, and each of these takes one.
export const MOST = 3;

let list = []; // { job, status, phase, tube }
const ended = new Set(); // Job IDs. The list of jobs of this page can be some seconds old.
export const beside = { asking: false, problem: '', ended: '' };
export const others = () => list;

const listeners = new Set();
export function onBeside(f) {
  listeners.add(f);
  return () => listeners.delete(f);
}
const tell = () => { for (const f of listeners) f(); };

const broadcast = (job) => { const p = profile(job.profile_id); return Boolean(p?.broadcast_audio || p?.broadcast_tv); };
const isTV = (job) => Boolean(profile(job.profile_id)?.broadcast_tv);
export const tunedTo = (one) => one.status?.television?.frequency_hz || one.status?.frequency_hz || one.job?.tune?.frequency_hz
  || (profile(one.job?.profile_id)?.broadcast_audio || profile(one.job?.profile_id)?.broadcast_tv)?.frequency_hz;

// receiving is what the radio of the main session takes in. Others can join only there.
const around = (job) => state.radios.map((r) => r.receiving).find((r) => r?.jobs.some((one) => one.job_id === job?.id));
export const receiving = () => around(live.job);

// add asks for one more. It starts at once or not at all, so that nobody waits for a surprise. With
// room the radio may be tuned between two channels, which stops what this login has there for a second.
export async function add(hz, program, room = false) {
  if (beside.asking) return;
  Object.assign(beside, { asking: true, problem: '', ended: '' });
  tell();
  try {
    const { broadcasts: [one] } = await get('/v1/together', { frequency_hz: hz, profile_id: live.job.profile_id, ...(room && { make_room: true }) });
    if (!one.fits) throw new Error(one.detail);
    const body = { profile_id: live.job.profile_id, ...onRadio(), live: true, start_within_seconds: 0, ...(room && { make_room: true }), tune: { frequency_hz: hz, ...(program && { program }) } };
    const key = newKey();
    const job = await post('/v1/jobs', body, key).catch((err) => {
      if (err instanceof NoAnswer) return post('/v1/jobs', body, key); // The same key cannot start two.
      throw err;
    });
    follow(job);
    refresh().catch(() => {});
  } catch (err) {
    beside.problem = err instanceof Refused && err.code === 'declined' ? why(err.reason) : err.message;
  }
  beside.asking = false;
  tell();
}

function follow(job) {
  if (live.job?.id === job.id || list.some((one) => one.job.id === job.id)) return;
  const one = { job, status: null, phase: 'waiting', tube: isTV(job) ? smallTube() : null, connection: null };
  one.tube?.quietly();
  list = [...list, one];
  read(one);
  tell();
}

async function read(one) {
  while (list.includes(one)) {
    one.connection = new AbortController();
    try {
      await lines(`/v1/jobs/${one.job.id}/live`, one.connection.signal, (message) => { if (list.includes(one)) take(one, message); });
    } catch (err) {
      if (!(err instanceof NoAnswer || err instanceof Refused && err.code === 'invalid_state')) { over(one, err.message); return; }
      one.phase = 'lost';
      tell();
    }
    if (!list.includes(one)) return;
    await new Promise((done) => { setTimeout(done, 400); });
    try {
      const job = await get(`/v1/jobs/${one.job.id}`);
      if (!['queued', 'running', 'stopping'].includes(job.state)) { over(one, why(job.reason)); return; }
    } catch { /* Asked again. */ }
  }
}

function take(one, message) {
  if (message.type === 'video') one.tube?.take(message);
  else if (message.type === 'end') over(one, message.reason && why(message.reason));
  else if (message.type === 'status') {
    Object.assign(one, { status: message, phase: one.phase === 'ending' ? 'ending' : 'on' });
    tell();
  }
}

// off stops reading one here. The station does not notice at once, so another may go on with it.
function off(one) {
  list = list.filter((o) => o !== one);
  one.connection?.abort();
  one.tube?.close();
}

function over(one, reason) {
  if (!list.includes(one)) return;
  off(one);
  ended.add(one.job.id);
  if (one.phase !== 'ending') beside.ended = reason || 'One of the broadcasts ended.';
  tell();
  refresh().catch(() => {});
}

// stop ends one, and keeps what was measured, as Stop does for the main one.
export async function stop(one) {
  one.phase = 'ending';
  tell();
  try { await post(`/v1/jobs/${one.job.id}/finish`); } catch (err) {
    if (err instanceof Refused && err.code === 'invalid_state') return; // It had ended.
    one.phase = 'on';
    beside.problem = err.message;
    tell();
  }
}

// hear makes one the main broadcast. It is called from a click, which is when a browser allows sound.
export function hear(one) {
  const old = going() && live.phase !== 'ending' ? live.job : null;
  if (one.tube) tube.expect();
  else speaker.on();
  promote(one);
  if (old && broadcast(old)) follow(old);
}

function promote(one) {
  off(one);
  letGo();
  join(one.job);
  tell();
}

// restore takes up what this login had running, for example after a reload.
export function restore() {
  if (!going() || !(hearing() || watching())) return;
  for (const job of allRunning()) if (job.live && !ended.has(job.id) && mayFinish(job) && broadcast(job) && list.length < MOST) follow(job);
}

// Another station replaces the main one. What cannot be received with it ends first, or it would wait.
before(async (request) => {
  const r = around(list[0]?.job);
  const hz = request.tune?.frequency_hz;
  if (hz && r && hz >= r.from_hz && hz <= r.to_hz && profile(request.profile_id)?.class === r.class) return;
  for (const one of list) {
    off(one);
    ended.add(one.job.id);
    try { await post(`/v1/jobs/${one.job.id}/finish`); } catch (err) { if (err instanceof NoAnswer) throw err; }
  }
  tell();
});

// When the main one ends, the next one takes its place, so that nothing plays without its buttons.
watch((what) => {
  if (what !== 'state' || live.phase !== 'over' || !live.job) return;
  ended.add(live.job.id);
  if (list.length && live.end) {
    const kept = live.end.observation_id;
    beside.ended = kept ? 'The other broadcast ended and is saved under Records.' : 'The other broadcast ended.';
    promote(list[0]);
  }
});

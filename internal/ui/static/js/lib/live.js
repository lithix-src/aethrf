// The one live session this page watches. Watching keeps it going, also while another
// screen is open. Closing the page lets it end by itself. Nothing here starts by itself
// either: start is called only from a click.
import { get, lines, newKey, NoAnswer, post, Refused, replace } from './api.js';
import { why } from './faults.js';
import { bounds, decode } from './spectra.js';
import { album } from './album.js';
import { speaker } from './sound.js';
import { tube } from './tube.js';
import { can, isOwner, profile, refresh, state } from './store.js';

// phase: none, asking, waiting, on, lost, ending, over
const fresh = () => ({ phase: 'none', job: null, status: null, frame: null, highest: null, range: null, read: null, end: null, problem: '' });
export const live = fresh();

const listeners = new Set();
// watch calls f('frame') for a new spectrum and f('state') for everything else.
export function watch(f) {
  listeners.add(f);
  return () => listeners.delete(f);
}
const tell = (what) => { for (const f of listeners) f(what); };

speaker.onchange(() => tell('state'));
tube.watch(() => tell('state'));
album.watch(() => tell('state'));

function set(values) {
  Object.assign(live, values);
  tell('state');
}

export const going = () => ['asking', 'waiting', 'on', 'lost', 'ending'].includes(live.phase);
export const watching = () => Boolean(profile(live.job?.profile_id)?.broadcast_tv || live.status?.television);
export const picturing = () => Boolean(profile(live.job?.profile_id)?.iss_sstv || live.status?.pictures !== undefined);
export const hearing = () => !watching() && !picturing() && Boolean(live.status?.frequency_hz || live.job?.tune || profile(live.job?.profile_id)?.broadcast_audio);
export const mayFinish = (job) => isOwner() || can('live') && job.client_id === state.me.client_id;

// before is called with a new request, ahead of it. What plays beside this session may have to end.
const firsts = [];
export const before = (f) => firsts.push(f);

let turn = 0;
let connection = null;
const pause = (ms) => new Promise((done) => { setTimeout(done, ms); });

// start asks for a session. A session that is already open ends first.
export async function start(body) {
  if (live.phase === 'asking') return;
  const last = going() ? live.job : null;
  const heard = live.status;
  drop();
  const mine = turn;
  set({ ...fresh(), phase: 'asking' });
  const request = { ...body, live: true, start_within_seconds: 60 };
  const key = newKey();
  try {
    if (last) await leave(last, heard);
    for (const f of firsts) await f(request);
    // The same key, so that a lost reply cannot start two.
    const job = await post('/v1/jobs', request, key).catch((err) => {
      if (err instanceof NoAnswer) return post('/v1/jobs', request, key);
      throw err;
    });
    if (mine === turn) follow(job, mine);
    refresh().catch(() => {});
  } catch (err) {
    if (mine === turn) set({ phase: 'over', problem: `Not started. ${err instanceof Refused && err.code === 'declined' ? why(err.reason) : err.message}` });
  }
}

// leave ends the session before a new one. Moving on from a station keeps nothing, unless
// sound was recorded. A look for pictures is kept, because that nothing came is worth knowing.
async function leave(job, status) {
  const keep = status?.pictures !== undefined || !(status?.frequency_hz || status?.television) || status.recorded_seconds > 0 || !(isOwner() || can('cancel'));
  try { await post(`/v1/jobs/${job.id}/${keep ? 'finish' : 'cancel'}`); } catch (err) { if (err instanceof NoAnswer) throw err; /* It had ended. */ }
}

function drop() {
  turn++;
  tube.stop();
  album.clear();
  connection?.abort();
}

// join watches a session that is running already, for example after a reload.
export function join(job) {
  if (live.job?.id === job.id && going()) return;
  drop();
  set(fresh());
  follow(job, turn);
}

async function follow(job, mine) {
  set({ job, phase: 'waiting', problem: '' });
  while (mine === turn) {
    connection = new AbortController();
    try {
      await lines(`/v1/jobs/${job.id}/live`, connection.signal, (message) => { if (mine === turn) take(message); });
    } catch (err) {
      if (mine !== turn) return;
      if (err instanceof NoAnswer) set({ phase: 'lost' });
      else if (!(err instanceof Refused && err.code === 'invalid_state')) { set({ phase: 'over', problem: err.message }); return; }
    }
    if (mine !== turn || live.phase === 'over') return;
    await pause(400);
    try {
      job = await get(`/v1/jobs/${job.id}`);
      if (mine !== turn) return;
      if (!['queued', 'running', 'stopping'].includes(job.state)) { set({ job, phase: 'over', end: job }); return; }
      if (job.state === 'queued') set({ job, phase: 'waiting' });
    } catch { /* Asked again. */ }
  }
}

function take(message) {
  switch (message.type) {
    case 'status':
      Object.assign(live, { status: message });
      if (live.phase !== 'ending') live.phase = 'on';
      tell('state');
      break;
    case 'spectrum': {
      const frame = { ...decode(message), at: Date.parse(message.at) };
      const same = live.highest?.length === frame.levels.length;
      live.highest = same ? live.highest.map((v, i) => (Number.isNaN(v) || frame.levels[i] > v ? frame.levels[i] : v)) : Float32Array.from(frame.levels);
      const [low, high] = bounds(frame.levels);
      // The scale only ever grows, so that the line moves and not the axis.
      live.range = same ? [Math.min(low, live.range[0]), Math.max(high, live.range[1])] : [low, high];
      live.frame = frame;
      tell('frame');
      break;
    }
    case 'audio':
      if (live.status?.sample_rate_hz) speaker.play(message.data, live.status.sample_rate_hz);
      break;
    case 'video':
      tube.take(message);
      break;
    case 'picture':
      album.take(message);
      break;
    case 'aircraft':
    case 'ships':
    case 'devices':
      set({ read: { kind: message.type, messages: message.messages, list: message[message.type] } });
      break;
    case 'end':
      tube.close();
      set({ phase: 'over', end: message });
      refresh().catch(() => {});
      break;
    default: // A later version may send more.
  }
}

// finish ends a session and keeps what it measured. "Stopping" becomes "stopped" only when
// the station says so.
export async function finish(job = live.job) {
  const own = live.job?.id === job.id;
  if (own) set({ phase: 'ending', problem: '' });
  try {
    await post(`/v1/jobs/${job.id}/finish`);
  } catch (err) {
    if (own && err instanceof Refused && err.code === 'invalid_state') return; // It had ended, and follow finds out how.
    if (!own) throw err;
    set({ phase: 'on', problem: err instanceof NoAnswer ? 'The station did not answer. It may still be running: press Stop again.' : err.message });
  }
}

export async function record(on) {
  try {
    await replace(`/v1/jobs/${live.job.id}/recording`, { on });
    Object.assign(live.status, { recording: on });
    set({ problem: '' });
  } catch (err) { set({ problem: err.message }); }
}

// letGo stops watching without ending the session, for someone who goes on watching it elsewhere.
export function letGo() {
  drop();
  set(fresh());
}

export const forget = letGo;

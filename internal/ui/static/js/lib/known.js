// The public broadcasts that arrive here or that someone keeps, as the station lists them. Asking
// for the list never uses the receiver. All views share one copy, and renew it while they are open.
import { get, remove, replace } from './api.js';
import { state } from './store.js';

const AGAIN = 30_000; // Milliseconds. Someone else may look, or keep a channel, meanwhile.
const SHORT = 8;

let kinds = [];
let asked = 0;
let seen;

export const kind = (type) => kinds.find((k) => k.type === type) || { type, title: '', summary: '', channels: [], unreadable: [], look_with: [] };

// short is the start of a list, and everything that someone keeps or that another source found.
export const short = (k) => k.channels.filter((c, i) => i < SHORT || c.kept || c.detected_by.some((d) => d.by === 'source' && d.state === 'found'));

// arriving returns the frequencies of a type that were there when someone looked.
export const arriving = (...types) => types.flatMap((type) => kind(type).channels).filter((c) => ['here', 'missed', 'old'].includes(c.state)).map((c) => c.frequency_hz);

export async function load() {
  [asked, seen] = [Date.now(), state.latest?.id];
  kinds = (await get('/v1/channels', { limit: 50 })).kinds;
}

// renew asks again after a new record, or if the list is some time old. Without an answer the old one stays.
export function renew() {
  if (seen !== state.latest?.id || Date.now() - asked > AGAIN) load().catch(() => {});
}

const path = (hz) => `/v1/admin/channels/${hz}`;
export async function keep(hz, name) { await replace(path(hz), name ? { name } : {}); await load(); }
export async function forget(hz) { await remove(path(hz)); await load(); }

// asks returns what the station makes of a channel, a frequency or a name that someone typed.
export const asks = async (q) => (await get('/v1/channels', { q, limit: 1 })).asked;

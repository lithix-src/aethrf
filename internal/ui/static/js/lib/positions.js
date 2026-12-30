// Where aircraft and ships were: from records, and from the live session of this page while
// it lasts. A position is only ever what a sender said, with the time at which it said it.
import { get, there } from './api.js';
import { live, watch } from './live.js';

const one = { aircraft: 'aircraft', ships: 'ship' };
export const located = Object.keys(one);
export const idOf = (kind, sender) => `${kind}:${sender.mmsi || `${sender.address_kind}:${sender.address}`}`;

const place = (kind, sender, record) => ({ key: idOf(kind, sender), kind, sender, record, at: Date.parse(sender.position_at) });
const placed = (sender) => sender.latitude !== undefined && sender.longitude !== undefined;

// A live list drops whoever was silent for a while. The map keeps them until the session
// ends: then the record has them, or nothing does, if it was cancelled.
const session = new Map();
let job = null;
watch((what) => {
  if (what !== 'state') return;
  if (live.job?.id !== job || ['none', 'over'].includes(live.phase)) { session.clear(); job = live.job?.id; }
  if (live.phase !== 'over' && located.includes(live.read?.kind)) for (const s of live.read.list.filter(placed)) session.set(idOf(live.read.kind, s), place(live.read.kind, s, null));
});

const since = (hours, now) => new Date(now - hours * 3600_000).toISOString();
export async function recent(hours, kind, now) {
  const answer = await get('/v1/positions', { from: since(hours, now), kind });
  return { looked: answer.looked, omitted: answer.omitted, list: answer.positions.map((p) => place(p.kind, p[one[p.kind]], p.observation_id)) };
}

// elsewhere asks the owner's other stations for the same. Each place says which one heard it, and
// is not joined with the same sender of another station. One that does not answer says why.
export const elsewhere = (others, hours, kind, now) => Promise.all(others.map(async (o) => {
  try {
    const answer = await there(o.id, '/v1/positions', { from: since(hours, now), kind });
    return { ...o, looked: answer.looked, list: answer.positions.map((p) => { const at = place(p.kind, p[one[p.kind]], p.observation_id); return { ...at, key: `${o.id}/${at.key}`, by: o }; }) };
  } catch (err) { return { ...o, looked: {}, list: [], problem: err.message }; }
}));

// ofRecord returns the places in one record, in the same form.
export async function ofRecord(id) {
  const o = await get(`/v1/observations/${id}`);
  const kind = o.decoded?.kind;
  if (!located.includes(kind)) return { record: o, looked: {}, omitted: 0, list: [] };
  const all = (await get(`/v1/observations/${id}/${kind}`))[kind];
  const list = all.filter(placed).map((s) => place(kind, s, id));
  return { record: o, looked: { [kind]: { records: 1, last_ended_at: o.ended_at, senders: all.length, with_position: list.length } }, omitted: 0, list };
}

// withLive adds what the live session heard. The newer position of a sender wins.
export function withLive(list, kind) {
  const all = new Map(list.map((p) => [p.key, p]));
  for (const p of session.values()) if ((!kind || p.kind === kind) && !(all.get(p.key)?.at > p.at)) all.set(p.key, p);
  return [...all.values()].sort((a, b) => b.at - a.at);
}

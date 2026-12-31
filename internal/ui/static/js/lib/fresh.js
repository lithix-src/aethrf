// How current everything is that can be received here, and what is new, as the station says it. Asking
// for it never uses the receiver. All views share one copy, and renew it while they are open.
import { get, post, remove, replace } from './api.js';
import { state } from './store.js';

const AGAIN = 30_000; // Milliseconds.
const MINE = 'aetherrf.refresh';
const DURING = 2_000; // While a round runs.

export const fresh = { now: null };
let asked = 0;
let seen;

export const under = () => ['running', 'waiting'].includes(fresh.now?.round?.state);

export async function load() {
  [asked, seen] = [Date.now(), state.latest?.id];
  fresh.now = await get('/v1/refresh');
}

// askedFresh asks at once, for a page that has more to ask, and leaves a failure to whoever waits for it.
export function askedFresh() {
  const answer = load();
  answer.catch(() => {});
  return answer;
}

// renew asks again when something may have changed. Without an answer the old one stays.
export function renew() {
  if (Date.now() - asked > (under() ? DURING : AGAIN) || (seen !== state.latest?.id && Date.now() - asked > DURING)) load().catch(() => {});
}

export async function begin(moved) {
  fresh.now = await post('/v1/refresh', moved ? { moved: true } : {});
  asked = Date.now();
  sessionStorage.setItem(MINE, fresh.now.round?.id || '');
}
// mine is whether a round runs that this page asked for, also before it was loaded anew.
export async function mine() {
  const id = sessionStorage.getItem(MINE);
  if (!id) return false;
  await load();
  return under() && fresh.now.round.id === id;
}
export async function end() { fresh.now = await remove('/v1/refresh'); }
export async function often(seconds) { await replace('/v1/admin/refresh', { every_seconds: seconds }); await load(); }

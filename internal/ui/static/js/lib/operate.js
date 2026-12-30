// Whether the local agent may start scans itself. The owner sets how it starts under Models, and
// this browser remembers a change. The station checks the right to scan with each question.
import { state } from './store.js';

const KEY = 'aetherrf.operate';
const listeners = new Set();

export const allowed = () => { const kept = localStorage.getItem(KEY); return kept ? kept === 'yes' : Boolean(state.me.discuss?.looks_live); };

export function allow(on) {
  localStorage.setItem(KEY, on ? 'yes' : 'no');
  for (const f of listeners) f(on);
}

// onAllow calls f when someone changes it anywhere on this page, until the returned function is called.
export function onAllow(f) {
  listeners.add(f);
  return () => listeners.delete(f);
}

// Stopping an observation. "Stop requested" and "stopped" are different facts, and the
// page says the second only when the station does.
import { h, region, ticking } from '../lib/dom.js';
import { countdown, when } from '../lib/format.js';
import { get, NoAnswer, post, Refused } from '../lib/api.js';
import { can, isOwner, nextDuty, now, refresh, state, subscribe, title } from '../lib/store.js';
import { button } from './fields.js';

let last = null; // { id, phase, text }

export const mayStop = (job) => isOwner() || can('cancel') && job.client_id === state.me.client_id;

export async function stopJob(job) {
  last = { id: job.id, phase: 'asking' };
  try {
    follow(await post(`/v1/jobs/${job.id}/cancel`));
    await refresh();
  } catch (err) {
    if (err instanceof Refused && err.code === 'invalid_state') return follow(await get(`/v1/jobs/${job.id}`));
    last = { id: job.id, phase: 'failed', text: err instanceof NoAnswer ? 'The station did not answer. It may not have stopped: try again.' : err.message };
  }
}

function follow(job) {
  if (job.state === 'stopping') last = { id: job.id, phase: 'requested' };
  else if (job.state === 'cancelled') last = { id: job.id, phase: 'stopped', fault: job.detail };
  else last = { id: job.id, phase: 'over', text: job.state === 'succeeded' ? 'It had already finished, and its reading is saved.' : `It had already ended (${job.state}).` };
}

subscribe(async () => {
  if (last?.phase !== 'requested') return;
  try { follow(await get(`/v1/jobs/${last.id}`)); } catch { /* Asked again in a second. */ }
});

export function stopStatus() {
  return region({ class: 'stop-status', role: 'status' }, () => [last, nextDuty()?.next_due_at, state.station?.hold], () => {
    if (!last) return [];
    const duty = nextDuty();
    const text = {
      asking: 'Stop requested. Waiting for the station.',
      requested: 'Stop requested. The receiver is finishing at its next safe point.',
      stopped: last.fault ? `Stopped, but the receiver did not answer: ${last.fault}` : 'Stopped at a safe boundary. Its partial reading was discarded.',
    }[last.phase] || last.text;
    const resume = last.phase === 'stopped' && !state.station.hold && duty
      && h('span', {}, ` Standing duty ${duty.id} (${title(duty.profile_id)}) stays in place and runs next at ${when(duty.next_due_at, true)}, in `, ticking(() => countdown(Date.parse(duty.next_due_at) - now())), '.');
    return h('div', { class: `strip-note ${last.phase}`, 'data-testid': 'stop-status' }, h('p', {}, text, resume), button('Dismiss', () => { last = null; refresh(); }, { tone: 'quiet' }));
  });
}

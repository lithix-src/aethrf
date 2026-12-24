// Asks for one scan and follows it to its end. The key is made once for each intention, so
// a second click, or a retry after a lost reply, cannot scan twice.
import { get, newKey, NoAnswer, post, Refused } from './api.js';
import { why } from './faults.js';
import { refresh, subscribe } from './store.js';

const ended = ['succeeded', 'failed', 'cancelled', 'expired', 'interrupted', 'declined'];

export function intention() {
  let key = newKey();
  let shape = '';
  let sending = false;
  return {
    // run submits `body` and calls `tell` with { phase, text, job } until the job ends.
    async run(body, tell) {
      if (sending) return;
      sending = true;
      const next = JSON.stringify(body);
      if (shape && shape !== next) key = newKey();
      shape = next;
      tell({ phase: 'asking', text: 'Asking the station.' });
      try {
        const job = await post('/v1/jobs', body, key);
        [key, shape] = [newKey(), ''];
        tell(describe(job));
        follow(job, tell, () => { sending = false; });
        refresh().catch(() => {});
      } catch (err) {
        sending = false;
        if (err instanceof NoAnswer) {
          tell({ phase: 'unsure', text: 'The station did not answer. Press again to ask: it will not scan twice.' });
          return;
        }
        [key, shape] = [newKey(), ''];
        tell({ phase: 'refused', text: err instanceof Refused && err.code === 'declined' ? `Not started. ${why(err.reason)}` : `Not started. ${err.message}` });
      }
    },
  };
}

function follow(job, tell, done) {
  const off = subscribe(async () => {
    try {
      const seen = await get(`/v1/jobs/${job.id}`);
      if (seen.state === job.state) return;
      job = seen;
      if (ended.includes(job.state)) { off(); done(); }
      tell(describe(job));
    } catch { /* Asked again in a second. */ }
  });
}

export function describe(job) {
  const text = {
    queued: 'Waiting for the receiver.', running: 'Scanning now.', stopping: 'Stop requested.', succeeded: 'Observation saved.',
    cancelled: `Stopped. ${why(job.reason)} No reading was kept.`, expired: 'It could not start in time, so nothing was scanned.',
    failed: `No reading. ${why(job.reason)}`, interrupted: `Interrupted. ${why(job.reason)}`, declined: `Not started. ${why(job.reason)}`,
  }[job.state];
  return { phase: job.state, text, job, over: ended.includes(job.state) };
}

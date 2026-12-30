// What someone does with a recording: save and open it while the session still goes on, and delete it later.
import { h, region } from '../lib/dom.js';
import { remove } from '../lib/api.js';
import { finish, live, mayFinish, watch } from '../lib/live.js';
import { isOwner } from '../lib/store.js';
import { button, confirm, note } from './fields.js';

// openWhenSaved ends the session of this page, and opens its record once the station has it.
function openWhenSaved() {
  const id = live.job.id;
  const off = watch((what) => {
    if (what !== 'state' || live.phase === 'ending') return;
    if (live.job?.id === id && live.phase === 'lost') return; // It is asked again.
    off();
    if (live.job?.id === id && live.phase === 'over' && live.end?.observation_id) location.hash = `#/record/${live.end.observation_id}`;
  });
  finish();
}

// recordedNote appears after “Stop recording”, because the recording has a record only once the session ends.
export function recordedNote() {
  const ready = () => ['on', 'ending'].includes(live.phase) && live.status && !live.status.recording && live.status.recorded_seconds > 0 && mayFinish(live.job);
  return region({ role: 'status' }, () => [ready(), live.phase], () => ready() && h('div', { class: 'note', 'data-testid': 'keep-now' },
    h('div', { class: 'stack' }, h('p', {}, h('strong', {}, 'Your recording is ready to save. '), 'To play or delete it, end this live session. If you go on, it is saved when you stop, and then you find it under Records.'),
      h('div', { class: 'actions' }, button('Stop, save and open it', openWhenSaved, { tone: 'primary', mark: 'records', disabled: live.phase === 'ending' })))));
}

// deleteButton deletes a recording for good, once the owner confirmed it. Nobody else sees it.
// attempt runs it and shows what went wrong, and gone is called afterwards.
export function deleteButton(path, what, attempt, gone) {
  if (!isOwner()) return null;
  return button('Delete', async () => {
    if (!await confirm(`Delete this ${what}?`, `The ${what} is deleted for good. The rest of the record stays, such as the signal strength. Copies that you saved are not touched.`, 'Delete it')) return;
    await attempt(async () => {
      await remove(path);
      gone();
      // The page of a record says in several places what it holds.
      if (location.hash.startsWith('#/record/')) dispatchEvent(new HashChangeEvent('hashchange'));
    });
  }, { tone: 'quiet-danger', title: `Delete this ${what} for good` });
}

// removed says why a recording is not there any more, or is null if it is.
export const removed = (state, what) => ({
  expired: note('', `This ${what} was removed because the station keeps ${what} for a limited time. The rest of the record is kept.`),
  deleted: note('', `An owner deleted this ${what}. The rest of the record is kept.`),
}[state] || null);

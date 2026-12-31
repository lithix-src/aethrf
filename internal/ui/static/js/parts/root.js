// Asking for root where something needs it, and the line that says that it is unlocked.
import { h, region, swap, ticking } from '../lib/dom.js';
import { countdown } from '../lib/format.js';
import { signedIn, whenRootNeeded } from '../lib/api.js';
import { forgetRoot, hasPasskeys, lockRoot, rootState, rootUntil, unlockWithCode, unlockWithPasskey, whenRootChanges } from '../lib/root.js';
import { whoAmI } from '../lib/store.js';
import { alarm, button } from './fields.js';

let open = null; // One dialog for everything that asks at once.
let refusedAt = 0;

// askForRoot resolves to whether root is unlocked now.
export function askForRoot() {
  open ||= dialog().finally(() => { open = null; });
  return open;
}

async function dialog() {
  const how = await rootState();
  return new Promise((resolve) => {
    const problem = h('div', {});
    let busy = false;
    const go = (prove) => async (event) => {
      event.preventDefault();
      if (busy) return;
      busy = true;
      swap(problem);
      try { await prove(); box.close('yes'); } catch (err) { swap(problem, alarm(err.message)); }
      busy = false;
    };
    const code = h('input', { type: 'text', autocomplete: 'one-time-code', autocapitalize: 'none', spellcheck: 'false', maxlength: 100, required: true });
    const finger = how.ways.includes('passkey') && hasPasskeys();
    const typed = h('form', { onsubmit: go(() => unlockWithCode(code.value)) }, h('label', { class: 'field' }, h('span', {}, 'Recovery code, or a code from the station'), code), h('button', { class: `button ${finger ? '' : 'primary'}` }, 'Use the code'));
    const box = h('dialog', { 'aria-label': 'Unlock root', 'data-testid': 'root-dialog', onclose: () => { box.remove(); if (box.returnValue !== 'yes') refusedAt = Date.now(); resolve(box.returnValue === 'yes'); } },
      h('h2', {}, 'Is it you?'), h('p', {}, 'Only an owner may do this. Prove it once, and it holds for 15 minutes on this device.'),
      finger && button('Fingerprint, face or screen lock', go(unlockWithPasskey), { tone: 'primary', mark: 'lock' }),
      finger ? h('details', {}, h('summary', {}, 'Use a code instead'), typed) : typed, problem,
      h('p', { class: 'dim small' }, 'On the station’s own computer, ', h('code', {}, 'task ui'), ' opens a page that is unlocked for 12 hours.'),
      h('div', { class: 'actions' }, button('Not now', () => box.close('no'))));
    document.body.append(box);
    box.showModal();
  });
}

// The page asks only after a click or a key, and not for what it reads by itself just after somebody said no.
whenRootNeeded(async (method) => {
  if (!open && (navigator.userActivation?.isActive === false || method === 'GET' && Date.now() - refusedAt < 10_000)) return false;
  return askForRoot().catch(() => false);
});

// What this login may do changed, so the page asks who it is now.
whenRootChanges(() => { if (signedIn()) whoAmI().catch(() => {}); });

export const rootLine = () => region({}, () => rootUntil(), () => rootUntil() > 0 && h('div', { class: 'banner root', 'data-testid': 'root-line' },
  h('span', {}, 'Root is unlocked here for ', ticking(() => countdown(rootUntil() - Date.now()))),
  button('Lock now', () => lockRoot().catch(() => forgetRoot()), { tone: 'quiet', mark: 'lock' })));

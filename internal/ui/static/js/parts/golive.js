// The buttons that take the receiver for a live session, and what stands in their way.
import { h } from '../lib/dom.js';
import { channel } from '../lib/bands.js';
import { replace } from '../lib/api.js';
import { megahertz } from '../lib/format.js';
import { fault, why } from '../lib/faults.js';
import { onRadio, outOfReach } from '../lib/radios.js';
import { start } from '../lib/live.js';
import { speaker } from '../lib/sound.js';
import { can, canListen, listener, mayGoLive, mayUse, refresh, state, working } from '../lib/store.js';
import { button } from './fields.js';

export function blockedLive(recipe) {
  if (!mayGoLive()) return 'This login may not go live. Sign in as the owner with the link from “task ui”, or ask the owner for a login with the permission “live”.';
  if (state.station.hold) return 'The emergency stop is in force. Release it at the top of the page first.';
  return recipe?.id && !mayUse(recipe) ? 'This login may not use this recipe.' : outOfReach(recipe);
}

// trouble says that the last attempt failed. That blocks nothing: trying again is the way to
// find out whether the receiver is back.
export function trouble() {
  const { reason } = state.station.receiver;
  return working() ? '' : `The receiver's last attempt failed: ${why(reason)} ${fault(reason).fix} Then try again here.`;
}

export function blockedSound() {
  if (!canListen()) return 'This station has no program for listening. The container has it: get the newest version and run “task up”.';
  if (!listener()) return can('manage') ? 'Listening needs a recipe first.' : 'This login has no recipe for listening. The owner can add one, or allow this login to use it.';
  return blockedLive();
}

const show = () => { location.hash = '#/live'; };

// With stay, the screen that has the button shows the session itself.
export function goLive(recipe, text = 'Go live', tone = 'primary', { stay = false } = {}) {
  return button(text, () => { start({ profile_id: recipe.id, ...onRadio() }); if (!stay) show(); }, { tone, mark: 'live', disabled: Boolean(blockedLive(recipe)), title: blockedLive(recipe) || undefined });
}

// Without a recipe for listening, the first click adds one, if this login may.
const mayAdd = () => canListen() && !listener() && can('manage');
export const blockedListening = () => (mayAdd() ? blockedLive() : blockedSound());

// With stay, the page that asked shows the player itself.
export async function listenTo(hz, { stay = false } = {}) {
  const at = channel(hz);
  if (!at) return;
  speaker.on(); // This runs in a click, which is when a browser allows it.
  if (mayAdd()) await saveListener(at);
  const recipe = listener();
  if (!recipe) return;
  start({ profile_id: recipe.id, ...onRadio(), tune: { frequency_hz: at } });
  if (!stay) show();
}

const named = (hz) => `Listen to ${megahertz(channel(hz), 2.5e4).replace(/0$/, '')} MHz`;

// starting makes a button that is never grey: a click on it says why it cannot, and what to do.
export function starting(text, blocked, act, props) {
  let said = null;
  const say = (words) => { said?.remove(); said = words && h('p', { class: 'alarm small', role: 'alert', 'data-testid': 'cannot-listen' }, words); if (said) el.after(said); };
  const el = button(text, async () => {
    say(blocked());
    if (said) return;
    el.disabled = true;
    try { await act(); } catch (err) { say(err.message); }
    el.disabled = false;
  }, props);
  return el;
}

export const listenButton = (hz, text = named(hz), tone = 'primary') => starting(text, blockedListening, () => listenTo(hz), { tone, mark: 'sound' });

// listenNow is the small one for lists and tables.
export function listenNow(hz) {
  const el = listenButton(hz, 'Listen now', 'small');
  el.setAttribute('aria-label', `${named(hz)} now`);
  return el;
}

// saveListener makes the recipe that listening needs. It uses no receiver.
async function saveListener(hz) {
  const gains = state.profiles.find((p) => p.spectrum_sweep)?.spectrum_sweep.gains || { lna_gain_db: 16, vga_gain_db: 20 };
  await replace('/v1/admin/profiles/listen', {
    title: 'Listen to a broadcast', class: 'broadcast_audio', max_duration_seconds: 60,
    broadcast_audio: { frequency_hz: channel(hz) || 98_100_000, seconds: 30, gains: { ...gains, amp_enabled: false, bias_tee_enabled: false } },
  });
  await refresh();
}

export const addListener = (hz, done) => button('Add a listening recipe', () => saveListener(hz).then(done), { mark: 'plus' });

export const soundNote = (hz, done) => {
  const reason = blockedSound();
  if (!reason) return null;
  return h('div', { class: 'stack' }, h('p', { class: 'soft small' }, reason), mayAdd() && h('div', {}, addListener(hz, done)));
};

// listenNote goes below a listen button: what stands in its way, or what the click also does.
export const listenNote = () => {
  const words = blockedListening() || trouble() || (mayAdd() && 'The first click also adds a listening recipe to the station.');
  return words && h('p', { class: 'soft small' }, words);
};

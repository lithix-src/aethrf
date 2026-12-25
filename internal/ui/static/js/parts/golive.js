// The buttons that take the receiver for a live session, and what stands in their way.
import { h } from '../lib/dom.js';
import { channel } from '../lib/bands.js';
import { replace } from '../lib/api.js';
import { megahertz } from '../lib/format.js';
import { start } from '../lib/live.js';
import { speaker } from '../lib/sound.js';
import { can, canListen, listener, mayGoLive, mayUse, refresh, state, working } from '../lib/store.js';
import { button } from './fields.js';

export function blockedLive(recipe) {
  if (!mayGoLive()) return 'This login may not go live. The owner can give it the permission “live”.';
  if (state.station.hold) return 'The emergency stop is in force.';
  if (!working()) return 'The receiver is not available.';
  return recipe && !mayUse(recipe) ? 'This login may not use this recipe.' : '';
}

export function blockedSound() {
  if (!canListen()) return 'This station has no program for listening. The container image has it.';
  if (!listener()) return can('manage') ? 'Listening needs a recipe first.' : 'This station has no recipe for listening. The owner can add one.';
  return blockedLive();
}

const show = () => { location.hash = '#/live'; };

export function goLive(recipe, text = 'Go live', tone = 'primary') {
  return button(text, () => { start({ profile_id: recipe.id }); show(); }, { tone, mark: 'live', disabled: Boolean(blockedLive(recipe)), title: blockedLive(recipe) || undefined });
}

export function listenTo(hz) {
  const at = channel(hz);
  const recipe = listener();
  if (!at || !recipe) return;
  speaker.on(); // This runs in a click, which is when a browser allows it.
  start({ profile_id: recipe.id, tune: { frequency_hz: at } });
  show();
}

export const listenButton = (hz, text = `Listen to ${megahertz(channel(hz), 2.5e4).replace(/0$/, '')} MHz`, tone = 'primary') => button(text, () => listenTo(hz), { tone, mark: 'sound', disabled: Boolean(blockedSound()), title: blockedSound() || undefined });

// addListener makes the recipe that listening needs. It uses no receiver.
export const addListener = (hz, done) => button('Add a listening recipe', async () => {
  const gains = state.profiles.find((p) => p.spectrum_sweep)?.spectrum_sweep.gains || { lna_gain_db: 16, vga_gain_db: 20 };
  await replace('/v1/admin/profiles/listen', {
    title: 'Listen to a broadcast', class: 'broadcast_audio', max_duration_seconds: 60,
    broadcast_audio: { frequency_hz: channel(hz) || 98_100_000, seconds: 30, gains: { ...gains, amp_enabled: false, bias_tee_enabled: false } },
  });
  await refresh();
  done();
}, { mark: 'plus' });

export const soundNote = (hz, done) => {
  const why = blockedSound();
  if (!why) return null;
  return h('div', { class: 'stack' }, h('p', { class: 'soft small' }, why), canListen() && !listener() && can('manage') && h('div', {}, addListener(hz, done)));
};

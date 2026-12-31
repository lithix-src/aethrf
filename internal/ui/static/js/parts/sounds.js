// How the station sounds: a voice, its speed and its pitch, for this device or for everyone.
import { h, region, swap } from '../lib/dom.js';
import { replace } from '../lib/api.js';
import { can, isOwner, refresh, state } from '../lib/store.js';
import { learn, prefer, prefers, quiet, sample, sounds, voice } from '../lib/voice.js';
import { alarm, button, card, select } from './fields.js';

const speeds = [[80, 'Slow'], [90, 'A little slower'], [100, 'Normal'], [115, 'A little quicker'], [130, 'Quick']];
const pitches = [[85, 'Deep'], [93, 'A little deeper'], [100, 'Normal'], [107, 'A little higher'], [115, 'High']];
const usual = { voice: '', speed: 0, pitch: 0 };
// Someone may have set another number in the configuration file.
const steps = (all, now) => [...all, ...(all.some(([n]) => n === now) ? [] : [[now, `${now} %`]])].sort((a, b) => a[0] - b[0]).map(([n, text]) => [String(n), text]);
// Whether this device has something of its own. A voice of an earlier version is none.
const chose = () => Boolean(prefers().speed || prefers().pitch || voice.about?.voices.some((v) => v.id === prefers().voice));

function voices(chosen) {
  const groups = new Map();
  for (const v of voice.about.voices) groups.set(v.group || '', [...(groups.get(v.group || '') || []), v]);
  const option = (v) => h('option', { value: v.id, selected: v.id === chosen }, v.title);
  return h('label', { class: 'field' }, h('span', {}, 'Voice'), h('select', { onchange: (e) => prefer({ voice: e.target.value }) },
    [...groups].map(([group, all]) => (group ? h('optgroup', { label: group }, all.map(option)) : all.map(option)))));
}

// howItSounds is the card for it. It has none for a login that cannot hear an answer.
export function howItSounds() {
  if (!(isOwner() || can('discuss'))) return { card: null, update() {} };
  const said = h('div', { role: 'status', 'data-testid': 'sounds-result' });
  const forAll = async () => {
    try {
      await replace('/v1/admin/ui-settings', { advanced_rf_controls: state.config.ui.advanced_rf_controls, agent_voice: sounds() });
      await refresh();
      await learn();
      prefer(usual);
      swap(said, h('p', { class: 'soft small' }, 'Saved. Every device that has no voice of its own now has this one.'));
    } catch (err) { swap(said, alarm(err.message)); }
  };
  const fields = region({ class: 'stack' }, () => [voice.about?.usual, sounds(), chose(), voice.phase === 'speaking'], () => {
    if (!voice.about?.usual) return null;
    const now = sounds();
    const own = chose();
    const speaking = voice.phase === 'speaking';
    return [voices(now.voice),
      select('Speed', steps(speeds, now.speed), String(now.speed), (n) => prefer({ speed: Number(n) })),
      select('Pitch', steps(pitches, now.pitch), String(now.pitch), (n) => prefer({ pitch: Number(n) })),
      h('div', { class: 'actions' }, speaking ? button('Stop', quiet, { mark: 'stop' }) : button('Hear this voice', sample, { mark: 'sound' }),
        own && state.config && (isOwner() || can('manage')) && button('Use it for everyone', forAll),
        own && button('Back to the usual voice', () => { prefer(usual); swap(said); })),
      h('p', { class: 'dim small', 'data-testid': 'whose-voice' }, own ? 'This device keeps its own choice, whatever the others have.' : 'The usual voice of this station.')];
  });
  return { card: card({ is: 'set', 'data-testid': 'sounds' }, h('h2', {}, 'How it sounds'), fields, said), update: fields.update };
}

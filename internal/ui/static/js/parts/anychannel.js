// The field for any channel, frequency or station, also one that no list has. The station says what the words mean and
// whether it can play that, so the page, the app and agents get the same answer. Typing starts nothing, and the button does.
import { h, swap } from '../lib/dom.js';
import { asks } from '../lib/known.js';
import { speaker } from '../lib/sound.js';
import { link } from './fields.js';

const PLAYS = 'Only FM radio, NOAA weather radio and television can be played. ';

// whatIs answers what the words mean, or throws with the reason why that cannot be played.
export async function whatIs(words) {
  const found = await asks(words);
  if (found.possible) return found;
  throw Object.assign(new Error(found.action || !found.frequency_hz ? found.detail : `${found.title} cannot be played. ${PLAYS}${found.detail}`), { hz: found.frequency_hz });
}

// anyChannel calls play(found) with what the station made of the words. blocked says why nothing can be played at all.
export function anyChannel({ label, name, verb, example, hint, play, blocked }) {
  const field = h('input', { type: 'text', required: true, maxlength: 60, autocomplete: 'off', enterkeyhint: 'go', 'aria-label': name, placeholder: example });
  const problem = h('div', {});
  const say = (words, hz) => swap(problem, words && h('p', { class: 'soft small', role: 'alert' }, words, hz > 0 && [' ', link(`#/history?hz=${hz}`, 'What the station knows about it', 'small')]));
  const go = h('button', { class: 'button primary' }, verb);
  const submit = async (event) => {
    event.preventDefault();
    if (!field.value.trim()) return;
    speaker.unlock(); // A browser allows sound only from a click, and the answer comes later.
    say('');
    go.disabled = true;
    try {
      const found = await whatIs(field.value.trim());
      if (blocked(found)) say(blocked(found)); else await play(found);
    } catch (err) { say(err.message, err.hz); }
    go.disabled = false;
  };
  return h('div', { class: 'stack tight', 'data-testid': 'any-channel' }, h('p', { class: 'label' }, label), h('form', { class: 'inline', onsubmit: submit }, field, go), hint && h('p', { class: 'dim small' }, hint), problem);
}

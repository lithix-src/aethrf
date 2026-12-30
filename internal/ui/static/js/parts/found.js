// Pieces of the finder: how a kind of signal is shown in a list, the reception check, and
// the antenna. The words come from the station, so that the API says the same.
import { h, region, swap } from '../lib/dom.js';
import { hertz, plural, when } from '../lib/format.js';
import { replace } from '../lib/api.js';
import { intention } from '../lib/scan.js';
import { allBusy, onRadio, outOfReach } from '../lib/radios.js';
import { can, isOwner, mayUse, title } from '../lib/store.js';
import { channel } from '../lib/bands.js';
import { alarm, badge, button, card, facts } from './fields.js';
import { radioField } from './radios.js';
import { listenButton } from './golive.js';
import { blocked } from './tuning.js';

const states = { active: ['good', 'Active now'], earlier: ['data', 'Received earlier'], nothing: ['', 'Nothing received'], not_checked: ['', 'Not checked'] };
export const eases = { easy: 'Easy', possible: 'Takes some luck', hard: 'Needs special equipment' };

export const ranks = {
  active_now: ['On the air now', 'Something stood out in these ranges within the last hour.'],
  good_start: ['Good to start with', 'Usually strong enough for a simple antenna.'],
  worth_a_try: ['Worth a try', 'Possible with luck, patience or a better place for the antenna.'],
  needs_more: ['Needs more', 'Another antenna, or an amplifier and a view of the sky.'],
};

const builds = { telescopic: 'Telescopic, can be pulled out', coiled: 'Short and coiled, of fixed length', other: 'Another kind' };

export const span = (e) => `${hertz(e.from_hz)} – ${hertz(e.to_hz)}`;
export const heard = (e) => badge(...states[e.reception.state]);
export const blockedScan = (recipe) => blocked() || (!mayUse(recipe) ? 'This login may not use the finder. The owner can allow it.' : outOfReach(recipe));

// strongestOf returns the station to play for an entry, or 0 if none was received.
export const strongestOf = (e) => (e.view === 'player' && channel(e.reception.strongest_hz || 0)) || 0;

export const row = (e) => h('li', { 'data-testid': 'entry', 'data-id': e.id }, h('div', {}, h('a', { class: 'title', href: `#/find/${e.id}` }, e.title), h('span', { class: 'soft small' }, e.about)),
  h('div', { class: 'aside' }, h('span', { class: 'mono dim small' }, span(e)), h('div', { class: 'actions tags' }, e.view === 'player' && badge('data', 'Sound'), heard(e), e.reception.state !== 'active' && badge(e.ease === 'easy' ? 'good' : '', eases[e.ease])),
    strongestOf(e) > 0 && listenButton(strongestOf(e), undefined, 'small')));

// scanning runs one scan and shows how it goes. `done` is called once it is saved. `more` adds
// to the request, or returns null if there is none to make. `start` on the result does the same as its button.
export function scanning(recipe, text, done, { tone = '', mark = 'play', before, more = () => ({}) } = {}) {
  const scan = intention();
  let step = null;
  const busy = () => Boolean(step && !step.over && !['unsure', 'refused'].includes(step.phase));
  function start() {
    before?.();
    const added = more();
    if (added) scan.run({ profile_id: recipe.id, start_within_seconds: 600, ...onRadio(), ...added }, (next) => {
      step = next;
      el.update();
      if (next.phase === 'succeeded') done?.(next.job);
    });
  }
  const el = region({ class: 'stack' }, () => [step, blockedScan(recipe), allBusy(recipe)?.id], () => {
    const why = blockedScan(recipe);
    return [h('div', { class: 'actions' }, button(text, start, { tone, mark, disabled: Boolean(why) || busy() })),
    why ? [h('p', { class: 'soft small' }, why), outOfReach(recipe) && radioField(() => el.update())] : !busy() && allBusy(recipe) && h('p', { class: 'soft small' }, `The receiver is busy with ${title(allBusy(recipe).profile_id)}. This would wait its turn.`),
    step && h('div', { 'data-testid': 'outcome', role: 'status' }, h('p', { class: step.phase === 'refused' || step.phase === 'failed' ? 'alarm' : '' }, step.text),
      step.job?.observation_id && h('a', { href: `#/record/${step.job.observation_id}` }, 'Open the record'))];
  });
  el.start = start;
  return el;
}

export function checkCard(found, recipe, again) {
  const { check } = found;
  const run = scanning(recipe, check.observation_id ? 'Check again' : 'Check what I can receive', again, { tone: 'primary' });
  const el = card({ is: 'act', 'data-testid': 'check' }, h('header', {}, h('h2', {}, 'What can I receive here?'), check.looked_at && h('span', { class: 'dim small' }, `Last check ${when(check.looked_at)}`)),
    h('p', {}, check.detail), check.observation_id && h('p', {}, h('a', { href: `#/record/${check.observation_id}` }, 'Open its record')), h('hr'),
    h('p', { class: 'soft small' }, 'Steps once across everything from 1 MHz to 6 GHz, which takes under half a minute. It uses the receiver, and starts only when you press the button.'), run);
  return { el, update: () => run.update() };
}

function change(antenna, again) {
  const field = (label, value, props) => {
    const input = h('input', { value: value || '', required: true, ...props });
    return [input, h('label', { class: 'field' }, h('span', {}, label), input)];
  };
  const number = { type: 'number', min: 0.1, max: 10000, step: 'any', required: false };
  const [name, nameField] = field('Name', antenna.name, { type: 'text', maxlength: 100 });
  const [from, fromField] = field('From, MHz', antenna.from_hz / 1e6, number);
  const [to, toField] = field('To, MHz', antenna.to_hz / 1e6, number);
  // Another kind is another antenna, so what was said about the old one goes.
  const kind = h('select', { onchange: () => { if (antenna.kind) [name, from, to].forEach((i) => { i.value = ''; }); } }, !antenna.kind && h('option', { value: '' }, 'Not said'), Object.entries(builds).map(([id, text]) => h('option', { value: id, selected: id === antenna.kind }, text)));
  const problem = h('div', {});
  const save = async (event) => {
    event.preventDefault();
    try {
      await replace('/v1/admin/antenna', { name: name.value.trim(), ...(kind.value && { kind: kind.value }), ...(from.value && { from_hz: Math.round(from.value * 1e6) }), ...(to.value && { to_hz: Math.round(to.value * 1e6) }) });
      box.close();
      again();
    } catch (err) { swap(problem, alarm(err.message)); }
  };
  const box = h('dialog', { 'aria-label': 'Which antenna is connected?', onclose: () => box.remove() }, h('form', { onsubmit: save }, h('h2', {}, 'Which antenna is connected?'),
    h('p', { class: 'soft' }, 'With another name, everything counts as not checked, because the earlier results came from another antenna. Keep the name to describe the same one better.'),
    h('label', { class: 'field' }, h('span', {}, 'Kind'), kind), nameField, h('div', { class: 'inline' }, fromField, toField),
    h('p', { class: 'soft small' }, 'The range is what its maker made it for. If you do not know it, leave both empty and do not guess: the length of a coiled antenna does not tell it.'), problem, h('div', { class: 'actions' }, button('Cancel', () => box.close()), h('button', { class: 'button primary' }, 'Save'))));
  document.body.append(box);
  box.showModal();
}

export const antennaCard = (antenna, again) => card({ is: 'station', 'data-testid': 'antenna' }, h('header', {}, h('h2', {}, 'Antenna'), (isOwner() || can('manage')) && button('Change', () => change(antenna, again), { mark: 'settings' })),
  facts([['Connected', antenna.name], antenna.kind && ['Kind', builds[antenna.kind]], ['Made for', antenna.to_hz ? span(antenna) : 'Not known']]),
  h('p', { class: 'dim small' }, antenna.assumed ? 'Assumed, because most HackRFs come with it. A HackRF cannot recognize its antenna, so say so if yours is another one.' : 'As you said. A HackRF cannot recognize its antenna.'));

export const receptionFacts = (e) => [h('p', {}, heard(e)), h('p', { class: 'soft' }, e.reception.detail), facts([
  e.reception.heard_at && ['Received', when(e.reception.heard_at)], e.reception.looked_at && ['Last looked', when(e.reception.looked_at)],
  e.reception.signals && ['Signals', plural(e.reception.signals, 'signal')], e.reception.strongest_hz && ['Strongest', `${hertz(e.reception.strongest_hz)}, ${Math.round(e.reception.above_db)} dB above the noise`],
])];

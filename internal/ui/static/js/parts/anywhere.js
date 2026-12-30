// The second half of a general scan: a closer look at what the check could not name, or at
// any range. The station chooses the settings.
import { h, swap } from '../lib/dom.js';
import { db, megahertz, plural } from '../lib/format.js';
import { get } from '../lib/api.js';
import { alarm, button, card } from './fields.js';
import { blockedScan, scanning } from './found.js';

const recipe = { id: 'look-closer' };
const MOST = 5;
const WIDEST = 200;
const MHZ = 1e6;

const problemOf = (from, to) => {
  if (!Number.isInteger(from) || !Number.isInteger(to) || from < 1 || to > 6000) return 'Give whole MHz from 1 to 6000.';
  if (from >= to) return 'The first number must be the lower one.';
  return to - from > WIDEST ? `At most ${WIDEST} MHz at once. For everything, use the check above.` : '';
};

export function anywhereCard(check) {
  const field = (label, value) => {
    const input = h('input', { type: 'number', min: 1, max: 6000, step: 1, value });
    return [input, h('label', { class: 'field' }, h('span', {}, label), input)];
  };
  const [from, fromField] = field('From, MHz', '');
  const [to, toField] = field('To, MHz', '');
  const problem = h('div', {});
  const run = scanning(recipe, 'Look at this range', null, { more: () => {
    const [a, b] = [from.valueAsNumber, to.valueAsNumber];
    const wrong = problemOf(a, b);
    swap(problem, wrong && alarm(wrong));
    return wrong ? null : { range: { from_hz: a * MHZ, to_hz: b * MHZ } };
  } });

  // 5 MHz on either side show a signal best.
  function closer(hz) {
    const middle = Math.min(Math.max(Math.round(hz / MHZ), 6), 5995);
    [from.value, to.value] = [middle - 5, middle + 5];
    run.start();
  }

  const unnamed = h('div', { class: 'stack', 'data-testid': 'unnamed' }, h('p', { class: 'soft small' }, check.observation_id ? 'Reading the last check.' : 'Check first, and what has no name shows up here.'));
  async function list() {
    try {
      const { signals } = await get(`/v1/observations/${check.observation_id}`);
      if (!signals) return swap(unnamed, h('p', { class: 'soft small' }, 'The signals of the last check are not known.'));
      const all = signals.filter((s) => s.type === 'unknown').sort((a, b) => b.above_noise_db - a.above_noise_db);
      if (!all.length) return swap(unnamed, h('p', { class: 'soft small' }, 'The last check found nothing without a name.'));
      return swap(unnamed, h('p', { class: 'small' }, `The last check found ${plural(all.length, 'signal')} without a name. The strongest:`),
        h('ul', { class: 'list' }, all.slice(0, MOST).map((s) => h('li', {}, h('div', {}, h('span', { class: 'mono' }, `${megahertz(s.frequency_hz)} MHz`), h('span', { class: 'soft small' }, `${db(s.above_noise_db)} above the noise`)),
          button('Look closer', () => closer(s.frequency_hz), { tone: 'small', disabled: Boolean(blockedScan(recipe)) })))));
    } catch (err) { return swap(unnamed, alarm(err.message)); }
  }
  if (check.observation_id) list();

  const el = card({ is: 'act', 'data-testid': 'anywhere' }, h('h2', {}, 'Look closer, anywhere'), h('p', { class: 'soft' }, 'Also where no known kind of signal is. You see what is there and how strong it is, and not what it says.'),
    unnamed, h('hr'), h('div', { class: 'filters' }, fromField, toField), problem, run);
  return { el, update: () => run.update() };
}

// One visual alone, for the link that an agent gives its person. Opening it reads records only.
import { h } from '../lib/dom.js';
import { Refused } from '../lib/api.js';
import { alarm, card, link, note, page } from '../parts/fields.js';
import { best, visual, visualsFor } from '../parts/visual.js';

export async function render({ query }) {
  let look;
  let problem;
  try { look = best(await visualsFor(Object.fromEntries(query))); } catch (err) { if (!(err instanceof Refused)) throw err; problem = err.message; }
  const head = page('Station / shown by an agent, or by you', 'A closer look', link('#/station', 'Station', '', 'pulse'), link('#/records', 'Records', '', 'records'));
  if (problem) return { el: h('div', {}, head, card({ is: 'know', 'data-testid': 'look' }, h('h2', {}, 'This cannot be shown'), alarm(problem))) };
  if (!look) return { el: h('div', {}, head, card({ is: 'know', 'data-testid': 'look' }, note('Nothing to see yet', 'Nothing was recorded so far.'))) };
  const shown = await visual(look, (next) => history.replaceState(null, '', next.page));
  return { ...shown, el: h('div', { 'data-testid': 'look' }, head, shown.el) };
}

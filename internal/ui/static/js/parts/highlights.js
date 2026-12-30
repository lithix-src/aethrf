// What stands out in a record. The station finds it and has the words, so the page, the API
// and agents agree. The page adds the choice of depth, the way to the data, and the review.
import { h, swap } from '../lib/dom.js';
import { plural, when } from '../lib/format.js';
import { get, remove, replace } from '../lib/api.js';
import { can, isOwner, title } from '../lib/store.js';
import { alarm, ask, badge, button, card, choice, link } from './fields.js';
import { offers } from './changes.js';

export const highlightsOf = (id) => get(`/v1/observations/${id}/highlights`);

const DEPTH = 'aetherrf.depth';
export const depth = () => (localStorage.getItem(DEPTH) === 'technical' ? 'technical' : 'plain');
// depthChoice is one choice for the whole page: what stands out, and what a model answers.
export const depthChoice = (label, change) => choice(label, [{ value: 'plain', label: 'Plain' }, { value: 'technical', label: 'Technical' }], depth(), (to) => {
  localStorage.setItem(DEPTH, to);
  change?.();
});
const weights = { look: ['warn', 'Worth a look'], notable: ['data', 'Good to know'], context: ['', 'Background'] };
const bases = {
  measured: 'Measured in the spectrum.', compared: 'Compared with earlier scans.', received: 'Recognized while listening.', decoded: 'Read from whole messages.',
  sender_said: 'The sender said so, and the station cannot check it.', band_plan: 'Only likely, from the frequency alone.', recorded: 'The station noted it about itself.',
};
const mayReview = () => isOwner() || can('manage');

const known = (x) => h('details', {}, h('summary', { class: 'small' }, 'How it is known, and what it does not tell'), h('div', { class: 'guide small' },
  h('p', {}, h('strong', {}, 'How it is known. '), bases[x.basis] || x.basis), h('p', {}, h('strong', {}, 'What it does not tell. '), x.cannot_tell),
  h('p', {}, h('strong', {}, 'Where the data is. '), x.sources.map((s) => h('code', { class: 'source' }, `GET ${s.path} ${s.pointer}`)))));

function reviewed(x, id) {
  if (!x.review) return null;
  const elsewhere = x.review.observation_id !== id;
  return h('div', { class: 'note good' }, h('div', {}, h('strong', {}, `Reviewed ${when(x.review.reviewed_at)}`), x.review.note && h('p', {}, x.review.note),
    elsewhere && h('p', { class: 'small' }, 'In ', h('a', { href: `#/record/${x.review.observation_id}` }, 'another record'), ' of the same thing.')));
}

// highlightsCard shows them, most important first. `show.signal(hz)` and `show.sender(index)`
// point at what a highlight is about, and `show.discuss(highlight)` asks a model about it. Each can be absent.
export function highlightsCard(found, o, show) {
  const body = h('div', { class: 'stack' });

  async function change(send, problem) {
    try {
      await send();
      found = await highlightsOf(o.id);
      draw();
    } catch (err) {
      if (!problem) throw err;
      swap(problem, alarm(err.message));
    }
  }

  function row(x) {
    const path = `/v1/admin/observations/${o.id}/highlights/${x.id}/review`;
    const problem = h('div', {});
    const review = () => ask('Mark as reviewed', 'Note, if you like', 'Mark as reviewed', (note) => change(() => replace(path, note ? { note } : {})), { optional: true, most: 200 });
    const next = o.profile.spectrum_sweep && !x.review && x.weight !== 'context' ? offers(x, o.profile).children : [];
    return h('li', { class: 'change', 'data-kind': x.kind, 'data-weight': x.weight }, h('div', { class: 'stack' },
      h('header', {}, h('strong', {}, x.title), badge(...(x.review ? ['good', 'Reviewed'] : weights[x.weight]))),
      h('p', {}, x[depth()]), reviewed(x, o.id), known(x), problem,
      h('div', { class: 'actions' }, x.frequency_hz && show.signal && button('Show in the spectrum', () => show.signal(x.frequency_hz)),
        x.sender && show.sender && button('Show it in the list', () => show.sender(x.sender.index)),
        show.discuss && button('Discuss it', () => show.discuss(x), { mark: 'agent' }),
        x.weight !== 'context' && mayReview() && (x.review ? button('Open it again', () => change(() => remove(path), problem)) : button('Mark as reviewed', review)), [...next])));
  }

  function draw() {
    const rows = (list) => h('ul', { class: 'list changes' }, list.map(row));
    const first = found.highlights.filter((x) => x.weight !== 'context');
    const rest = found.highlights.filter((x) => x.weight === 'context');
    swap(body, h('p', { 'data-testid': 'highlights-summary' }, found.summary), first.length > 0 && rows(first),
      rest.length > 0 && h('details', { open: !first.length }, h('summary', {}, `Background: ${plural(rest.length, 'more fact')}`), rows(rest)));
  }

  draw();
  return card({ is: ['measured', 'In short'], 'data-testid': 'highlights' }, h('header', {}, h('h2', {}, 'What stands out'), depthChoice('Depth of the explanations', draw)), body);
}

// alike says whether two records show the same thing. A frequency is measured a little
// differently in every scan.
const alike = (a, b) => a.profile_id === b.profile_id && a.highlight.kind === b.highlight.kind
  && (a.highlight.frequency_hz && b.highlight.frequency_hz ? Math.abs(a.highlight.frequency_hz - b.highlight.frequency_hz) < 100_000 : a.highlight.title === b.highlight.title);

// toReview lists what nobody has looked at in the newest records, once for each thing. It
// fills itself in, so that the list of records does not wait for it.
export function toReview() {
  const list = h('ul', { class: 'list' });
  const text = h('p', { class: 'soft' }, 'Going through the newest records…');
  const problem = h('div', {});
  const further = button('Look further back', () => more(), { tone: 'small', disabled: true });
  const things = [];
  let examined = 0;
  let token;

  async function more() {
    further.disabled = true;
    try {
      const page = await get('/v1/highlights', { page_token: token });
      token = page.next_page_token;
      examined += page.records_examined;
      for (const item of page.items) {
        const known = things.find((t) => alike(t, item));
        if (known) known.records++;
        else things.push({ ...item, records: 1 });
      }
      swap(text, things.length ? `In the newest ${plural(examined, 'record')}:` : `Nothing to review in the newest ${plural(examined, 'record')}.`);
      swap(list, things.map((t) => h('li', {}, h('div', {}, h('strong', {}, t.highlight.title),
        h('span', { class: 'soft small' }, `${title(t.profile_id)}. In ${plural(t.records, 'record')}, last ${when(t.started_at)}.`)), link(`#/record/${t.observation_id}`, 'Look at it', 'small'))));
      further.hidden = !token;
    } catch (err) {
      swap(problem, alarm(err.message));
    }
    further.disabled = false;
  }
  more();
  return card({ is: 'attention', 'data-testid': 'to-review' }, h('header', {}, h('h2', {}, 'To review'), further), text, list, problem);
}

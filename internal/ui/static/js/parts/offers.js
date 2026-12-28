// What a server says about its models, and a list to choose one from. What it did not say
// is shown as not reported, never as zero.
import { h, icon } from '../lib/dom.js';
import { bytes, clock, when } from '../lib/format.js';
import { badge, button, facts, note } from './fields.js';

const servers = { ollama: 'Ollama', lm_studio: 'LM Studio', vllm: 'vLLM' };
const fits = { good: ['good', 'Fits the task'], limited: ['warn', 'Limited'], unsuitable: ['warn', 'Does not fit the task'], unknown: ['', 'Test finds out'] };
const count = (n) => n.toLocaleString('en-US');
const missing = 'Not reported';

function memory(m) {
  if (m.memory_bytes) return `${bytes(m.memory_bytes)}${m.graphics_memory_bytes === undefined ? '' : `, of that ${bytes(m.graphics_memory_bytes)} on the graphics card`}`;
  return m.loaded === false ? 'Not loaded, so nothing yet' : missing;
}

function context(m) {
  if (m.context_tokens && m.context_tokens_max) return `${count(m.context_tokens)} tokens, and at most ${count(m.context_tokens_max)}`;
  if (m.context_tokens) return `${count(m.context_tokens)} tokens`;
  return m.context_tokens_max ? `Known once it is loaded, at most ${count(m.context_tokens_max)}` : missing;
}

const yes = (b) => (b === undefined ? missing : b ? 'Yes' : 'No');

// main are the facts that decide, and technical those that explain.
export const main = (m) => [
  ['Memory in use', memory(m)],
  ['Size on disk', m.disk_bytes ? bytes(m.disk_bytes) : missing],
  ['Context', context(m)],
  ['Can look things up', yes(m.can_use_tools)],
];

export const technical = (m) => [
  ['Parameters', m.parameters || missing], ['Quantization', m.quantization || missing], ['Family', m.family || missing],
  m.publisher && ['Publisher', m.publisher], m.format && ['File format', m.format], m.license && ['License', m.license],
  ['Thinks before it answers', yes(m.thinks)], ['Reads images', yes(m.sees_images)],
  m.changed_at && ['Changed', when(m.changed_at)], m.unloads_at && ['Leaves memory', `${clock(m.unloads_at)}, if nobody uses it`],
];

export const remarks = (m) => m.remarks.map((r) => h('p', { class: 'small' }, r));

// brief is one line with what decides. A click on it shows everything.
const brief = (m) => [m.disk_bytes ? `${bytes(m.disk_bytes)} on disk` : 'Size not reported', m.context_tokens_max || m.context_tokens ? `${count(m.context_tokens_max || m.context_tokens)} tokens` : 'Context not reported',
  m.can_use_tools === undefined ? '' : m.can_use_tools ? 'looks things up' : 'cannot look things up'].filter(Boolean).join(' · ');

const row = (m, chosen, use) => h('li', { class: 'offer', 'data-testid': 'offer', 'data-suits': m.suits },
  h('header', {}, h('h3', {}, m.name), m.loaded && badge('data', 'In memory'), badge(...(fits[m.suits] || fits.unknown))),
  m.remarks.length > 0 && h('p', { class: 'small soft first', title: m.remarks[0] }, m.remarks[0]),
  h('details', {}, h('summary', { class: 'small' }, brief(m)), h('div', { class: 'stack' }, m.remarks.slice(1).map((r) => h('p', { class: 'small' }, r)), facts([...main(m), ...technical(m)], { class: 'facts pairs' }))),
  h('div', { class: 'use' }, m.name === chosen ? h('span', { class: 'soft' }, icon('check'), 'In use')
    : button('Use this model', () => use(m.name), { tone: m.suits === 'good' ? 'primary' : '', 'aria-label': `Use ${m.name}`, disabled: m.suits === 'unsuitable' })));

const FIRST = 6;
// list shows the first few, which suit best, and the one in use wherever it stands.
function list(models, chosen, use) {
  const el = h('ul', { class: 'offers' });
  const few = models.length > FIRST + 1;
  el.append(...models.filter((m, i) => !few || i < FIRST || m.name === chosen).map((m) => row(m, chosen, use)));
  const all = few && button(`Show all ${models.length} models`, () => { el.replaceChildren(...models.map((m) => row(m, chosen, use))); all.remove(); });
  return [el, all && h('div', { class: 'actions' }, all)];
}

// offers draws the answer of a server. `use` gets the name of the one that was picked.
export function offers(answer, chosen, use) {
  if (answer.state === 'failed') return h('div', { 'data-testid': 'offers' }, note('The server could not be asked', `${answer.problem.detail} ${answer.problem.advice || ''}`, 'warn', 'warn'));
  const from = servers[answer.server] || 'The server';
  return h('div', { 'data-testid': 'offers', class: 'stack' },
    h('p', { class: 'soft' }, answer.models.length ? `${from} offers ${answer.models.length === 1 ? 'one model' : `${answer.models.length} models`}. Those that suit best come first.`
      : `${from} answers, and has no model yet. Load one there, and ask again.`),
    answer.models.length > 0 && h('details', { class: 'small' }, h('summary', {}, 'Which one is fast enough?'), h('p', { class: 'soft' }, 'This is about what a model can do. The station does not know your graphics card. A model is fast if its size on disk and a few GB for the context fit into the memory of the card, and slow otherwise. After a test you see what it really takes. “Can look things up” is what the server says, and the test tries it.')),
    list(answer.models, chosen, use),
    answer.left_out && h('p', { class: 'soft small' }, `${count(answer.left_out)} more are not shown.`),
    answer.not_reported.length > 0 && h('p', { class: 'dim small' }, `${from} does not report: ${answer.not_reported.map((t) => t[0].toLowerCase() + t.slice(1)).join('; ')}.`));
}

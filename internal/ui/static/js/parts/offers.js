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

const row = (m, chosen, use) => h('li', { class: 'offer', 'data-testid': 'offer', 'data-suits': m.suits },
  h('header', {}, h('h3', {}, m.name), m.loaded && badge('data', 'In memory'), badge(...(fits[m.suits] || fits.unknown))),
  remarks(m), facts(main(m)),
  h('details', {}, h('summary', {}, 'Technical details'), facts(technical(m))),
  h('div', { class: 'actions' }, m.name === chosen ? h('span', { class: 'soft' }, icon('check'), 'In use')
    : button('Use this model', () => use(m.name), { tone: m.suits === 'good' ? 'primary' : '', 'aria-label': `Use ${m.name}`, disabled: m.suits === 'unsuitable' })));

// offers draws the answer of a server. `use` gets the name of the one that was picked.
export function offers(list, chosen, use) {
  if (list.state === 'failed') return h('div', { 'data-testid': 'offers' }, note('The server could not be asked', `${list.problem.detail} ${list.problem.advice || ''}`, 'warn', 'warn'));
  const from = servers[list.server] || 'The server';
  return h('div', { 'data-testid': 'offers', class: 'stack' },
    h('p', { class: 'soft' }, list.models.length ? `${from} offers ${list.models.length === 1 ? 'one model' : `${list.models.length} models`}. Those that suit best come first.`
      : `${from} answers, and has no model yet. Load one there, and ask again.`),
    list.models.length > 0 && h('p', { class: 'soft small' }, 'This is about what a model can do. The station does not know your graphics card. A model is fast if its size on disk and a few GB for the context fit into the memory of the card, and slow otherwise. After a test you see what it really takes. “Can look things up” is what the server says, and the test tries it.'),
    h('ul', { class: 'offers' }, list.models.map((m) => row(m, chosen, use))),
    list.left_out && h('p', { class: 'soft small' }, `${count(list.left_out)} more are not shown.`),
    list.not_reported.length > 0 && h('p', { class: 'dim small' }, `${from} does not report: ${list.not_reported.map((t) => t[0].toLowerCase() + t.slice(1)).join('; ')}.`));
}

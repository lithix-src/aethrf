// "Models": a model that the owner runs, and whether the station can use it. Looking at
// this page connects to nothing. Only the button does, and it sends made-up text.
import { h, icon, region, swap } from '../lib/dom.js';
import { get, post } from '../lib/api.js';
import { when } from '../lib/format.js';
import { can } from '../lib/store.js';
import { alarm, badge, button, card, facts, note } from './fields.js';

const root = '/v1/admin/connections';
export const loadModels = () => get(root).then((r) => r.connections);

const states = { testing: ['data', 'Testing'], ready: ['good', 'Ready'], limited: ['warn', 'Limited'], failed: ['warn', 'Not usable'] };
export const stateOf = (c) => states[c.test?.state] || ['', 'Not tested'];
const marks = { passed: ['good', 'check'], failed: ['warn', 'warn'], unknown: ['', 'info'], waiting: ['', 'info'], skipped: ['', 'info'] };
const words = { waiting: 'Waiting', skipped: 'Not checked, because of the problem above', passed: 'Yes' };

const sample = 'AETHERRF_MODEL_URL=http://host.docker.internal:11434/v1\nAETHERRF_MODEL_NAME=name-of-your-model';

const none = () => card({ 'data-testid': 'no-model' }, h('header', {}, h('h2', {}, 'No model is connected'), badge('', 'Optional')),
  h('p', { class: 'soft' }, 'The station needs none: it observes, highlights and explains by itself. You can connect a model that you run with Ollama, LM Studio, vLLM or another server with the same API.'), h('hr'),
  h('p', {}, 'Where the station is started, add two lines to the file .env, and start it again with “task up”:'),
  h('pre', { class: 'secret' }, sample),
  h('p', { class: 'soft small' }, 'This example is for Ollama on the computer that runs the container. If the test does not find it, use the address of that computer in your network. The address and a key can be set only there, so that a stolen login cannot send your records elsewhere.'));

const line = (c) => {
  const [tone, mark] = marks[c.state];
  return h('li', { 'data-check': c.id, 'data-state': c.state }, h('span', { class: `mark ${tone}` }, icon(mark)), h('div', {}, h('strong', {}, c.title),
    h('div', { class: 'soft' }, c.detail || words[c.state] || ''), c.advice && h('div', {}, c.advice)));
};

export async function models() {
  let all = await loadModels();
  let here = true;
  let timer;
  const problem = h('div', {});
  const list = region({ class: 'stack' }, () => all, () => (all.length ? all.map(one) : none()));

  function next() {
    clearTimeout(timer);
    if (!here || !all.some((c) => c.test?.state === 'testing')) return;
    timer = setTimeout(async () => {
      try { all = await loadModels(); swap(problem); } catch (err) { swap(problem, alarm(err.message)); }
      if (here) { list.update(); next(); }
    }, 1000);
  }
  async function test(name) {
    try { await post(`${root}/${name}/test`); all = await loadModels(); swap(problem); } catch (err) { swap(problem, alarm(err.message)); }
    list.update();
    next();
  }

  function one(c) {
    const t = c.test;
    const busy = t?.state === 'testing';
    return card({ 'data-testid': 'model' }, h('header', {}, h('h2', {}, c.name), badge(...stateOf(c))),
      facts([['Address', h('span', { class: 'mono' }, c.url)], ['Model', c.model], ['Key', c.has_key ? 'Set, never shown' : 'None'], ['May', 'Read only. It cannot use the receiver'],
        ['Outside of your network', c.allow_public ? 'Allowed' : 'Never', c.allow_public ? 'warn' : ''], t?.finished_at && ['Tested', when(t.finished_at, true)]]), h('hr'),
      h('div', { role: 'status' }, h('p', {}, t ? t.summary : 'Not tested since the station started.')),
      t && h('ul', { class: 'list' }, t.checks.map(line)),
      t?.available_models && h('p', { class: 'soft small' }, `The server offers: ${t.available_models.join(', ')}`),
      h('div', { class: 'actions' }, button(busy ? 'Testing' : t ? 'Test again' : 'Test connection', () => test(c.name), { tone: t ? '' : 'primary', mark: 'pulse', disabled: busy || !can('manage') })),
      h('p', { class: 'dim small' }, 'A test sends made-up text, and nothing that the station recorded.'));
  }

  next();
  return {
    el: h('div', { class: 'split' }, h('div', { class: 'stack' }, problem, list),
      h('div', { class: 'stack' }, card({}, h('h2', {}, 'What a model is for'), h('p', { class: 'soft' }, 'It will discuss what the station recorded, in plain or technical words, and look things up for that.'),
        note('Not available yet', 'You can already set up and test the connection. Asking the model comes in a later version.')))),
    close: () => { here = false; clearTimeout(timer); },
  };
}

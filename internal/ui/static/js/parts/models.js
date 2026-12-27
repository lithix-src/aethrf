// "Models": a model that the owner runs, and whether the station can use it. Looking at
// this page connects to nothing. Only its buttons do, and they send made-up text at most.
import { h, icon, region, swap } from '../lib/dom.js';
import { get, post, replace } from '../lib/api.js';
import { plural, when } from '../lib/format.js';
import { can } from '../lib/store.js';
import { alarm, badge, button, card, facts, link } from './fields.js';
import { main, offers, remarks, technical } from './offers.js';

const root = '/v1/admin/connections';
export const loadModels = () => get(root).then((r) => r.connections);

const states = { testing: ['data', 'Testing'], ready: ['good', 'Ready'], limited: ['warn', 'Limited'], failed: ['warn', 'Not usable'] };
export const stateOf = (c) => states[c.test?.state] || ['', 'Not tested'];
const marks = { passed: ['good', 'check'], failed: ['warn', 'warn'], unknown: ['', 'info'], waiting: ['', 'info'], skipped: ['', 'info'] };
const words = { waiting: 'Waiting', skipped: 'Not checked, because of the problem above', passed: 'Yes' };

const sample = 'AETHERRF_MODEL_URL=http://host.docker.internal:11434/v1';
const steps = (...all) => h('ol', { class: 'steps' }, all.map((one) => h('li', {}, one)));

const none = () => card({ 'data-testid': 'no-model' }, h('header', {}, h('h2', {}, 'No model is connected'), badge('', 'Optional')),
  h('p', { class: 'soft' }, 'The station needs none: it observes, highlights and explains by itself. You can connect a model that you run with Ollama, LM Studio, vLLM or another server with the same API.'), h('hr'),
  h('h3', {}, 'With Ollama on Windows'),
  steps(['In Windows, open “Edit environment variables for your account” and add two: ', h('pre', { class: 'secret' }, 'OLLAMA_HOST=0.0.0.0:11434\nOLLAMA_CONTEXT_LENGTH=16384'), 'The first lets the station’s container in, and the second gives a model room for a whole record. Then quit Ollama and start it again.'],
    ['Where the station is started, add one line to the file .env, and start it again with “task up”: ', h('pre', { class: 'secret' }, sample)],
    'Come back to this page. It asks Ollama for its models, and you pick one.'),
  h('p', { class: 'soft small' }, 'The first variable lets everyone in your network use Ollama, so let the Windows firewall admit only this computer. If the page does not find Ollama, use the address of your computer in your network. The address and a key can be set only in that file, so that a stolen login cannot send your records elsewhere.'));

const tokens = () => card({}, h('h2', {}, 'Tokens and context'),
  h('p', { class: 'soft' }, 'A model reads and writes in tokens, which are short words or parts of words. Its context is how many it can keep in mind at once.'),
  h('p', { class: 'soft' }, 'Your question, what the station tells it about a record, what it looks up, its own thoughts and its answer all share that space. About 16,000 tokens are enough for a record.'),
  h('p', { class: 'soft' }, 'What a model supports and what the server gives it are two numbers. This page shows both, and what the server gives is what counts. More context needs more memory.'));

const line = (c) => {
  const [tone, mark] = marks[c.state];
  return h('li', { 'data-check': c.id, 'data-state': c.state }, h('span', { class: `mark ${tone}` }, icon(mark)), h('div', {}, h('strong', {}, c.title),
    h('div', { class: 'soft' }, c.detail || words[c.state] || ''), c.advice && h('div', {}, c.advice)));
};

export async function models() {
  let all = await loadModels();
  let here = true;
  let timer;
  let asked; // What a server answered: { name, list }.
  let asking = '';
  const problem = h('div', {});
  const list = region({ class: 'stack' }, () => [all, asked, asking], () => (all.length ? all.map(one) : none()));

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

  async function ask(name) {
    asking = name;
    list.update();
    try { asked = { name, list: await post(`${root}/${name}/models`) }; swap(problem); } catch (err) { swap(problem, alarm(err.message)); }
    asking = '';
    if (here) list.update();
  }
  async function use(name, model) {
    try { await replace(`${root}/${name}/model`, { name: model }); asked = undefined; } catch (err) { swap(problem, alarm(err.message)); return; }
    await test(name);
  }

  function one(c) {
    const t = c.test;
    const busy = t?.state === 'testing';
    const its = asked?.name === c.name && asked.list;
    const lead = c.model ? 'test' : 'ask';
    return card({ 'data-testid': 'model' }, h('header', {}, h('h2', {}, c.model || 'Choose a model'), badge(...(c.model ? stateOf(c) : ['', 'None chosen']))),
      facts([['Address', h('span', { class: 'mono' }, c.url)], c.about && t.finished_at && ['Measured', `At the end of the test, ${when(t.finished_at, true)}`], ...(c.about ? main(c.about) : [])]),
      c.about && remarks(c.about),
      h('div', { role: 'status' }, h('p', {}, t ? t.summary : c.model ? 'Not tested since the station started.' : 'The address is set. Ask the server what it offers, and pick one.')),
      t && c.model && h('ul', { class: 'list' }, t.checks.map(line)),
      t?.available_models && h('p', { class: 'soft small' }, `The server offers: ${t.available_models.join(', ')}`),
      h('div', { class: 'actions' },
        c.model && button(busy ? 'Testing' : t ? 'Test again' : 'Test connection', () => test(c.name), { tone: t || lead !== 'test' ? '' : 'primary', mark: 'pulse', disabled: busy || !can('manage') }),
        button(asking === c.name ? 'Asking' : its ? 'Ask again' : c.model ? 'Choose another model' : 'Show its models', () => ask(c.name), { tone: lead === 'ask' && !its ? 'primary' : '', disabled: asking !== '' || !can('manage') })),
      its && offers(its, c.model, (model) => use(c.name, model)),
      h('details', {}, h('summary', {}, 'Technical details'), facts([['Connection', c.name], ['Model set by', { config: 'The configuration', chosen: 'This page' }[c.model_source] || 'Nobody yet'],
        ['Key', c.has_key ? 'Set, never shown' : 'None'], ['May', 'Read only. It cannot use the receiver'], ['Outside of your network', c.allow_public ? 'Allowed' : 'Never', c.allow_public ? 'warn' : ''],
        ['Longest wait for an answer', plural(c.timeout_seconds, 'second')], ...(c.about ? technical(c.about) : [])])),
      h('p', { class: 'dim small' }, 'Choosing a model tests it, which loads it into memory. A test sends made-up text, and nothing that the station recorded.'));
  }

  next();
  return {
    el: h('div', { class: 'split' }, h('div', { class: 'stack' }, problem, list),
      h('div', { class: 'stack' }, tokens(), card({}, h('h2', {}, 'What a model is for'), h('p', { class: 'soft' }, 'It is the station’s local agent. Ask it on the first page what was recorded, what a frequency is for, or how a reading came about, in plain or technical words.'),
        h('p', { class: 'soft' }, 'It gets what you may read yourself, and nothing else. What it says is kept apart from the records.'), h('div', { class: 'actions' }, link('#/station', 'Ask it on the first page'))))),
    close: () => { here = false; clearTimeout(timer); },
  };
}

// "Models": a model that the owner runs, and whether the station can use it. Looking at
// this page connects to nothing. Only its buttons do, and they send made-up text at most.
import { h, icon, region, swap } from '../lib/dom.js';
import { get, post, remove, replace } from '../lib/api.js';
import { plural, when } from '../lib/format.js';
import { can, isOwner, refresh, state } from '../lib/store.js';
import { alarm, badge, button, card, confirm, facts, link, toggle } from './fields.js';
import { main, offers, remarks, technical } from './offers.js';
import { loadResearch, research } from './research.js';
import { loadTools, toolServers } from './toolservers.js';
import { setup } from './setup.js';

const root = '/v1/admin/connections';
export const loadModels = () => get(root).then((r) => r.connections);

const states = { testing: ['data', 'Testing'], ready: ['good', 'Ready'], limited: ['warn', 'Limited'], failed: ['warn', 'Not usable'] };
export const stateOf = (c) => states[c.test?.state] || ['', 'Not tested'];
const marks = { passed: ['good', 'check'], failed: ['warn', 'warn'], unknown: ['', 'info'], waiting: ['', 'info'], skipped: ['', 'info'] };
const words = { waiting: 'Waiting', skipped: 'Not checked, because of the problem above', passed: 'Yes' };

const none = () => card({ is: 'set', 'data-testid': 'no-model' }, h('header', {}, h('h2', {}, 'No model is connected'), badge('', 'Optional')),
  h('p', { class: 'soft' }, 'The station needs none: it observes, highlights and explains by itself. You can connect a model that you run with Ollama, LM Studio, vLLM or another server with the same API.'),
  !isOwner() && h('p', {}, 'Only an owner can say where the model is. Sign in as one to set it up.'));

// folded is a card of which only the title shows until someone wants to know.
const folded = (title, ...text) => card({ is: 'know' }, h('details', {}, h('summary', {}, h('h2', {}, title)), h('div', { class: 'stack' }, text)));

const tokens = () => folded('Tokens and context',
  h('p', { class: 'soft' }, 'A model reads and writes in tokens, which are short words or parts of words. Its context is how many it can keep in mind at once.'),
  h('p', { class: 'soft' }, 'Your question, what the station tells it about a record, what it looks up, its own thoughts and its answer all share that space. About 16,000 tokens are enough for a record.'),
  h('p', { class: 'soft' }, 'What a model supports and what the server gives it are two numbers. This page shows both, and the smaller one counts. The station asks Ollama for enough by itself. In LM Studio and vLLM you set it there. More context needs more memory.'));

// looking is whether questions start with scans allowed. It is only the start: each person decides next to the question.
function looking() {
  const problem = h('div', {});
  const box = region({}, () => [state.config?.ui.agent_looks_live], () => toggle('Look at what is on the air', Boolean(state.config?.ui.agent_looks_live), async (next) => {
    try {
      await replace('/v1/admin/ui-settings', { advanced_rf_controls: state.config.ui.advanced_rf_controls, agent_looks_live: next });
      await refresh();
      swap(problem);
    } catch (err) { swap(problem, alarm(err.message)); }
    box.update();
  }, { disabled: !can('manage') }));
  return card({ is: 'set', 'data-testid': 'looking' }, h('header', {}, h('h2', {}, 'Live by default')), box, problem,
    h('p', { class: 'soft small' }, 'On: a question about now is answered from the live view, or from a scan that the station makes for it. Off: “Let it start scans itself” starts unticked, and scans are proposed. Each person can change that next to the question.'));
}

const line = (c) => {
  const [tone, mark] = marks[c.state];
  return h('li', { 'data-check': c.id, 'data-state': c.state }, h('span', { class: `mark ${tone}` }, icon(mark)), h('div', {}, h('strong', {}, c.title),
    h('div', { class: 'soft' }, c.detail || words[c.state] || ''), c.advice && h('div', {}, c.advice)));
};

export async function models() {
  const [places, own] = await Promise.all([loadResearch(), loadTools()]);
  let all = await loadModels();
  let here = true;
  let timer;
  let asked; // What a server answered: { name, list }.
  let asking = '';
  let moving = ''; // The connection that gets another address.
  const problem = h('div', {});
  const list = region({ class: 'stack' }, () => [all, asked, asking, moving], () => (all.length ? all.map((c) => (moving === c.name ? place(c.name, true) : one(c))) : [none(), isOwner() && place('model', false)]));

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

  function place(name, again) {
    return setup(name, (used) => { moving = ''; asked = undefined; test(used); }, again ? { title: 'Use another address', cancel: () => { moving = ''; list.update(); } } : {});
  }
  async function forget(name) {
    if (!await confirm('Disconnect this model?', 'The station forgets its address and your choice. Records and discussions stay.', 'Disconnect')) return;
    try { await remove(`${root}/${name}`); all = await loadModels(); asked = undefined; swap(problem); } catch (err) { swap(problem, alarm(err.message)); }
    list.update();
  }

  function one(c) {
    // One of the configuration file can be changed only there.
    const mine = isOwner() && (c.url_source === 'chosen' || c.name === 'model');
    const t = c.test;
    const busy = t?.state === 'testing';
    const its = asked?.name === c.name && asked.list;
    const lead = c.model ? 'test' : 'ask';
    return card({ is: ['set', 'Model'], 'data-testid': 'model' }, h('header', {}, h('h2', {}, c.model || 'Choose a model'), badge(...(c.model ? stateOf(c) : ['', 'None chosen']))),
      facts([['Address', h('span', { class: 'mono' }, c.url)], c.about && t.finished_at && ['Measured', `At the end of the test, ${when(t.finished_at, true)}`], ...(c.about ? main(c.about) : [])], { class: 'facts pairs' }),
      c.about && remarks(c.about),
      h('div', { role: 'status' }, h('p', {}, t ? t.summary : c.model ? 'Not tested since the station started.' : 'The address is set. Ask the server what it offers, and pick one.')),
      t && c.model && h('details', { open: t.state !== 'ready' }, h('summary', {}, `What was tested: ${plural(t.checks.length, 'check')}`), h('ul', { class: 'list checks' }, t.checks.map(line))),
      t?.available_models && h('p', { class: 'soft small' }, `The server offers: ${t.available_models.join(', ')}`),
      h('div', { class: 'actions' },
        c.model && button(busy ? 'Testing' : t ? 'Test again' : 'Test connection', () => test(c.name), { tone: t || lead !== 'test' ? '' : 'primary', mark: 'pulse', disabled: busy || !can('manage') }),
        button(asking === c.name ? 'Asking' : its ? 'Ask again' : c.model ? 'Choose another model' : 'Show its models', () => ask(c.name), { tone: lead === 'ask' && !its ? 'primary' : '', disabled: asking !== '' || !can('manage') }),
        mine && button('Use another address', () => { moving = c.name; list.update(); }), mine && c.url_source === 'chosen' && button('Disconnect', () => forget(c.name))),
      its && offers(its, c.model, (model) => use(c.name, model)),
      h('details', {}, h('summary', {}, 'Technical details'), facts([['Connection', c.name], ['Address set by', { config: 'The configuration', chosen: 'An owner, here' }[c.url_source]], ['Model set by', { config: 'The configuration', chosen: 'This page' }[c.model_source] || 'Nobody yet'],
        ['Key', c.has_key ? 'Set, never shown' : 'None'], ['May', 'Read, and scan only for a question whose asker allowed it'], ['Outside of your network', c.allow_public ? 'Allowed' : 'Never', c.allow_public ? 'warn' : ''],
        ['Longest wait for an answer', plural(c.timeout_seconds, 'second')], ...(c.about ? technical(c.about) : [])])),
      h('p', { class: 'dim small' }, 'Choosing a model tests it, which loads it into memory. A test sends made-up text, and nothing that the station recorded.'));
  }

  next();
  return {
    el: h('div', { class: 'split' }, h('div', { class: 'stack' }, problem, list, toolServers(own)),
      h('div', { class: 'stack' }, all.length > 0 && state.config && looking(), research(places), tokens(), folded('What a model is for', h('p', { class: 'soft' }, 'It is the station’s local agent. Ask it on the first page what was recorded, what a frequency is for, or how a reading came about, in plain or technical words.'),
        h('p', { class: 'soft' }, 'It gets what you may read yourself, and nothing else. What it says is kept apart from the records.'), h('div', { class: 'actions' }, link('#/station', 'Ask it on the first page'))))),
    close: () => { here = false; clearTimeout(timer); },
  };
}

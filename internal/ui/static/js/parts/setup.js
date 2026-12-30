// Where the owner's model is: pick a program, let the station look for it, and use one of its
// models. Nothing is contacted before the button is pressed, and nothing is kept before
// someone picks a model.
import { h, icon, region } from '../lib/dom.js';
import { post, replace } from '../lib/api.js';
import { alarm, button, card, choice } from './fields.js';
import { offers } from './offers.js';

const root = '/v1/admin/connections';
const programs = [{ value: 'ollama', label: 'Ollama' }, { value: 'lm_studio', label: 'LM Studio' }, { value: 'vllm', label: 'vLLM' }, { value: 'other', label: 'Another' }];
const letIn = {
  ollama: ['In Windows, click Ollama near the clock, open its settings, and turn on “Expose Ollama to the network”. On Linux, set OLLAMA_HOST=0.0.0.0 for its service.', 'Let your firewall admit only this computer, because this lets everyone in your network use Ollama.'],
  lm_studio: ['In LM Studio, open Developer, start the server, and turn on “Serve on Local Network” in its settings.', 'Let your firewall admit only this computer, because this lets everyone in your network use it.'],
  vllm: ['Start vLLM with --host 0.0.0.0, so that it accepts connections from the station.'],
  other: ['Let the program accept connections from other computers. The station may run in a container, which counts as one.'],
};

const attempt = (t) => {
  const found = t.answer.state === 'listed';
  return h('li', { 'data-testid': 'tried', 'data-state': found ? 'found' : 'failed' }, h('span', { class: `mark ${found ? 'good' : ''}` }, icon(found ? 'check' : 'info')),
    h('div', {}, h('span', { class: 'mono' }, t.url), h('div', { class: 'soft' }, found ? `Answered. Models: ${t.answer.models.length}` : t.answer.problem.detail)));
};

// setup calls `done` with the name of the connection when a model is in use.
export function setup(name, done, { title = 'Find your model', cancel } = {}) {
  let program = 'ollama';
  let tried;
  let busy = false;
  let problem = '';
  const field = h('input', { type: 'text', maxlength: 300, placeholder: 'Leave empty to try the usual ones', autocapitalize: 'off', spellcheck: 'false', onkeydown: (e) => { if (e.key === 'Enter') look(); } });
  const out = region({ class: 'stack' }, () => [tried, busy, problem], draw);

  async function look() {
    if (busy) return;
    problem = '';
    if (program === 'other' && !field.value.trim()) { problem = 'Type its address, such as 192.168.1.20:8080.'; out.update(); return; }
    busy = true;
    out.update();
    try { ({ tried } = await post(`${root}/search`, { program, ...(field.value.trim() && { url: field.value.trim() }) })); } catch (err) { problem = err.message; }
    busy = false;
    out.update();
  }
  async function use(url, model) {
    try { await replace(`${root}/${name}`, { url, model }); } catch (err) { problem = err.message; out.update(); return; }
    done(name);
  }

  function draw() {
    const found = tried?.find((t) => t.answer.state === 'listed');
    return [h('div', { class: 'actions' }, button(busy ? 'Looking' : tried ? 'Look again' : 'Find my models', look, { tone: found ? '' : 'primary', mark: 'search', disabled: busy }), cancel && button('Keep the one I have', cancel)),
      problem && alarm(problem),
      h('div', { role: 'status' }, found ? h('p', {}, 'Found at ', h('span', { class: 'mono' }, found.url), '. Pick a model, and the station keeps both.') : tried && h('p', {}, tried.length > 1 ? `Not found. The station tried ${tried.length} addresses.` : 'Not found.')),
      tried && h('details', { open: !found }, h('summary', {}, 'What each address answered'), h('ul', { class: 'list' }, tried.map(attempt))),
      tried && !found && h('div', { 'data-testid': 'let-in' }, h('h3', {}, 'What to do'), h('ol', { class: 'steps' }, h('li', {}, 'Check that the program is running on that computer.'), letIn[program].map((s) => h('li', {}, s)),
        h('li', {}, 'If it runs on another computer, or uses another port, type its address above. Then look again.'))),
      found && offers(found.answer, undefined, (model) => use(found.url, model))];
  }

  return card({ is: 'set', 'data-testid': 'setup' }, h('h2', {}, title),
    h('p', { class: 'soft' }, 'The station looks for it on this computer when you press the button, and never by itself.'),
    choice('Program', programs, program, (v) => { program = v; tried = undefined; problem = ''; out.update(); }),
    h('label', { class: 'field' }, h('span', {}, 'Address'), field), out,
    h('p', { class: 'dim small' }, 'Only an owner can change the address, and only to a computer in your own network. Your records go where it leads.'));
}

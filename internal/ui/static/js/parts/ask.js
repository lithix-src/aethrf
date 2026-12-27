// "Ask the local agent": questions to the model that the owner connected, on the first
// page. Opening it asks nothing. Without a model it is one line that says how to add one.
import { h, icon, region, swap } from '../lib/dom.js';
import { get, post, remove } from '../lib/api.js';
import { when } from '../lib/format.js';
import { can, isOwner, mayScan, state } from '../lib/store.js';
import { sources, turn } from './answer.js';
import { alarm, badge, button, card, confirm, link } from './fields.js';
import { depth, depthChoice } from './highlights.js';

const root = '/v1/discussions';
const MOST = 20;
const ideas = ['What stands out in the newest scan?', 'What could I receive here, and what have we not tried?', 'How does a signal become a record?'];
const OPERATE = 'aetherrf.operate';
const mayAsk = () => isOwner() || can('discuss');

let shown = null; // The discussion on the page. It stays while someone looks at other screens.
let whose = ''; // And goes when another login is used.

export function askPanel() {
  const el = h('div', { class: 'ask-panel' });
  if (!mayAsk()) return { el, close() {} };
  if (whose !== state.me.client_id) [shown, whose] = [null, state.me.client_id];
  let here = true;
  let timer;
  let earlier = [];
  let model = state.me.discuss?.connections[0].model;
  let sending = false;
  const answering = () => shown?.state === 'answering';
  const problem = h('div', {});

  // It starts unticked, and this browser remembers it. The station checks the right to scan with each question.
  const operate = h('input', { type: 'checkbox', checked: localStorage.getItem(OPERATE) === 'yes', onchange: () => { localStorage.setItem(OPERATE, operate.checked ? 'yes' : 'no'); limits.update(); } });
  const operates = () => mayScan() && operate.checked;
  const limits = region({ class: 'dim small' }, () => [operates()], () => `A model can be wrong. The records are the evidence. ${operates()
    ? 'It may start up to 3 scans for each question, in the usual queue. It cannot change schedules, settings or logins.' : 'It only reads: a scan that it proposes starts when you start it.'}`);

  const field = h('textarea', { rows: 1, maxlength: 2000, 'aria-label': 'Your question', placeholder: 'Ask what was recorded, what a frequency is for, or how this station works', onkeydown: (e) => {
    if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) { e.preventDefault(); ask(); }
  } });

  async function attempt(work) {
    try { await work(); swap(problem); return true; } catch (err) { swap(problem, alarm(err.message)); return false; } finally { if (here) draw(); }
  }

  async function ask() {
    const question = field.value.trim();
    if (!question || sending || answering()) return;
    sending = true;
    draw();
    await attempt(async () => {
      const more = shown && shown.turns.length < MOST;
      shown = await post(more ? `${root}/${shown.id}/questions` : root, { question, depth: depth(), ...(operates() && { operate: true }) }).finally(() => { sending = false; });
      field.value = '';
    });
    follow();
  }

  function follow() {
    clearTimeout(timer);
    if (!here || !answering()) return;
    timer = setTimeout(async () => {
      const id = shown?.id;
      await attempt(async () => {
        const next = await get(`${root}/${id}`);
        if (shown?.id === id) shown = next;
        if (!answering()) await list();
      });
      follow();
    }, 1000);
  }

  const list = async () => { earlier = (await get(root, { limit: 10 })).discussions; };
  const open = (id) => attempt(async () => { shown = await get(`${root}/${id}`); }).then(follow);
  const fresh = () => { shown = null; swap(problem); draw(); field.focus(); };
  async function drop(id) {
    if (!(await confirm('Delete this discussion?', 'The questions and answers are deleted for good. The records that they are about stay.', 'Delete it'))) return;
    await attempt(async () => {
      await remove(`${root}/${id}`);
      if (shown?.id === id) shown = null;
      await list();
    });
  }

  const talk = region({ class: 'talk' }, () => [shown], () => shown && [shown.turns.map((t) => turn(shown, t)), sources(shown)]);
  const doing = region({ role: 'status', class: 'soft small' }, () => [answering() && shown.turns.at(-1).doing], () => answering() && `${shown.turns.at(-1).doing}…`);
  const controls = region({ class: 'actions' }, () => [answering(), sending, shown?.id], () => [
    answering() ? button('Stop', () => attempt(async () => { shown = await post(`${root}/${shown.id}/stop`); }), { tone: 'danger' })
      : button(sending ? 'Asking' : 'Ask', ask, { tone: 'primary', disabled: sending }),
    shown && !answering() && button('New discussion', fresh)]);
  const chips = region({ class: 'signals' }, () => [Boolean(shown), sending], () => !shown && !sending && ideas.map((text) => h('button', { type: 'button', onclick: () => { field.value = text; ask(); } }, text)));
  const past = region({}, () => [earlier, shown?.id, answering()], () => {
    const others = earlier.filter((d) => d.id !== shown?.id);
    return others.length > 0 && h('details', { 'data-testid': 'earlier' }, h('summary', {}, 'Earlier discussions'), h('ul', { class: 'list' }, others.map((d) => h('li', {},
      h('div', {}, h('strong', {}, d.first_question), h('span', { class: 'dim small' }, `${when(d.updated_at, true)}${d.client_id === state.me.client_id ? '' : ', from another login'}`)),
      button('Open', () => open(d.id), { tone: 'small' }), d.state !== 'answering' && button('Delete', () => drop(d.id), { tone: 'small quiet-danger', 'aria-label': `Delete “${d.first_question}”` })))));
  });

  function draw() { [talk, doing, controls, chips, past].forEach((r) => r.update()); }

  const none = () => h('div', { class: 'note hint', 'data-testid': 'no-agent' }, icon('info'), h('p', {}, 'You can ask a model of your own about what the station records, for example one in Ollama. The station needs none. ',
    isOwner() || can('audit') ? h('a', { href: '#/settings/models' }, 'Set one up') : 'Its owner can set one up.'));
  const box = () => card({ class: 'ask', 'data-testid': 'ask' }, h('header', {}, h('div', { class: 'actions' }, h('h2', {}, 'Ask the local agent'), badge('', model)), depthChoice('Depth of the answers')),
    talk, doing, problem, h('div', { class: 'compose' }, field, controls),
    mayScan() && h('label', { class: 'check' }, operate, 'Let it start scans itself'), limits, chips, past);
  const place = () => swap(el, model ? box() : none());

  place();
  // Someone may have chosen a model since this page was opened.
  (async () => {
    try { state.me = await get('/v1/me'); } catch { return; }
    if (!here) return;
    const now = state.me.discuss?.connections[0].model;
    if (now !== model) { model = now; place(); }
    if (!model) return;
    await attempt(list);
    const busy = earlier.find((d) => d.state === 'answering' && d.client_id === state.me.client_id);
    if (shown || busy) await open((shown || busy).id);
  })();
  return { el, close() { here = false; clearTimeout(timer); } };
}

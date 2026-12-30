// "Ask the local agent": questions to the model that the owner connected, on the first
// page and on each record, also about one highlight or one frequency. It is a window of one size, and what is
// said scrolls inside. On the first page it is always in reach: beside the panels, or on a narrow screen as a bar
// at the bottom that opens. Opening it asks nothing. Without a model it is one line that says how to add one.
import { h, icon, region, swap } from '../lib/dom.js';
import { get, post, remove } from '../lib/api.js';
import { megahertz, when } from '../lib/format.js';
import { allow, allowed, onAllow } from '../lib/operate.js';
import { can, isOwner, mayScan, state } from '../lib/store.js';
import { sources, turn } from './answer.js';
import { alarm, badge, button, card, confirm, link } from './fields.js';
import { depth, depthChoice } from './highlights.js';
import { ready } from './players.js';
import { playing } from './steer.js';
import { recall } from './recall.js';
import { how, talker, voiceLine } from './voice.js';
import { onVoice, prefers, quiet, say, voice } from '../lib/voice.js';

const root = '/v1/discussions';
const MOST = 20;
const ideas = ['What is on the air right now?', 'What stands out in the newest scan?', 'What could I receive here, and what have we not tried?', 'How does a signal become a record?'];
// The model gets times as this browser shows them. Absent, it gets UTC.
const zone = () => Intl.DateTimeFormat().resolvedOptions().timeZone;
const mayAsk = () => isOwner() || can('discuss');

// What fits a question about one thing.
const about = {
  record: ['What stands out here, and why?', 'What could these signals be?', 'How was this measured?'],
  highlight: ['What does this mean?', 'What could explain it, and what speaks against that?', 'What should I look at next?'],
  frequency: ['What is this frequency for?', 'Is its level as usual?', 'What can I do with it here?'],
};
const kindOf = (t) => (t?.highlight_id ? 'highlight' : t?.frequency_hz ? 'frequency' : t?.observation_id ? 'record' : '');

const pages = new Map(); // The discussion on each page. It stays while someone looks at other screens.
let whose = ''; // And goes when another login is used.

// canAsk says whether a button that leads to a question makes sense.
export const canAsk = () => mayAsk() && Boolean(state.me.discuss);

// askPanel is for one record if it gets its ID, and then shows only what was asked about it.
// show(look, asked) puts something into the visuals of the page, and act(action) does what the
// agent answers with: see views/station.js. A record has neither.
// looking() says what the page shows, only with names and IDs: the station says what that is.
// kept() is called when someone kept an answer with a record.
export function askPanel({ show, act, record = '', kept, looking = () => ({}) }) {
  const el = h('div', { class: `ask-panel${act ? ' in-reach' : ''}` });
  if (!mayAsk()) return { el, about() {}, close() {} };
  if (whose !== state.me.client_id) { pages.clear(); whose = state.me.client_id; }
  let shown = pages.get(record) || null;
  const whole = record ? { observation_id: record } : null;
  let topic = whole && { about: whole, label: 'this record' }; // Of the next discussion.
  let here = true;
  let timer;
  let earlier = [];
  let model = state.me.discuss?.connections[0].model;
  let sending = false;
  let asked = 0; // When someone asked here. An older discussion changes no visuals.
  let following = false; // Until the person scrolls, the newest question stays in sight.
  // open shows all of the bar, or only the line to write in. Beside the panels it is always open.
  const unfold = (on = true) => { if (act) el.toggleAttribute('data-open', on); };
  const answering = () => shown?.state === 'answering';
  const problem = h('div', {});

  const operate = h('input', { type: 'checkbox', checked: allowed(), onchange: () => allow(operate.checked) });
  const operates = () => mayScan() && operate.checked;
  const places = () => state.me.discuss?.research || [];
  const tools = () => state.me.discuss?.tool_servers || [];
  const searched = () => shown?.sources.some((s) => s.outside);
  const used = () => shown?.sources.some((s) => s.tool_server);
  const limits = region({ class: 'dim small' }, () => [operates(), places().length, searched(), tools().length, used()], () => `A model can be wrong. The records are the evidence. ${operates() && (searched() || used())
    ? `It ${searched() ? 'searched the internet' : 'used a tool of your own'} in this discussion, so nothing starts by itself here. Start a new discussion for that.`
    : operates() ? 'It may start up to 3 scans for each question after the station’s own look, and cannot change schedules, settings or logins.' : 'It only reads: a scan that it proposes starts when you start it.'}${places().length ? ` It may search ${places().join(' and ')} on the internet.` : ''}${tools().length ? ` It may use tools of your own: ${tools().join(', ')}.` : ''}`);

  const field = h('textarea', { rows: 1, maxlength: 2000, 'aria-label': 'Your question', placeholder: record ? 'Ask about this record' : 'Ask what is on the air', onkeydown: (e) => {
    if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) { e.preventDefault(); ask(); }
  } });

  const mine = (d) => d.client_id === state.me.client_id;
  const before = recall(field);
  const put = (d) => { shown = d; if (mine(d)) before.opened(d); };

  async function attempt(work) {
    try { await work(); pages.set(record, shown); swap(problem); return true; } catch (err) { swap(problem, alarm(err.message)); return false; } finally { if (here) draw(); }
  }

  // spoken is whether it was said and not typed. The answer is then short, and is spoken too.
  async function ask(spoken = false) {
    const question = field.value.trim();
    if (!question || sending || answering()) return;
    if (!spoken) quiet();
    unfold();
    ready(question);
    sending = true;
    following = true;
    asked = Date.now();
    draw();
    await attempt(async () => {
      const more = shown && shown.turns.length < MOST;
      put(await post(more ? `${root}/${shown.id}/questions` : root, { question, depth: depth(), time_zone: zone(), look: true, act: Boolean(act), page: { ...looking(), playing: playing() }, ...(spoken && { spoken }), ...(operates() && { operate: true }), ...(!more && topic && { about: topic.about }) }).finally(() => { sending = false; }));
      field.value = '';
      before.reset();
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
        if (shown?.id !== id) return;
        const before = shown.turns.at(-1);
        const had = JSON.stringify(before.show);
        shown = next;
        const { show: look, action } = shown.turns.at(-1);
        // Once, and only for what was asked here.
        if (act && asked && action?.starts && !before.action) { act(action); unfold(false); }
        if (asked && shown.turns.at(-1).say) say(id, shown.turns.length, shown.turns.at(-1).say);
        if (show && asked && look && JSON.stringify(look) !== had) show(look, asked);
        if (!answering()) await list();
      });
      follow();
    }, 1000);
  }

  // Someone talks: the voice of the station stops at once, and so does an answer that is not done.
  let stopping = null;
  const mic = talker({
    starts() {
      unfold();
      ready('play tv'); // Whatever is asked for, the press is the click that lets it be heard.
      stopping = answering() ? halt() : null;
    },
    async heard(text) {
      await stopping;
      field.value = text;
      if (prefers().check) field.focus(); else ask(prefers().aloud);
    },
  });
  const halt = () => attempt(async () => { shown = await post(`${root}/${shown.id}/stop`); });

  const list = async () => { earlier = (await get(root, { limit: 10, ...whole })).discussions; before.listed(earlier.filter(mine)); };
  const open = (id) => attempt(async () => { put(await get(`${root}/${id}`)); [asked, following] = [0, true]; }).then(follow);
  const fresh = () => { shown = null; pages.delete(record); swap(problem); draw(); field.focus(); };
  // start is for a button elsewhere: a new discussion about one thing, which asks nothing yet.
  function start(what, label) {
    if (answering()) { swap(problem, alarm('The model is still answering. Ask about this when it is done.')); reach(); return; }
    topic = { about: what, label };
    fresh();
    reach();
  }
  const reach = () => { if (act) unfold(); else el.scrollIntoView({ block: 'start' }); };
  // look is for a button in the talk. What it shows is above, so the bar makes room for it.
  const look = show && ((...what) => { unfold(false); return show(...what); });
  async function drop(id) {
    if (!(await confirm('Delete this discussion?', 'The questions and answers are deleted for good. The records that they are about stay.', 'Delete it'))) return;
    await attempt(async () => {
      await remove(`${root}/${id}`);
      if (shown?.id === id) shown = null;
      before.dropped(id);
      await list();
    });
  }
  // What the discussion is about, or the next one will be.
  function subject() {
    const a = shown ? shown.about : topic?.about;
    if (!kindOf(a)) return null;
    const words = !shown ? topic.label : a.frequency_hz ? `${megahertz(a.frequency_hz)} MHz` : a.highlight_id ? 'a highlight of a record' : 'a record';
    const away = shown && !record && a.observation_id;
    return h('p', { class: 'soft small', 'data-testid': 'about' }, 'About ', away ? h('a', { href: `#/record/${a.observation_id}` }, words) : shown && record ? words.replace('a record', 'this record') : h('strong', {}, words), ' ',
      !shown && topic !== null && topic.about !== whole && button(record ? 'Ask about the whole record' : 'Ask about the station', () => { topic = whole && { about: whole, label: 'this record' }; draw(); }, { tone: 'small' }));
  }
  const subjects = region({}, () => [shown?.id, topic?.label, Boolean(topic)], subject);

  const talk = region({ class: 'turns' }, () => [shown, voice.about?.state], () => shown && [shown.turns.map((t) => turn(shown, t, { show: look, act: act && ((what) => { unfold(false); return act(what); }), record, kept, sent: (d) => { put(d); pages.set(record, d); following = false; draw(); }, goOn: (text) => { field.value = text; ask(); }, say: voice.about?.state === 'ready' && say })), sources(shown, look)]);
  const doing = region({ role: 'status', class: 'soft small' }, () => [answering() && shown.turns.at(-1).doing], () => answering() && `${shown.turns.at(-1).doing}…`);
  const controls = region({ class: 'actions controls' }, () => [answering(), sending, shown?.id], () => [
    answering() ? button('Stop', halt, { tone: 'danger' })
      : button(sending ? 'Asking' : 'Ask', () => ask(), { tone: 'primary', disabled: sending }),
    shown && !answering() && button('New discussion', fresh)]);
  const chips = region({ class: 'signals' }, () => [Boolean(shown), sending, topic?.label], () => !shown && !sending && (about[kindOf(topic?.about)] || ideas).map((text) => h('button', { type: 'button', onclick: () => { field.value = text; ask(); } }, text)));
  const past = region({}, () => [earlier, shown?.id, answering()], () => {
    const others = earlier.filter((d) => d.id !== shown?.id);
    return others.length > 0 && h('details', { 'data-testid': 'earlier' }, h('summary', {}, 'Earlier discussions'), h('ul', { class: 'list' }, others.map((d) => h('li', {},
      h('div', {}, h('strong', {}, d.first_question), h('span', { class: 'dim small' }, `${when(d.updated_at, true)}${d.client_id === state.me.client_id ? '' : ', from another login'}`)),
      button('Open', () => open(d.id), { tone: 'small' }), d.state !== 'answering' && button('Delete', () => drop(d.id), { tone: 'small quiet-danger', 'aria-label': `Delete “${d.first_question}”` })))));
  });

  const still = () => { following = false; };
  const said = h('div', { class: 'talk', 'data-testid': 'talk', tabindex: '0', role: 'group', 'aria-label': 'The discussion', onwheel: still, ontouchmove: still, onpointerdown: still, onkeydown: still }, subjects, talk, doing, problem, chips, act && limits, past);

  function draw() {
    [subjects, talk, doing, controls, chips, past, limits].forEach((r) => r.update());
    const newest = talk.querySelector('.turn:last-of-type');
    if (following && newest) said.scrollTop += newest.getBoundingClientRect().top - said.getBoundingClientRect().top;
    if (newest && !sending && !answering()) following = false;
  }

  const line = voiceLine();
  const hint = region({ class: 'small' }, () => [voice.about?.state], how);
  const heard = onVoice(() => { line.update(); hint.update(); talk.update(); });

  const none = () => !record && h('div', { class: 'note hint', 'data-testid': 'no-agent' }, icon('info'), h('p', {}, 'You can ask a model of your own about what the station records, for example one in Ollama. The station needs none. ',
    isOwner() || can('audit') ? h('a', { href: '#/settings/models' }, 'Set one up') : 'Its owner can set one up.'));
  const title = h('h2', {});
  const named = () => { title.textContent = `Ask ${state.me.discuss?.agent_name || 'the local agent'}`; };
  const box = () => card({ is: ['act', 'Your agent'], class: 'ask', 'data-testid': 'ask' }, h('header', {}, h('div', { class: 'actions' }, title, badge('', model)), act && button('Close', () => { unfold(false); el.contains(document.activeElement) && document.activeElement.blur(); }, { tone: 'small folds', 'aria-label': 'Close the chat' }), depthChoice('Depth of the answers')),
    said, h('div', { class: 'compose', onfocusin: () => unfold() }, field, mic.el, controls), line,
    h('div', { class: 'under-chart' }, mayScan() && h('label', { class: 'check' }, operate, 'Let it start scans itself'), hint), !act && limits);
  const place = () => { named(); swap(el, model ? box() : none()); draw(); };

  if (act) el.addEventListener('keydown', (e) => { if (e.key === 'Escape' && el.hasAttribute('data-open')) { unfold(false); document.activeElement.blur(); } });
  // The page ends above the closed bar, however high it is.
  const size = act && new ResizeObserver(() => {
    if (getComputedStyle(el).position !== 'fixed') document.documentElement.style.removeProperty('--dock');
    else if (!el.hasAttribute('data-open')) document.documentElement.style.setProperty('--dock', `${el.offsetHeight}px`);
  });
  if (size) size.observe(el);
  place();
  const off = onAllow((on) => { operate.checked = on; limits.update(); });
  // Someone may have chosen a model since this page was opened.
  (async () => {
    try { state.me = await get('/v1/me'); } catch { return; }
    if (!here) return;
    const now = state.me.discuss?.connections[0].model;
    operate.checked = allowed();
    limits.update();
    named();
    if (now !== model) { model = now; place(); }
    if (!model) return;
    await attempt(list);
    const busy = earlier.find((d) => d.state === 'answering' && d.client_id === state.me.client_id);
    if (shown || busy) await open((shown || busy).id);
  })();
  return { el, about: start, close() { here = false; if (size) { size.disconnect(); document.documentElement.style.removeProperty('--dock'); } clearTimeout(timer); off(); heard(); mic.close(); } };
}

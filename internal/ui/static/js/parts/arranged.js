// The view that someone arranged on the first page, which every open first page follows: the line that
// says who it was, the panels below it, and the ways back.
import { h, icon, swap } from '../lib/dom.js';
import { get, post, remove, replace } from '../lib/api.js';
import { when } from '../lib/format.js';
import { announce } from '../lib/voice.js';
import { can, isOwner, refresh, state } from '../lib/store.js';
import { alarm, button } from './fields.js';
import { board } from './board.js';
import { palette } from './pointers.js';

const KEEP = 30_000; // So long nobody else takes away what a person has just chosen here.
const mayArrange = () => isOwner() || can('arrange');
const mine = (one) => one.by !== 'agent' && one.client_id !== undefined && one.client_id === state.me.client_id;

function whom(v) {
  const client = state.clients.find((c) => c.id === v.client_id)?.name;
  if (v.by === 'local_agent') return 'the local agent';
  if (v.by === 'agent') return v.agent_id ? `the agent ${v.agent_id}` : 'an agent';
  if (v.by === 'owner') return mine(v) ? 'you' : 'the owner';
  return mine(v) ? 'you' : client || 'another login';
}

// asked gets what arranged starts with. Whoever has other things to load first can ask for it meanwhile.
export function asked() {
  const both = Promise.all([get('/v1/dashboard'), get('/v1/dashboard/changes', { limit: 1 })]);
  both.catch(() => {}); // follow finds out.
  return both;
}

// whole adds to the usual page what changed in its band, and what lives there.
const whole = ({ panels, ...rest }) => ({ ...rest, panels: [...panels, { panel: 'band_context', from_hz: panels[0].from_hz, to_hz: panels[0].to_hz, title: 'What changed, and what lives here', ready: true }] });

// arranged follows the station's view, or its usual page. busy() is when a person last chose something on the
// page, or Infinity while something is open that must stay. changed(news) is called whenever the board was
// drawn, with whether another view is on it now.
export function arranged({ busy, changed }) {
  const may = mayArrange();
  const bar = h('div', {});
  const problem = h('div', {});
  let known; // What the station shows, by its ID. Undefined until the first answer.
  let answer = null;
  let shown = null; // The view that is drawn here. Null for the usual page.
  let left = null; // The one that someone left on this page only.
  let asking = false;
  let record = state.latest?.id;
  let closed = false;
  let waits = false; // For someone who uses the page.

  // act does what someone here asked for, and says whether the station took it.
  const act = async (work) => {
    swap(problem);
    try {
      answer = await work();
      known = answer.view?.id;
      left = null;
      waits = false;
      draw();
      refresh().catch(() => {});
      return true;
    } catch (err) { swap(problem, alarm(err.message)); return false; }
  };
  const on = board({ may, keep: (next) => act(() => replace('/v1/dashboard/view', next)) });
  const list = may && palette(on);
  const opener = may && button('Situation board', () => act(() => replace('/v1/dashboard/view', { panels: [{ panel: 'situation_board' }] })), { mark: 'pulse' });
  const el = h('div', { class: 'stack' }, h('div', { class: 'tools' }, bar, list?.opener), problem, list?.el, on.el);

  function draw(opening = false) {
    const v = answer.view;
    if (left && left !== v?.id) left = null;
    const next = left ? null : v || null;
    const news = next?.id !== shown?.id;
    shown = next;
    on.show(next || whole(answer.usual), !next);
    changed(news);
    // An answer of the local agent is heard by itself.
    if (news && next && !opening && next.by !== 'local_agent') announce(next);
    if (left) offer(v, 'A view is arranged on this station.');
    else swap(bar, v ? h('div', { class: 'note shown', 'data-testid': 'arranged', role: 'status' }, icon('agent'), h('p', {}, `Arranged by ${whom(v)}, ${when(v.set_at)}`), h('div', { class: 'actions' }, may
      ? [answer.can_go_back && button('Previous view', () => act(() => post('/v1/dashboard/back')), { tone: 'small' }), button('Reset view', () => act(() => remove('/v1/dashboard/view')), { tone: 'small' })]
      : button('Leave it on this page', () => { left = v.id; draw(); }, { tone: 'small' })))
      : may && h('p', { class: 'dim small how' }, 'Press ', h('strong', {}, 'Edit'), ' on a panel to change, size or remove it.', h('span', {}, ' Drag it there to move it.')));
    list?.update();
    if (opener) opener.hidden = v?.panels.length === 1 && v.panels[0].panel === 'situation_board' && !left;
  }

  const offer = (v, text) => swap(bar, h('div', { class: 'note shown', 'data-testid': 'offered', role: 'status' }, icon('agent'), h('p', {}, text), button('Show it', () => { left = null; waits = false; draw(); }, { tone: 'small' })));

  // Whoever asked for the change sees it at once. Anyone else may just be using the page.
  // With `opening` nobody has seen anything here yet. What someone holds is never taken out of their hand.
  async function follow(opening = false, answers = null) {
    const id = state.station.dashboard_view_id;
    if (closed || asking || state.silentSince || on.active()) return;
    if (waits && Date.now() - busy() >= KEEP) { waits = false; draw(); }
    const news = record !== state.latest?.id;
    if (id === known && answer && !news) return;
    asking = true;
    try {
      const [next, { changes }] = await (answers || asked());
      if (closed || on.active()) return;
      record = state.latest?.id;
      const other = next.view?.id !== known;
      answer = next;
      known = next.view?.id;
      if (!opening && other && !(changes[0] && mine(changes[0])) && Date.now() - busy() < KEEP) {
        waits = true;
        offer(next.view, next.view ? `${whom(next.view).replace(/^./, (c) => c.toUpperCase())} arranged another view.` : 'The usual page was brought back.');
      } else if (!waits) draw(opening);
      else if (!other) return;
    } catch { /* Asked again with the next round. */ } finally { asking = false; }
  }

  return {
    el, opener,
    on: () => Boolean(shown),
    home: on.home,
    move: on.move,
    start: (answers) => follow(true, answers),
    update() {
      follow();
      on.update(shown && shown.id === answer?.view?.id ? answer.view.panels : undefined);
    },
    close() { closed = true; on.close(); },
  };
}

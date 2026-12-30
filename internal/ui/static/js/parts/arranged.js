// The view that someone arranged on the first page, which every open first page follows: the line that
// says who it was, the panels below it, and the ways back.
import { h, icon, swap } from '../lib/dom.js';
import { get, post, remove, replace } from '../lib/api.js';
import { when } from '../lib/format.js';
import { announce } from '../lib/voice.js';
import { can, isOwner, refresh, state } from '../lib/store.js';
import { alarm, button } from './fields.js';
import { editor } from './editor.js';
import { panel } from './panels.js';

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

// about is what makes two panels the same: their pointers, and not what the station says about them now.
const about = (p) => JSON.stringify({ ...p, title: 0, ready: 0, missing: 0 });

// arranged follows the station's view. busy() is when a person last chose something on the page, or
// Infinity while something is open that must stay. changed(shown) is called when the panels come or go.
export function arranged({ busy, changed }) {
  const bar = h('div', {});
  const grid = h('div', { class: 'panels-box' });
  const problem = h('div', {});
  const beside = h('div', { class: 'panels-beside' }); // What the usual page has next to the spectrum.
  let near = [];
  const opener = mayArrange() && button('Situation board', () => act(() => replace('/v1/dashboard/view', { panels: [{ panel: 'situation_board' }] })), { mark: 'pulse' });
  const edit = mayArrange() && editor({ view: () => (shown && { layout: shown.layout, panels: shown.panels }) || usualNow(), apply: (next) => act(() => replace('/v1/dashboard/view', next)) });
  const el = h('div', { class: 'stack' }, bar, problem, edit?.el, grid);
  let known; // What the station shows, by its ID. Undefined until the first answer.
  let board = null; // Its answer.
  let shown = null; // The view that is drawn here.
  let left = null; // The one that someone left on this page only.
  let parts = [];
  let asking = false;
  let record = state.latest?.id;
  let closed = false;
  let waits = false; // For someone who uses the page.

  const act = async (work) => {
    swap(problem);
    try { board = await work(); known = board.view?.id; left = null; waits = false; draw(); refresh().catch(() => {}); } catch (err) { swap(problem, alarm(err.message)); }
  };

  // The large panel of the usual page is the page's own spectrum, which someone may have moved to another recipe.
  const usualNow = () => board && { layout: board.usual.layout, panels: board.usual.panels };

  function clear() {
    parts.forEach((p) => p.close());
    parts = [];
    swap(grid);
  }

  // drawUsual keeps a panel for as long as the station wants that kind, so that a player does not change its
  // station by itself with every scan.
  function drawUsual() {
    const wanted = shown ? [] : board.usual.panels.slice(1);
    if (wanted.map((p) => p.panel + (p.kind || '')).join() === near.map((p) => p.is).join()) return;
    near.forEach((p) => p.close());
    near = wanted.map((p) => Object.assign(panel(p, 'usual-panel'), { is: p.panel + (p.kind || '') }));
    swap(beside, near.map((p) => p.el));
  }

  function draw(opening = false) {
    const v = board.view;
    if (left && left !== v?.id) left = null;
    const next = left ? null : v;
    if (next?.id !== shown?.id) {
      const before = parts;
      parts = next ? next.panels.map((p) => before.find((one) => one.is === about(p)) || Object.assign(panel(p), { is: about(p) })) : [];
      before.filter((one) => !parts.includes(one)).forEach((one) => one.close());
      if (!next) swap(grid);
      else {
        swap(grid, h('div', { class: 'panels', 'data-layout': next.layout }, parts.map((p) => p.el)));
      }
      shown = next;
      changed(Boolean(next));
      // An answer of the local agent is heard by itself.
      if (next && !opening && next.by !== 'local_agent') announce(next);
    }
    if (left) offer(v, 'A view is arranged on this station.');
    else swap(bar, v && h('div', { class: 'note shown', 'data-testid': 'arranged', role: 'status' }, icon('agent'), h('p', {}, `Arranged by ${whom(v)}, ${when(v.set_at)}`), h('div', { class: 'actions' }, mayArrange()
      ? [board.can_go_back && button('Previous view', () => act(() => post('/v1/dashboard/back')), { tone: 'small' }), button('Reset view', () => act(() => remove('/v1/dashboard/view')), { tone: 'small' })]
      : button('Leave it on this page', () => { left = v.id; draw(); }, { tone: 'small' }))));
    drawUsual();
    edit?.update();
    if (opener) opener.hidden = v?.panels.length === 1 && v.panels[0].panel === 'situation_board' && !left;
  }

  const offer = (v, text) => swap(bar, h('div', { class: 'note shown', 'data-testid': 'offered', role: 'status' }, icon('agent'), h('p', {}, text), button('Show it', () => { left = null; waits = false; draw(); }, { tone: 'small' })));

  // Whoever asked for the change sees it at once. Anyone else may just be using the page.
  // With `opening` nobody has seen anything here yet.
  async function follow(opening = false) {
    const id = state.station.dashboard_view_id;
    if (closed || asking || state.silentSince) return;
    if (waits && Date.now() - busy() >= KEEP) { waits = false; draw(); }
    const news = record !== state.latest?.id;
    if (id === known && board && !news) return;
    asking = true;
    try {
      const [next, { changes }] = await Promise.all([get('/v1/dashboard'), get('/v1/dashboard/changes', { limit: 1 })]);
      if (closed) return;
      record = state.latest?.id;
      const other = next.view?.id !== known;
      board = next;
      known = next.view?.id;
      if (!opening && other && !(changes[0] && mine(changes[0])) && Date.now() - busy() < KEEP) {
        waits = true;
        offer(next.view, next.view ? `${whom(next.view).replace(/^./, (c) => c.toUpperCase())} arranged another view.` : 'The usual page was brought back.');
      } else if (!waits) draw(opening);
      else if (!other) return;
    } catch { /* Asked again with the next round. */ } finally { asking = false; }
  }

  return {
    el, opener, beside, changer: edit?.opener,
    on: () => Boolean(shown),
    start: () => follow(true),
    update() {
      follow();
      parts.forEach((p, i) => p.update(shown?.id === board.view?.id ? board.view?.panels[i] : undefined));
      near.forEach((p) => p.update());
    },
    close() { closed = true; clear(); near.forEach((p) => p.close()); },
  };
}

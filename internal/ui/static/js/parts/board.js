// The panels of the first page as one board: which there are, in which order and how large, and the ways to
// change that by hand. parts/arranged.js says what the station wants to see on it and keeps what someone did.
import { h, icon, swap } from '../lib/dom.js';
import { COLUMNS, high, MOST, rowsFor, sizeOf, wide, WIDE, widthIn } from '../lib/grid.js';
import { profile, state } from '../lib/store.js';
import { dragging } from './drag.js';
import { panel } from './panels.js';
import { nameOf, optionsMenu } from './pointers.js';

const WAIT = 500; // After the last key, so that five steps are one change.

// pointers leaves out what the station says about a panel, which it does not take back.
const pointers = ({ title, ready, missing, width, height, ...rest }) => rest;
// about is what makes two panels the same: what they point to, and neither their size nor what is said about them now.
const bare = ({ width, height, ...p }) => p;
const about = (p) => JSON.stringify(pointers(p));
const kind = (p) => p.panel + (p.kind || '');

// isOwn says whether a panel is the page's own spectrum with its waterfall: a whole band, and no record or frequency.
export const isOwn = (p) => p.panel === 'spectrum_focus' && !p.frequency_hz && !p.observation_id && !p.baseline_id
  && (!p.from_hz || state.profiles.some((r) => r.spectrum_sweep?.start_hz === p.from_hz && r.spectrum_sweep.stop_hz === p.to_hz));

const move = (into, el, before = null) => { if (into.moveBefore && el.isConnected && into.isConnected) into.moveBefore(el, before); else into.insertBefore(el, before); };

// board keeps with keep({ layout, panels }), which answers whether the station took it.
export function board({ may, keep }) {
  const grid = h('div', { class: `panels${may ? ' arranges' : ''}` });
  const said = h('p', { class: 'unseen', role: 'status', 'data-testid': 'moved' });
  const el = h('div', { class: 'panels-box' }, said, grid);
  let list = []; // { tile, width, height } in order. Without a size in a fixed layout.
  let layout = '';
  let saved = null; // What the station has.
  let timer = 0;
  let held = false;

  const single = () => grid.clientWidth < WIDE;
  const needs = (tile) => (tile.own ? 11 : sizeOf(tile.p.panel).height);
  // freed is what lies there with the sizes that it has on this screen, so that nothing jumps when it is lifted.
  const freed = () => (layout === 'free' ? list : list.map(({ tile }, i) => ({ tile, width: layout === 'usual' && i > 2 ? COLUMNS : widthIn(layout, i, tile.p.panel), height: single() ? needs(tile) : rowsFor(tile.el.offsetHeight) })));

  const calm = matchMedia('(prefers-reduced-motion: reduce)');
  // lay shows a list, and lets everything glide to its place.
  function lay(next, as = 'free') {
    const before = new Map(list.map(({ tile }) => [tile, tile.el.getBoundingClientRect()]));
    // One that the station still has may come back, so its player and its map stay.
    for (const { tile } of list) if (!next.some((n) => n.tile === tile)) { if (saved.list.some((s) => s.tile === tile)) tile.el.hidden = true; else tile.el.remove(); }
    [list, layout] = [next, as];
    grid.dataset.layout = as;
    grid.classList.toggle('usual', as === 'usual');
    if (as === 'usual') grid.dataset.layout = 'main_left';
    list.forEach(({ tile, width, height }, i) => {
      if (!tile.el.isConnected || tile.el.parentNode !== grid) grid.append(tile.el);
      tile.el.hidden = false;
      tile.el.style.order = i;
      tile.el.toggleAttribute('data-first', i === 0);
      tile.el.toggleAttribute('data-small', as === 'free' && width <= 4);
      if (as === 'free') { tile.el.style.setProperty('--w', width); tile.el.style.setProperty('--h', height); }
    });
    if (calm.matches) return;
    for (const { tile } of list) {
      const was = before.get(tile);
      if (!was || 'held' in tile.el.dataset) continue;
      tile.el.getAnimations().forEach((a) => a.cancel());
      const now = tile.el.getBoundingClientRect();
      const [x, y] = [was.left - now.left, was.top - now.top];
      if (was.width && now.width && Math.abs(x) + Math.abs(y) > 1) tile.el.animate([{ transform: `translate(${x}px, ${y}px)` }, { transform: 'none' }], { duration: 180, easing: 'ease-out' });
    }
  }
  const undo = () => { clearTimeout(timer); timer = 0; lay(saved.list, saved.as); };

  // A narrow page has no sizes to change, so a fixed layout stays what it is there. The usual page has more panels than one.
  const named = () => (saved.as === 'usual' ? 'free' : saved.as);
  const asked = (next) => {
    const fixed = layout === 'free' && saved.as !== 'free' && single() && next.length === saved.list.length && next.every((o) => saved.list.some((s) => s.tile === o.tile));
    const as = fixed ? named() : 'free';
    return { layout: as, panels: next.map(({ tile, width, height }) => ({ ...pointers(tile.p), ...(as === 'free' && { width, height }) })) };
  };
  async function done(next) {
    clearTimeout(timer);
    timer = 0;
    lay(next);
    if (!(await keep(asked(next))) && !timer) undo();
  }
  const soon = (next) => { lay(next); clearTimeout(timer); timer = setTimeout(() => { timer = 0; done(list); }, WAIT); };
  const drag = dragging({ grid, single, freed, lay, hold: () => { menu.close(); held = true; }, done: (next) => { held = false; done(next); }, undo: () => { held = false; undo(); } });

  const tell = (text) => { said.textContent = text; };
  // What the menu and the keys do with a panel.
  const does = {
    shift(tile, by) {
      const next = [...freed()];
      const i = next.findIndex((o) => o.tile === tile);
      const to = Math.min(next.length - 1, Math.max(0, i + by));
      next.splice(to, 0, ...next.splice(i, 1));
      if (to !== i) soon(next);
      tell(`${nameOf(tile.p.panel)}: place ${to + 1} of ${next.length}`);
      tile.el.scrollIntoView({ block: 'nearest' });
    },
    grow(tile, [across, down]) {
      if (single()) return tell('This screen has one column, and each panel has the height that it needs.');
      const next = freed().map((o) => (o.tile === tile ? { tile, width: wide(o.width + across), height: high(o.height + down) } : o));
      const now = next.find((o) => o.tile === tile);
      soon(next);
      return tell(`${nameOf(tile.p.panel)}: ${now.width} of 12 columns wide, ${now.height} rows high`);
    },
    remove(tile) {
      if (list.length < 2) return tell('The last panel stays. “Reset view” brings the usual page back.');
      const next = freed().filter((o) => o.tile !== tile);
      done(next);
      next[0].tile.grip?.focus({ preventScroll: true });
      return tell(`${nameOf(tile.p.panel)} removed. “Previous view” brings it back.`);
    },
    point: (tile, p) => keep({ layout: named(), panels: (named() === 'free' ? freed() : list).map((o) => ({ ...pointers(o.tile === tile ? p : o.tile.p), ...(named() === 'free' && { width: o.width, height: o.height }) })) }),
    count: () => list.length,
    place: (tile) => list.findIndex((o) => o.tile === tile),
    single,
  };
  const menu = optionsMenu(does);

  const KEYS = { ArrowLeft: [-1, 0], ArrowUp: [0, -1], ArrowRight: [1, 0], ArrowDown: [0, 1] };
  function onKey(event, tile) {
    const step = KEYS[event.key];
    if (step && !event.altKey && !event.ctrlKey && !event.metaKey) { if (event.shiftKey) does.grow(tile, step); else does.shift(tile, step[0] + step[1]); }
    else if (event.key === 'Delete') does.remove(tile);
    else if (event.key === 'Escape' && timer) undo();
    else return;
    menu.close();
    event.preventDefault();
  }

  function tileOf(p, own = false) {
    const tile = { p, own, part: null, body: h('div', { class: 'tile-body' }) };
    tile.el = h('div', { class: 'tile', 'data-testid': 'tile', 'data-tile': p.panel, 'data-new': nameOf(p.panel) }, tile.body);
    if (!may) return tile;
    tile.grip = h('button', { type: 'button', class: 'grip', title: 'Press it to change, size or remove this panel. Drag it to move the panel', 'aria-label': `Edit ${p.title || nameOf(p.panel)}`, 'aria-haspopup': 'dialog', onclick: () => menu.toggle(tile), onkeydown: (e) => onKey(e, tile), onpointerdown: (e) => drag.lift(e, tile) }, icon('grip'), h('span', {}, 'Edit'));
    const edge = (name, way) => h('div', { class: `size ${name}`, 'aria-hidden': 'true', onpointerdown: (e) => drag.pull(e, tile, way) });
    tile.el.append(tile.grip, edge('right', [1, 0]), edge('bottom', [0, 1]), edge('corner', [1, 1]));
    // With a mouse the whole top of a panel moves it. A finger scrolls there.
    tile.el.addEventListener('pointerdown', (e) => { if (e.pointerType === 'mouse' && e.target.closest('header') && !e.target.closest('button, a, input, select, label, summary')) drag.lift(e, tile); });
    return tile;
  }

  // fill puts into a tile what it shows. The page's own spectrum comes from the page.
  function fill(tile, p, own, testid) {
    if (tile.own !== own || (tile.part && tile.is !== about(p))) { tile.part?.close(); tile.part = null; swap(tile.body); }
    Object.assign(tile, { p, is: about(p), own });
    tile.grip?.setAttribute('aria-label', `Edit ${p.title || nameOf(p.panel)}`);
    if (tile.own) return;
    if (!tile.part) { tile.part = panel(bare(p), testid); swap(tile.body, tile.part.el); }
    tile.part.el.dataset.testid = testid;
  }

  // show draws what the station has: a view, or the usual page. What is already there stays, also a player that
  // plays, and on the usual page it keeps its station when another one is stronger with the next scan.
  function show(view, usual) {
    if (held || timer) return;
    const alike = usual ? kind : about;
    const rest = [...new Set([...list, ...(saved?.list || [])].map((o) => o.tile))];
    const take = (test) => { const i = rest.findIndex(test); return i < 0 ? null : rest.splice(i, 1)[0]; };
    const tiles = view.panels.map((p) => take((t) => alike(t.p) === alike(p)));
    // One that shows something else now stays at its place, and so does the focus in it.
    view.panels.forEach((p, i) => { if (!tiles[i] && !usual) tiles[i] = take((t) => t.p.panel === p.panel); });
    let one = false; // The page has only one spectrum of its own.
    const next = view.panels.map((p, i) => {
      const own = !one && isOwn(p);
      one ||= own;
      const tile = tiles[i] || tileOf(p, own);
      fill(tile, usual && !own && tiles[i] && saved?.as === 'usual' ? tile.p : p, own, usual ? 'usual-panel' : 'panel');
      return { tile, width: p.width, height: p.height };
    });
    rest.forEach((t) => { t.part?.close(); t.el.remove(); if (menu.on(t)) menu.close(); });
    saved = { list: next, as: usual ? 'usual' : view.layout };
    lay(next, saved.as);
    next.forEach(({ tile }, i) => { if (grid.moveBefore && grid.children[i] !== tile.el) move(grid, tile.el, grid.children[i]); });
    menu.update();
  }

  return {
    el, show,
    active: () => held || Boolean(timer),
    full: () => list.length >= MOST,
    // home is where the page's own spectrum belongs, if the board has it, and what it is to show.
    home: () => list.find((o) => o.tile.own)?.tile,
    move,
    // take adds a new panel that someone drags in from `event`, and add one at the end. pick() says what it points to.
    take: (event, name, pick) => drag.bring(event, {
      name: nameOf(name), size: sizeOf(name), make: () => { menu.close(); held = true; return tileOf({ panel: name }); },
      async drop({ list: next, one }) {
        const p = await pick();
        held = false;
        if (!p) return undo();
        one.tile.p = p;
        return done(next);
      },
    }),
    async add(p) {
      const tile = tileOf(p);
      const size = isOwn(p) ? { width: 8, height: 11 } : sizeOf(p.panel);
      await done([...freed(), { tile, ...size }]);
      list.at(-1).tile.el.scrollIntoView({ block: 'center' });
      tell(`${nameOf(p.panel)} added.`);
    },
    update(described) {
      if (held) return;
      list.forEach(({ tile }, i) => tile.part?.update(described?.[i]));
    },
    close() { clearTimeout(timer); list.forEach(({ tile }) => tile.part?.close()); menu.close(); },
  };
}

// What a pointer does with the panels of the first page: it lifts one, brings a new one, or pulls an edge. The
// others make room while it moves, and nothing is kept until it is let go. Escape puts everything back.
import { h } from '../lib/dom.js';
import { below, COLUMNS, far, GAP, high, rects, ROW, wide } from '../lib/grid.js';

const START = 6; // A shorter way is a click.
const EDGE = 70; // So close to the top or bottom of what is seen, the page moves along.
const STAY = 20; // A place must be better by this much, so that nothing flickers between two.

const css = (name) => parseFloat(getComputedStyle(document.documentElement).getPropertyValue(name)) || 0;

// press follows one pointer from where it went down. begin() is called once it moved, move(at) for each step
// and whenever the page moved below it, and end(keep) when it is let go or taken back.
export function press(event, { begin, move, end }) {
  if (event.button || !event.isPrimary) return;
  const el = event.currentTarget;
  const { pointerId, clientX, clientY } = event;
  let at = { x: clientX, y: clientY };
  let on = false;
  let frame = 0;
  const top = document.querySelector('.strip-box')?.getBoundingClientRect().bottom || 0;
  el.setPointerCapture(pointerId);

  function along() {
    const low = innerHeight - css('--dock');
    const by = at.y < top + EDGE ? at.y - top - EDGE : at.y > low - EDGE ? at.y - low + EDGE : 0;
    const was = scrollY;
    if (by) scrollBy({ top: Math.max(-18, Math.min(18, by / 3)), behavior: 'instant' });
    if (scrollY !== was) move(at);
    frame = requestAnimationFrame(along);
  }
  const moved = (e) => {
    if (e.pointerId !== pointerId) return;
    at = { x: e.clientX, y: e.clientY };
    if (!on) {
      if (Math.hypot(at.x - clientX, at.y - clientY) < START) return;
      on = true;
      document.body.classList.add('holding');
      begin();
      along();
    }
    move(at);
  };
  const done = (keep) => {
    for (const [what, f] of heard) el.removeEventListener(what, f);
    window.removeEventListener('keydown', key, true);
    if (!on) return;
    cancelAnimationFrame(frame);
    document.body.classList.remove('holding');
    // The browser calls this a click as well.
    const swallow = (e) => { e.stopPropagation(); e.preventDefault(); };
    el.addEventListener('click', swallow, { capture: true, once: true });
    setTimeout(() => el.removeEventListener('click', swallow, true), 60);
    end(keep);
  };
  const key = (e) => { if (e.key === 'Escape' && on) { e.preventDefault(); e.stopPropagation(); done(false); } };
  // A finger that lets go while it moves is no swipe. Otherwise the browser swallows the next tap for about a second.
  const own = (e) => { if (on && e.cancelable) e.preventDefault(); };
  const heard = [['pointermove', moved], ['pointerup', (e) => e.pointerId === pointerId && done(true)], ['pointercancel', () => done(false)], ['touchmove', own]];
  for (const [what, f] of heard) el.addEventListener(what, f, { passive: false });
  window.addEventListener('keydown', key, true);
}

// dragging works on a board: `list()` are the panels as they lie, each { tile, width, height }, freed() the same
// with sizes, hold() keeps news from the station away, lay(list) shows another order, and done(list) keeps it, or undo() does not.
export function dragging({ grid, single, freed, lay, hold, done, undo }) {
  const slot = h('div', { class: 'slot' });
  const inGrid = (at) => { const b = grid.getBoundingClientRect(); return { x: at.x - b.left, y: at.y - b.top, inside: at.x > b.left - 20 && at.x < b.right + 20 && at.y > b.top - 40 && at.y < b.bottom + 60 }; };
  const places = (list) => (single() ? below(list.map((o) => o.tile.el.offsetHeight || 120), grid.clientWidth) : rects(list, grid.clientWidth));

  // fitting is the order in which `one` comes to lie closest to the point, in one of the `sizes`.
  function fitting(others, sizes, point, now) {
    let best = null;
    for (const one of sizes) {
      for (let i = 0; i <= others.length; i++) {
        const list = [...others.slice(0, i), one, ...others.slice(i)];
        const score = far(point, places(list)[i]) - (now && now.i === i && now.one.width === one.width ? STAY : 0);
        if (!best || score < best.score) best = { list, i, one, score };
      }
    }
    return best;
  }

  // lift moves a panel that is there.
  function lift(event, tile) {
    const box = tile.el.getBoundingClientRect();
    const held = { x: event.clientX - box.left, y: event.clientY - box.top };
    let others;
    let now;
    press(event, {
      begin() {
        hold();
        const list = freed();
        const i = list.findIndex((o) => o.tile === tile);
        now = { list, i, one: list[i] };
        others = list.filter((o) => o.tile !== tile);
        tile.el.dataset.held = '';
        lay(list);
        grid.append(slot);
        held.x = Math.min(held.x, tile.el.offsetWidth - 24);
      },
      move(at) {
        const point = inGrid(at);
        const next = fitting(others, [now.one], point, now);
        if (next.i !== now.i) { now = next; lay(now.list); }
        const { offsetLeft: x, offsetTop: y, offsetWidth: w, offsetHeight: tall } = tile.el;
        Object.assign(slot.style, { left: `${x}px`, top: `${y}px`, width: `${w}px`, height: `${tall}px` });
        tile.el.style.transform = `translate(${point.x - held.x - x}px, ${point.y - held.y - y}px)`;
      },
      end(keep) {
        slot.remove();
        delete tile.el.dataset.held;
        tile.el.style.transform = '';
        if (keep) done(now.list); else undo();
      },
    });
  }

  // bring puts a new panel where it is let go. make() gives its tile, and size() how large it is at most.
  function bring(event, { make, size, name, drop }) {
    const chip = h('div', { class: 'carried', 'aria-hidden': 'true' }, name);
    let others;
    let sizes;
    let now = null;
    press(event, {
      begin() { document.body.append(chip); },
      move(at) {
        chip.style.transform = `translate(${at.x + 12}px, ${at.y + 12}px)`;
        const point = inGrid(at);
        if (!point.inside) { if (now) { now = null; undo(); } return; }
        if (!now) {
          others = freed();
          const tile = make();
          // Next to narrower panels it becomes as narrow, if that is where someone holds it.
          sizes = [...new Set([size.width, ...others.map((o) => o.width).filter((w) => w < size.width)])].map((width) => ({ ...size, tile, width }));
          lay([...others, sizes[0]]);
        }
        const next = fitting(others, sizes, point, now);
        if (!now || next.i !== now.i || next.one.width !== now.one.width) { now = next; lay(now.list); }
      },
      end(keep) {
        chip.remove();
        if (keep && now) drop(now); else if (now) undo();
      },
    });
  }

  // pull sizes one by its right edge, its lower one, or both.
  function pull(event, tile, [across, down]) {
    const from = { x: event.clientX, y: event.clientY + scrollY };
    let list;
    let was;
    let size;
    press(event, {
      begin() { hold(); list = freed(); was = size = list.find((o) => o.tile === tile); tile.el.dataset.sized = ''; lay(list); },
      move(at) {
        const column = (grid.clientWidth + GAP) / COLUMNS;
        const next = { ...size, width: across ? wide(was.width + (at.x - from.x) / column) : was.width, height: down ? high(was.height + (at.y + scrollY - from.y) / (ROW + GAP)) : was.height };
        if (next.width === size.width && next.height === size.height) return;
        size = next;
        list = list.map((o) => (o.tile === tile ? size : o));
        lay(list);
      },
      end(keep) { delete tile.el.dataset.sized; if (keep) done(list); else undo(); },
    });
  }
  return { lift, bring, pull };
}

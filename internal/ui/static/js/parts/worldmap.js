// A map that can be moved and zoomed, with a marker for each sender. It knows nothing about
// radio: it draws places, and says which one was chosen.
import { h, icon, s, swap } from '../lib/dom.js';
import { draw } from '../lib/basemap.js';
import { around, bound, metersPerPixel, lonOf, latOf, near, widthAt, xOf, yOf } from '../lib/mercator.js';

export const shapes = {
  plane: 'M0-11 2-4 11 3v2.4L2 2.6V7.5l3 2.3V11.5L0 10.2-5 11.5V9.8L-2 7.5V2.6L-11 5.4V3L-2-4z',
  boat: 'M0-10 4.6-3V9H-4.6V-3z',
  dot: 'M-5 0A5 5 0 1 0 5 0A5 5 0 1 0-5 0',
  us: 'M0-8A8 8 0 1 0 0 8A8 8 0 1 0 0-8M0-4.5A4.5 4.5 0 1 1 0 4.5A4.5 4.5 0 1 1 0-4.5M0-2A2 2 0 1 0 0 2A2 2 0 1 0 0-2',
  square: 'M-7-7H7V7H-7z',
  me: 'M-7 0A7 7 0 1 0 7 0A7 7 0 1 0-7 0',
  station: 'M-1.6-3-7.5 10H-4.6L0-.6 4.6 10H7.5L1.6-3A4 4 0 1 0-1.6-3z',
  fixed: 'M0-6.5 6.5 0 0 6.5-6.5 0z',
};
const WORLD = { x: 0.5, y: 0.42, width: widthAt(2) };
const TOP = 48; // Pixels that the scale and the buttons take.
const nice = [1, 2, 3, 5];

function scaleOf(view) {
  const meters = metersPerPixel(view);
  let best = 0;
  for (let ten = 10; ten <= 1e7; ten *= 10) for (const n of nice) if ((n * ten) / meters <= 120) best = Math.max(best, n * ten);
  const nautical = best / 1852;
  return { px: best / meters, text: `${best >= 1000 ? `${best / 1000} km` : `${best} m`} · ${Number(nautical.toFixed(nautical < 10 ? 1 : 0))} nm` };
}

// worldMap starts where kept left off, if someone had moved it, and keeps what they do in it.
export function worldMap(kept, pick) {
  let places = [];
  let chosen = '';
  let [w, hi] = [0, 0];
  let view = kept.view || WORLD;
  let asked = 0;
  const canvas = h('canvas', { 'aria-hidden': 'true' });
  const way = s('line', { class: 'way', hidden: true });
  const marks = s('svg', { class: 'marks' }, way);
  let ends = null; // Two places with a line between them.
  const scale = h('div', { class: 'map-scale mono', 'data-testid': 'scale' });
  const shown = new Map(); // The marker of each place. They stay the same elements, so that none loses the focus.

  const later = () => { asked ||= requestAnimationFrame(paint); };
  const move = (next, own = true) => { view = bound(next, w, hi); if (own) kept.view = view; later(); };
  const zoom = (by, px = w / 2, py = hi / 2) => {
    const next = bound({ ...view, width: view.width * by }, w, hi).width;
    // What is under the pointer stays there.
    move({ x: view.x + (px - w / 2) * (1 / view.width - 1 / next), y: view.y + (py - hi / 2) * (1 / view.width - 1 / next), width: next });
  };
  const at = (p) => [(near(xOf(p.lon), view.x) - view.x) * view.width + w / 2, (yOf(p.lat) - view.y) * view.width + hi / 2];

  function marker(key, area) {
    const el = s('g', { role: 'button', tabindex: 0, 'data-testid': 'marker', onclick: () => { if (!dragged) pick(key); }, onkeydown: (e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); pick(key); } } },
      s('circle', { r: 15, class: 'touch' }), s('circle', { r: 15, class: 'ring' }), s('path', {}), s('circle', { r: 0, class: 'reach' }), s('rect', { class: 'area', hidden: true }), s('text', { x: 15, y: 4 }));
    // An area lies below everything else, so that it covers nobody.
    if (area) way.after(el); else marks.append(el);
    return el;
  }

  function paint() {
    asked = 0;
    if (!w || !hi) return;
    const sharp = devicePixelRatio || 1;
    if (canvas.width !== Math.round(w * sharp) || canvas.height !== Math.round(hi * sharp)) [canvas.width, canvas.height] = [Math.round(w * sharp), Math.round(hi * sharp)];
    const ctx = canvas.getContext('2d');
    ctx.setTransform(sharp, 0, 0, sharp, 0, 0);
    draw(ctx, view, w, hi, later);
    const bar = scaleOf(view);
    scale.style.setProperty('--wide', `${bar.px}px`);
    if (scale.textContent !== bar.text) scale.textContent = bar.text;
    way.toggleAttribute('hidden', !ends);
    if (ends) ends.map(at).forEach(([x, y], i) => { way.setAttribute(`x${i + 1}`, x.toFixed(1)); way.setAttribute(`y${i + 1}`, y.toFixed(1)); });
    const boxes = [];
    for (const p of [...places].sort((a, b) => (b.key === chosen) - (a.key === chosen))) {
      const el = shown.get(p.key);
      const [x, y] = at(p);
      el.setAttribute('transform', `translate(${x.toFixed(1)} ${y.toFixed(1)})`);
      const wide = p.reach ? p.reach / metersPerPixel({ y: yOf(p.lat), width: view.width }) : 0;
      el.children[3].setAttribute('r', wide > 12 ? wide.toFixed(0) : 0);
      // A place that is only known to be in a square is drawn as that square, as soon as it is large enough to see.
      if (p.square) {
        const [side, high] = [(p.square / 360) * view.width, (yOf(p.lat - p.square / 2) - yOf(p.lat + p.square / 2)) * view.width];
        el.toggleAttribute('data-area', side > 18);
        el.children[4].toggleAttribute('hidden', side <= 18);
        for (const [name, v] of Object.entries({ x: -side / 2, y: -high / 2, width: side, height: high })) el.children[4].setAttribute(name, v.toFixed(1));
      }
      // A name that would cover another one is left out. Choosing its marker shows it.
      const box = [x - 12, y - 9, x + 20 + p.name.length * 7.3, y + 9];
      const free = !boxes.some((b) => box[0] < b[2] && box[2] > b[0] && box[1] < b[3] && box[3] > b[1]);
      if (free) boxes.push(box);
      el.lastChild.toggleAttribute('hidden', !free || Boolean(p.quiet && !el.hasAttribute('data-area')));
    }
  }

  const visible = (p) => { const [x, y] = at(p); return x > 0 && y > 0 && x < w && y < hi; };
  const fit = () => { kept.view = null; const next = around(places, w, hi); if (next) move(next, false); };

  // Dragging counts only after a few pixels, so that a click on a marker stays a click.
  const fingers = new Map();
  let dragged = false;
  const span = () => { const [a, b] = [...fingers.values()]; return b ? Math.hypot(a[0] - b[0], a[1] - b[1]) : 0; };
  const spot = (e) => { const box = el.getBoundingClientRect(); return [e.clientX - box.left, e.clientY - box.top]; };
  const down = (e) => { if (e.target.closest('.map-buttons') || e.button) return; if (!fingers.size) dragged = false; fingers.set(e.pointerId, spot(e)); };
  const drag = (e) => {
    const from = fingers.get(e.pointerId);
    if (!from) return;
    const to = spot(e);
    if (!dragged && Math.hypot(to[0] - from[0], to[1] - from[1]) < 5) return;
    if (!dragged) { dragged = true; el.setPointerCapture(e.pointerId); }
    const before = span();
    fingers.set(e.pointerId, to);
    const share = fingers.size; // Two fingers each move it half of the way.
    move({ ...view, x: view.x - (to[0] - from[0]) / share / view.width, y: view.y - (to[1] - from[1]) / share / view.width });
    if (before) { const [a, b] = [...fingers.values()]; zoom(span() / before, (a[0] + b[0]) / 2, (a[1] + b[1]) / 2); }
  };
  const up = (e) => fingers.delete(e.pointerId);
  const keys = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] };
  const press = (e) => {
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    if (keys[e.key]) move({ ...view, x: view.x + (keys[e.key][0] * 80) / view.width, y: view.y + (keys[e.key][1] * 80) / view.width });
    else if (e.key === '+' || e.key === '=') zoom(2);
    else if (e.key === '-') zoom(0.5);
    else return;
    e.preventDefault();
  };
  const control = (label, click, content) => h('button', { type: 'button', class: 'button small', ...(label && { title: label, 'aria-label': label }), onclick: click }, content);
  const el = h('div', { class: 'worldmap', 'data-testid': 'map', tabindex: 0, role: 'group', 'aria-label': 'Map. Arrow keys move it, plus and minus zoom.', onpointerdown: down, onpointermove: drag, onpointerup: up, onpointercancel: up, onkeydown: press, ondblclick: (e) => { if (!e.target.closest('.map-buttons')) zoom(2, ...spot(e)); } },
    canvas, marks, scale, h('div', { class: 'map-buttons' }, control('Zoom in', () => zoom(2), icon('plus')), control('Zoom out', () => zoom(0.5), icon('minus')), control('', fit, 'Show all')));
  el.addEventListener('wheel', (e) => { e.preventDefault(); zoom(2 ** (-e.deltaY * (e.deltaMode ? 0.05 : 0.002)), ...spot(e)); }, { passive: false });
  const sized = new ResizeObserver(() => {
    const first = !w;
    [w, hi] = [el.clientWidth, el.clientHeight];
    if (!w) return;
    if (kept.view || !places.length) move(view, Boolean(kept.view)); else if (first || !places.every(visible)) fit(); else later();
  });
  sized.observe(el);

  return {
    el,
    // middle is where the middle of the map is, and how far off that may be: about a finger's width.
    middle: () => ({ latitude: latOf(view.y), longitude: lonOf(view.x), accuracy: 20 * metersPerPixel(view) }),
    // see fills the map with all of them, or only brings a single one into sight. It returns the view.
    see(some, closest) {
      const next = around(some, w - 60, hi - 2 * TOP, closest); // Nobody ends up under the buttons.
      if (next && (closest || some.length > 1 || !some.every(visible))) move({ ...next, y: next.y - TOP / 2 / next.width });
      return view;
    },
    view: () => view,
    holds: (some) => some.every(visible),
    // clear moves the map if the chosen marker is under something that lies in its lower left corner, wide by high.
    clear(wide, high) {
      const p = places.find((one) => one.key === chosen);
      const [x, y] = p ? at(p) : [0, 0];
      if (p && x < wide + 24 && y > hi - high - 24) move({ ...view, x: view.x - Math.min(w * 0.4, wide + 60 - x) / view.width });
    },
    close: () => { sized.disconnect(); cancelAnimationFrame(asked); },
    // show replaces the places. Each has key, kind, shape, name, label, lat, lon, turn in degrees, fresh, and
    // reach if it may be that many meters away, or square if it is in a square of that many degrees. The name of a quiet
    // one is only shown in its square. between are two places to join with a line.
    show(next, selected, between = null) {
      [places, chosen, ends] = [next, selected, between];
      const keep = new Set(next.map((p) => p.key));
      for (const [key, one] of shown) if (!keep.has(key)) { one.remove(); shown.delete(key); }
      for (const p of next) {
        if (!shown.has(p.key)) shown.set(p.key, marker(p.key, p.square));
        const one = shown.get(p.key);
        const values = { 'aria-label': p.label, 'data-kind': p.kind, 'data-age': p.fresh ? 'new' : 'old', 'aria-pressed': String(p.key === selected) };
        for (const [name, value] of Object.entries(values)) if (one.getAttribute(name) !== value) one.setAttribute(name, value);
        one.children[2].setAttribute('d', shapes[p.shape]);
        one.children[2].setAttribute('transform', `rotate(${p.shape === 'fixed' ? 0 : p.turn || 0})`);
        if (one.lastChild.textContent !== p.name) swap(one.lastChild, p.name);
      }
      // Until someone moves the map, it follows the places.
      if (w && !kept.view && next.length && !next.every(visible)) fit(); else later();
    },
  };
}

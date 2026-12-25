// One level over time, with the typical range behind it. The line breaks wherever nothing
// was measured.
import { h, s, swap } from '../lib/dom.js';
import { db, span, when } from '../lib/format.js';
import { bounds } from '../lib/spectra.js';
import { LEFT, RIGHT, axisX, gridY, linear, sized, ticks, timeTicks } from './scale.js';
import { hatches } from './timeline.js';

const HEIGHT = 230;
const TOP = 26;
const BOTTOM = 24;

// trend draws `data()`: { from, to, points: [{ t, db }], gaps, typical: [low, high], rise, cadence }.
export function trend(data) {
  const box = h('div', { class: 'chart trend', 'data-testid': 'over-time' });
  const redraw = sized(box, (width) => {
    const { from, to, points, gaps, typical, rise, cadence } = data();
    const levels = points.map((p) => p.db);
    const [low, high] = bounds(levels, typical);
    const x = linear(from, to, LEFT, width - RIGHT);
    const y = linear(low, high, HEIGHT - BOTTOM, TOP);
    let d = '';
    let last = null;
    for (const p of points) {
      if (Number.isNaN(p.db)) { last = null; continue; }
      const broken = !last || p.t - last.t > 2.5 * cadence || gaps.some((g) => g.from < p.t && g.to > last.t);
      d += `${broken ? 'M' : 'L'}${x(p.t).toFixed(1)} ${y(p.db).toFixed(1)}`;
      last = p;
    }
    const few = points.length < 100;
    const hover = s('g', { class: 'hover', visibility: 'hidden' }, s('circle', { r: 4 }), s('text', { y: 14, 'text-anchor': 'middle' }));
    const view = s('svg', { width, height: HEIGHT, role: 'img', 'aria-label': 'Level over time. The findings below say the same in words.' }, hatches('o-'),
      typical && s('rect', { x: LEFT, width: width - LEFT - RIGHT, y: y(typical[1]), height: Math.max(2, y(typical[0]) - y(typical[1])), class: 'typical' }),
      gridY(ticks(low, high, 5), y, width), axisX(timeTicks(from, to, width / 90).map(({ t, label }) => ({ at: t, label })), x, HEIGHT - 6),
      gaps.map((g) => {
        const a = Math.max(LEFT, x(g.from));
        const wide = Math.max(2, Math.min(width - RIGHT, x(g.to)) - a);
        return [s('rect', { x: a, y: TOP, width: wide, height: HEIGHT - BOTTOM - TOP, fill: `url(#o-${g.state})`, class: 'band' }),
          wide > 34 && s('text', { x: a + wide / 2, y: 18, class: 'gap-label', 'text-anchor': 'middle' }, `${span(g.to - g.from)} gap`)];
      }),
      s('path', { d, class: 'line latest' }), points.filter((p, i) => !Number.isNaN(p.db) && (few || lonely(points, i, cadence))).map((p) => s('circle', { cx: x(p.t), cy: y(p.db), r: few ? 2.5 : 1.5, class: 'dot' })),
      rise && s('g', { class: 'rise' }, s('line', { x1: x(rise), x2: x(rise), y1: TOP, y2: HEIGHT - BOTTOM })), hover);
    view.addEventListener('pointermove', (event) => {
      const t = linear(LEFT, width - RIGHT, from, to)(event.clientX - box.getBoundingClientRect().left);
      const p = points.reduce((best, q) => (!Number.isNaN(q.db) && (!best || Math.abs(q.t - t) < Math.abs(best.t - t)) ? q : best), null);
      if (!p || Math.abs(x(p.t) - x(t)) > 30) { hover.setAttribute('visibility', 'hidden'); return; }
      hover.setAttribute('visibility', 'visible');
      hover.children[0].setAttribute('cx', x(p.t));
      hover.children[0].setAttribute('cy', y(p.db));
      hover.children[1].setAttribute('x', Math.min(width - 90, Math.max(LEFT + 70, x(p.t))));
      hover.children[1].textContent = `${when(p.t)}  ${db(p.db)}`;
    });
    view.addEventListener('pointerleave', () => hover.setAttribute('visibility', 'hidden'));
    swap(box, view);
  });
  box.redraw = redraw;
  return box;
}

const lonely = (points, i, cadence) => [points[i - 1], points[i + 1]].every((q) => !q || Math.abs(q.t - points[i].t) > 2.5 * cadence);

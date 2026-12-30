// Axes that every chart shares, so that charts stacked on each other line up.
import { s } from '../lib/dom.js';
import { clock } from '../lib/format.js';

export const LEFT = 52;
export const RIGHT = 14;

export const linear = (from, to, a, b) => (v) => a + ((v - from) / (to - from)) * (b - a);

export function ticks(low, high, most) {
  const raw = (high - low) / most;
  const base = 10 ** Math.floor(Math.log10(raw));
  const step = [1, 2, 2.5, 5, 10].map((m) => m * base).find((v) => v >= raw);
  const out = [];
  for (let v = Math.ceil(low / step - 1e-9) * step; v <= high + step * 1e-6; v += step) out.push(Number(v.toPrecision(12)));
  return out;
}

const steps = [1, 5, 10, 15, 30, 60, 120, 180, 360, 720, 1440].map((m) => m * 60_000);

export function timeTicks(from, to, most) {
  const step = steps.find((v) => (to - from) / v <= most) || steps.at(-1);
  const zone = new Date(from).getTimezoneOffset() * 60_000;
  const out = [];
  for (let t = Math.ceil((from - zone) / step) * step + zone; t <= to; t += step) out.push(t);
  return out.map((t) => ({ t, label: step >= steps.at(-1) ? new Date(t).toLocaleDateString('en-US', { month: 'short', day: 'numeric' }) : clock(t) }));
}

export function axisX(marks, x, y) {
  return marks.map(({ at, label }) => s('text', { x: x(at), y, class: 'tick', 'text-anchor': 'middle' }, label));
}

export function gridY(values, y, width, format = (v) => String(v).replace('-', '−')) {
  return values.map((v) => [
    s('line', { x1: LEFT, x2: width - RIGHT, y1: y(v), y2: y(v), class: 'grid' }),
    s('text', { x: LEFT - 8, y: y(v) + 4, class: 'tick', 'text-anchor': 'end' }, format(v)),
  ]);
}

// sized redraws a chart when its box changes width. Where the style sheet lets the box take the room that a
// panel has (--fills), it draws as high as the box is, and otherwise as high as the chart always was.
export function sized(box, draw) {
  let width = 0;
  let high = 0;
  const redraw = () => { if (width) draw(width, high); };
  new ResizeObserver(([entry]) => {
    const next = Math.floor(entry.contentRect.width);
    const fills = getComputedStyle(box).getPropertyValue('--fills') ? Math.floor(entry.contentRect.height) : 0;
    if (next && (next !== width || fills !== high)) { [width, high] = [next, fills]; draw(width, high); }
  }).observe(box);
  return redraw;
}

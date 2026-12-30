// The line of one spectrum, with the usual level behind it and one locked reading.
import { h, s, swap } from '../lib/dom.js';
import { db, megahertz } from '../lib/format.js';
import { bounds, hzOf, snap, stopHz } from '../lib/spectra.js';
import { LEFT, RIGHT, axisX, gridY, linear, sized, ticks } from './scale.js';

const USUAL = 230;
const TOP = 26;
const BOTTOM = 24;

export const reading = (spectrum, peak) => `${megahertz(peak.hz, spectrum.binHz)} MHz  ${db(peak.db)}`;

function line(spectrum, levels, x, y) {
  let d = '';
  let down = false;
  levels.forEach((v, i) => {
    if (Number.isNaN(v)) { down = false; return; }
    d += `${down ? 'L' : 'M'}${x(hzOf(spectrum, i)).toFixed(1)} ${y(v).toFixed(1)}`;
    down = true;
  });
  return d;
}

// spectrumChart draws `data()`: { spectrum, lines: [{ levels, kind, spectrum? }], picked,
// range? }. A live view redraws it many times a second, so what the pointer does belongs to
// the box and not to the drawing.
export function spectrumChart(data, onPick, label) {
  const box = h('div', { class: 'chart spectrum', 'data-testid': 'spectrum' });
  let pointer = null;
  let drawn = null; // { spectrum, x, y, width, hover }
  const at = (px) => snap(drawn.spectrum, linear(LEFT, drawn.width - RIGHT, drawn.spectrum.startHz, stopHz(drawn.spectrum))(px));

  function follow() {
    if (!drawn) return;
    const { spectrum, x, y, width, hover } = drawn;
    const peak = pointer === null ? { db: NaN } : at(pointer);
    hover.setAttribute('visibility', Number.isNaN(peak.db) ? 'hidden' : 'visible');
    if (Number.isNaN(peak.db)) return;
    const px = x(peak.hz);
    hover.children[0].setAttribute('x1', px);
    hover.children[0].setAttribute('x2', px);
    hover.children[1].setAttribute('cx', px);
    hover.children[1].setAttribute('cy', y(peak.db));
    hover.children[2].setAttribute('x', Math.min(width - 80, Math.max(LEFT + 60, px)));
    hover.children[2].textContent = reading(spectrum, peak);
  }
  const place = (event) => event.clientX - box.getBoundingClientRect().left;
  box.addEventListener('pointermove', (event) => { pointer = place(event); follow(); });
  box.addEventListener('pointerleave', () => { pointer = null; follow(); });
  if (onPick) box.addEventListener('click', (event) => drawn && onPick(at(place(event))));

  const redraw = sized(box, (width, room) => {
    const height = room || USUAL;
    const { spectrum, lines, picked, range } = data();
    if (!spectrum) return;
    const [low, high] = range || bounds(...lines.map((l) => l.levels));
    const x = linear(spectrum.startHz, stopHz(spectrum), LEFT, width - RIGHT);
    const y = linear(low, high, height - BOTTOM, TOP);
    const marks = ticks(spectrum.startHz / 1e6, stopHz(spectrum) / 1e6, Math.min(10, width / 70)).map((mhz) => ({ at: mhz * 1e6, label: mhz }));
    const hover = s('g', { class: 'hover', visibility: 'hidden' }, s('line', { y1: TOP, y2: height - BOTTOM }), s('circle', { r: 4 }), s('text', { y: 14, 'text-anchor': 'middle' }));
    swap(box, s('svg', { width, height, role: 'img', 'aria-label': label() },
      gridY(ticks(low, high, 5), y, width), marks.map((m) => s('line', { x1: x(m.at), x2: x(m.at), y1: TOP, y2: height - BOTTOM, class: 'grid' })), axisX(marks, x, height - 6),
      lines.map((l) => s('path', { d: line(l.spectrum || spectrum, l.levels, x, y), class: `line ${l.kind}` })), hover, picked && lock(spectrum, picked, x, y, width, height)));
    drawn = { spectrum, x, y, width, hover };
    follow();
  });
  box.redraw = redraw;
  return box;
}

function lock(spectrum, picked, x, y, width, height) {
  const px = x(picked.hz);
  const right = px + 176 < width;
  return s('g', { class: 'lock' },
    s('line', { x1: px, x2: px, y1: TOP - 12, y2: height - BOTTOM }), s('circle', { cx: px, cy: y(picked.db), r: 4 }),
    s('rect', { x: right ? px + 8 : px - 164, y: 4, width: 156, height: 24, rx: 5 }),
    s('text', { x: right ? px + 86 : px - 86, y: 20, 'text-anchor': 'middle', 'data-testid': 'callout' }, reading(spectrum, picked)));
}

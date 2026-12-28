// When one frequency stood out: one strip for each scan. A tall strip is on, a short one is
// off, and a hatched part is time when nobody could look. What was between two scans is not
// known, so nothing is drawn there.
import { h, s, swap } from '../lib/dom.js';
import { span, when } from '../lib/format.js';
import { levelAt, quantile } from '../lib/spectra.js';
import { LEFT, RIGHT, axisX, linear, sized, timeTicks } from './scale.js';
import { hatches, states } from './timeline.js';

export const ABOVE = 8; // dB above the noise of its own scan, as for the strongest signals.
const HEIGHT = 96;
const TOP = 8;
const FLOOR = 70;

// scansOf says for each spectrum how far a frequency stood out. One without data there is left out.
export const scansOf = (spectra, hz) => spectra.map((sp) => ({ id: sp.id, t: sp.from, above: levelAt(sp, hz) - quantile([...sp.levels], 0.5) }))
  .filter((one) => !Number.isNaN(one.above)).map((one) => ({ ...one, on: one.above >= ABOVE }));

// activity draws `data()`: { from, to, scans, gaps, chosen }. onPick gets the scan of a click.
export function activity(data, onPick) {
  const box = h('div', { class: 'chart activity', 'data-testid': 'activity' });
  let places = [];
  box.addEventListener('click', (event) => {
    const at = event.clientX - box.getBoundingClientRect().left;
    const near = places.reduce((best, p) => (!best || Math.abs(p.x - at) < Math.abs(best.x - at) ? p : best), null);
    if (near && Math.abs(near.x - at) < 20) onPick(near.scan);
  });
  box.redraw = sized(box, (width) => {
    const { from, to, scans, gaps, chosen } = data();
    const x = linear(from, to, LEFT, width - RIGHT);
    const wide = Math.min(8, Math.max(1.2, (0.7 * (width - LEFT - RIGHT)) / Math.max(1, scans.length)));
    places = scans.map((scan) => ({ scan, x: x(scan.t) }));
    swap(box, s('svg', { width, height: HEIGHT, role: 'img', 'aria-label': summary(scans) }, hatches('a-'),
      ['On', 'Off'].map((text, i) => s('text', { x: LEFT - 8, y: [TOP + 16, FLOOR - 1][i], class: 'tick', 'text-anchor': 'end' }, text)),
      s('line', { x1: LEFT, x2: width - RIGHT, y1: FLOOR, y2: FLOOR, class: 'grid' }),
      gaps.map((g) => { const a = Math.max(LEFT, x(g.from)); return s('rect', { x: a, y: TOP, width: Math.max(2, Math.min(width - RIGHT, x(g.to)) - a), height: FLOOR - TOP, fill: `url(#a-${g.state})`, 'data-state': g.state }, s('title', {}, `${states[g.state]}, ${span(g.to - g.from)}`)); }),
      places.map(({ scan, x: at }) => s('rect', { x: at - wide / 2, y: scan.on ? TOP : FLOOR - 8, width: wide, height: scan.on ? FLOOR - TOP : 8, 'data-state': scan.on ? 'on' : 'off', class: `strip${scan.id === chosen ? ' chosen' : ''}` })),
      axisX(timeTicks(from, to, width / 90).map(({ t, label }) => ({ at: t, label })), x, HEIGHT - 6)));
  });
  return box;
}

export function summary(scans) {
  const on = scans.filter((one) => one.on);
  if (!scans.length) return 'No scan in this time';
  return `On in ${on.length} of ${scans.length} scans${on.length && on.length < scans.length ? `, first at ${when(on[0].t)} and last at ${when(on.at(-1).t)}` : ''}`;
}

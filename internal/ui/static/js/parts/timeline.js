// The coverage ribbon: what the station knows about a stretch of time, and what it does
// not. One path per state, so that a week with thousands of sweeps stays quick.
import { h, s, swap } from '../lib/dom.js';
import { gap } from '../lib/faults.js';
import { kindOf } from '../lib/radios.js';
import { span, when } from '../lib/format.js';
import { LEFT, RIGHT, axisX, linear, sized, timeTicks } from './scale.js';

export const states = {
  observed: 'Observed', simulation: 'Simulation', idle: 'Between sweeps', hardware_fault: 'Hardware fault',
  receiver_unavailable: 'Receiver software unavailable', station_offline: 'Station offline', no_record: 'Nothing known',
};
export const blind = ['hardware_fault', 'receiver_unavailable', 'station_offline'];

// hatches defines the fills. `prefix` keeps IDs apart when several charts share a page.
export function hatches(prefix) {
  const tile = (state, size, turn, ...marks) => s('pattern', { id: prefix + state, width: size, height: size, patternUnits: 'userSpaceOnUse', patternTransform: `rotate(${turn})` },
    s('rect', { width: size, height: size, class: `under ${state}` }), marks);
  return s('defs', {},
    tile('hardware_fault', 7, 45, s('rect', { width: 2.5, height: 7, class: 'ink hardware_fault' })),
    tile('receiver_unavailable', 7, -45, s('rect', { width: 1.5, height: 7, class: 'ink hardware_fault' })),
    tile('station_offline', 9, 0, s('rect', { y: 4, width: 5, height: 1.5, class: 'ink station_offline' })),
    tile('simulation', 6, 45, s('rect', { width: 3, height: 6, class: 'ink simulation' })));
}

const solid = ['observed', 'idle', 'no_record'];

export function ribbon(data) {
  const chart = h('div', { class: 'chart ribbon' });
  const key = h('ul', { class: 'key' });
  const tip = h('p', { class: 'tip', role: 'status' });
  const redraw = sized(chart, (width) => {
    const { from, to, segments } = data();
    const x = linear(from, to, LEFT, width - RIGHT);
    const paths = {};
    for (const g of segments) {
      const a = x(g.from);
      // A sweep of a few seconds would vanish in a day. It gets a mark that can be seen.
      const wide = Math.max(x(g.to) - a, g.state === 'idle' || g.state === 'no_record' ? 0 : 1.6);
      paths[g.state] = (paths[g.state] || '') + `M${a.toFixed(2)} 6h${wide.toFixed(2)}v34h${(-wide).toFixed(2)}z`;
    }
    const order = Object.keys(states).filter((k) => paths[k]).sort((a, b) => (b === 'idle') - (a === 'idle'));
    const view = s('svg', { width, height: 64, role: 'img', 'aria-label': order.map((k) => states[k]).join(', ') }, hatches('t-'),
      order.map((k) => s('path', { d: paths[k], 'data-state': k, class: `span ${k}`, fill: solid.includes(k) ? undefined : `url(#t-${k})` })),
      axisX(timeTicks(from, to, width / 90).map(({ t, label }) => ({ at: t, label })), x, 58));
    view.addEventListener('pointermove', (event) => {
      const t = linear(LEFT, width - RIGHT, from, to)(event.clientX - chart.getBoundingClientRect().left);
      const slack = ((to - from) / width) * 1.6;
      const near = segments.filter((g) => g.from <= t + slack && g.to >= t - slack);
      const g = near.find((n) => n.state !== 'idle') || near[0];
      if (g) tip.textContent = `${states[g.state]} · ${when(g.from, true)} – ${when(g.to, true)} · ${span(g.to - g.from)}${g.reason ? ` · ${gap(g, kindOf(g.receiver_id))}` : ''}`;
    });
    view.addEventListener('pointerleave', () => { tip.textContent = ''; });
    swap(chart, view);
    swap(key, Object.keys(states).filter((k) => paths[k]).map((k) => h('li', {}, swatch(k), states[k])));
  });
  return Object.assign(h('div', { 'data-testid': 'coverage' }, chart, h('div', { class: 'under' }, key, tip)), { redraw });
}

let swatches = 0;
export function swatch(state) {
  const id = `s${++swatches}-`;
  return s('svg', { class: 'swatch', 'aria-hidden': 'true' }, hatches(id),
    s('rect', { width: '100%', height: '100%', rx: 2, class: `span ${state}`, fill: solid.includes(state) ? undefined : `url(#${id}${state})` }));
}

export const parse = (coverage) => ({
  from: Date.parse(coverage.from), to: Date.parse(coverage.to),
  segments: coverage.segments.map((g) => ({ ...g, from: Date.parse(g.from), to: Date.parse(g.to) })),
});

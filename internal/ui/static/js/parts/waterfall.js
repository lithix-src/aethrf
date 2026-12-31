// The heatmap: one row for each stored sweep, newest on top. Time nobody observed is a
// labeled band of its own. It is never filled in from the rows around it.
import { h, s, swap } from '../lib/dom.js';
import { clock, span } from '../lib/format.js';
import { gap } from '../lib/faults.js';
import { kindOf } from '../lib/radios.js';
import { quantile, stopHz } from '../lib/spectra.js';
import { LEFT, RIGHT, linear, sized } from './scale.js';
import { hatches } from './timeline.js';

const HEIGHT = 200;
const BAND = 16;

// Dark to light, so that it also reads without color.
const ramp = [[10, 26, 51], [13, 58, 92], [15, 108, 128], [31, 164, 160], [94, 219, 186], [226, 247, 154]];

export function color(share) {
  const at = Math.min(0.9999, Math.max(0, share)) * (ramp.length - 1);
  const i = Math.floor(at);
  return ramp[i].map((c, k) => Math.round(c + (ramp[i + 1][k] - c) * (at - i)));
}

// waterfall draws `data()`: { spectra (oldest first, all of one range), gaps, picked, row }.
// With onPick, a click tells the sweep and the frequency there.
export function waterfall(data, onPick) {
  const box = h('div', { class: 'chart waterfall', 'data-testid': 'waterfall' });
  let places = []; // Where each sweep is, from the top.
  let across = null;
  if (onPick) box.addEventListener('click', (event) => {
    const at = box.getBoundingClientRect();
    const place = places.find((p) => event.clientY - at.top >= p.top && event.clientY - at.top < p.end);
    if (place) onPick(place.sp, across(event.clientX - at.left));
  });
  const redraw = sized(box, (width, room) => {
    places = [];
    const { spectra, gaps, picked, row: chosen } = data();
    if (!spectra.length) return;
    const rows = [];
    [...spectra].reverse().forEach((sp, i, all) => {
      rows.push({ sp });
      const older = all[i + 1];
      if (older) gaps.filter((g) => g.from < sp.from && g.to > older.to).reverse().forEach((g) => rows.push({ gap: g }));
    });
    const bands = rows.filter((r) => r.gap).length;
    const each = Math.max(2, Math.floor(((room || HEIGHT) - bands * BAND) / spectra.length));
    const height = each * spectra.length + bands * BAND;
    const inner = width - LEFT - RIGHT;
    const canvas = h('canvas', { width: inner, height, 'aria-hidden': 'true' });
    const c = canvas.getContext('2d');
    c.imageSmoothingEnabled = false;
    const sample = spectra.flatMap((sp) => [...sp.levels.filter((_, i) => i % 3 === 0)]);
    const [low, high] = [quantile(sample, 0.2), quantile(sample, 0.995)];
    let y = 0;
    const over = [];
    let labeled = -100;
    for (const row of rows) {
      if (row.gap) {
        const long = span(row.gap.to - row.gap.from);
        const words = inner > 480 ? ` ${gap(row.gap, kindOf(row.gap.receiver_id))} · ${clock(row.gap.from)} – ${clock(row.gap.to)} · ${long} ` : inner > 200 ? ` ${long} not observed ` : ` ${long} `;
        over.push(s('rect', { x: LEFT, y, width: inner, height: BAND, class: 'band', fill: `url(#w-${row.gap.state})` }),
          s('rect', { x: LEFT + (inner - words.length * 6.8) / 2, y, width: words.length * 6.8, height: BAND, class: 'band-back' }),
          s('text', { x: LEFT + inner / 2, y: y + 12, class: 'band-label', 'text-anchor': 'middle' }, words));
        y += BAND;
        continue;
      }
      // Rows can have bins of different widths, so each is drawn at its own and stretched.
      const strip = new OffscreenCanvas(row.sp.levels.length, 1);
      const pen = strip.getContext('2d');
      const image = pen.createImageData(strip.width, 1);
      row.sp.levels.forEach((v, i) => {
        if (Number.isNaN(v)) return; // Stays transparent.
        image.data.set([...color((v - low) / (high - low || 1)), 255], i * 4);
      });
      pen.putImageData(image, 0, 0);
      c.drawImage(strip, 0, y, inner, each);
      if (row.sp.source === 'manual_override') over.push(s('rect', { x: LEFT - 5, y, width: 4, height: each, class: 'ink hardware_fault' }));
      places.push({ sp: row.sp, top: y, end: y + each });
      if (row.sp.id === chosen) over.push(s('rect', { x: LEFT, y, width: inner, height: each, class: 'lock-row' }));
      if (y - labeled > 34) {
        over.push(s('text', { x: LEFT - 8, y: y + 10, class: 'tick', 'text-anchor': 'end' }, clock(row.sp.from)));
        labeled = y;
      }
      y += each;
    }
    const x = linear(spectra[0].startHz, stopHz(spectra[0]), LEFT, width - RIGHT);
    across = linear(LEFT, width - RIGHT, spectra[0].startHz, stopHz(spectra[0]));
    box.style.height = room ? '' : `${height}px`;
    swap(box, canvas, s('svg', { width, height, role: 'img', 'aria-label': `Heatmap of ${spectra.length} sweeps, newest on top` }, hatches('w-'), over,
      picked && s('line', { x1: x(picked.hz), x2: x(picked.hz), y1: 0, y2: height, class: 'lock-line' })));
  });
  box.redraw = redraw;
  return box;
}

export function legend() {
  const key = h('canvas', { width: 80, height: 8, 'aria-hidden': 'true' });
  const c = key.getContext('2d');
  for (let i = 0; i < 80; i++) { c.fillStyle = `rgb(${color(i / 79)})`; c.fillRect(i, 0, 1, 8); }
  return h('span', { class: 'legend' }, 'Low', key, 'High');
}

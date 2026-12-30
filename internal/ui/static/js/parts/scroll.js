// The live waterfall: every new spectrum pushes the older ones down. Time without a
// spectrum stays empty and is never filled in.
import { h } from '../lib/dom.js';
import { span } from '../lib/format.js';
import { quantile } from '../lib/spectra.js';
import { color } from './waterfall.js';

const ROWS = 150;

export function scroller() {
  const canvas = h('canvas', { class: 'scroll-map', height: ROWS, width: 1, role: 'img', 'aria-label': 'The last seconds, newest on top' });
  const pen = canvas.getContext('2d');
  const oldest = h('span', {}, '');
  const el = h('div', { 'data-testid': 'live-waterfall' }, canvas, h('div', { class: 'under-chart dim small mono scroll-time' }, h('span', {}, 'Now at the top'), oldest));
  let scale = null; // [low, high]
  let last = 0;
  let times = [];

  function push(rows) {
    // 'copy' also moves the empty rows. Drawn over the old picture, they would let it show through.
    pen.globalCompositeOperation = 'copy';
    pen.drawImage(canvas, 0, 0, canvas.width, ROWS - rows, 0, rows, canvas.width, ROWS - rows);
  }

  return {
    el,
    add(frame) {
      if (canvas.width !== frame.levels.length) { canvas.width = frame.levels.length; [scale, times, last] = [null, [], 0]; }
      const [low, high] = [quantile(frame.levels, 0.2), quantile(frame.levels, 0.995)];
      scale = scale ? [scale[0] * 0.95 + low * 0.05, scale[1] * 0.95 + high * 0.05] : [low, high];
      const usual = times.length > 1 ? (times[0] - times.at(-1)) / (times.length - 1) : 200;
      const missing = last ? Math.min(ROWS - 1, Math.round((frame.at - last) / usual) - 1) : 0;
      if (last && frame.at - last > 1500 && missing > 0) push(missing);
      push(1);
      const row = pen.createImageData(canvas.width, 1);
      frame.levels.forEach((v, i) => { if (!Number.isNaN(v)) row.data.set([...color((v - scale[0]) / (scale[1] - scale[0] || 1)), 255], i * 4); });
      pen.putImageData(row, 0, 0);
      last = frame.at;
      times.unshift(frame.at);
      if (times.length > ROWS) times.length = ROWS;
      oldest.textContent = times.length === ROWS ? `${span(times[0] - times.at(-1))} ago at the bottom` : '';
    },
  };
}

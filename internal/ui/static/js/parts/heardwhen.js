// Who was heard when: one line for each sender, from its first to its last message. It does
// not say that a sender was there all the time between.
import { h, s, swap } from '../lib/dom.js';
import { plural, when } from '../lib/format.js';
import { kindOf } from './devices.js';
import { kinds } from './messages.js';
import { axisX, linear, sized, timeTicks } from './scale.js';

const MOST = 30;
const ROW = 22;
const NAMES = 150;

const nameOf = (kind, one) => (kind === 'devices' ? one.name || (one.group === 'other' ? 'Not recognized' : kindOf(one)) : kinds[kind].place.name(one));

export function heardWhen(kind, list, from, to) {
  const all = [...list].sort((a, b) => a.first_heard_at.localeCompare(b.first_heard_at)).slice(0, MOST);
  const box = h('div', { class: 'chart heard-when', 'data-testid': 'heard-when' });
  sized(box, (width) => {
    const names = Math.min(NAMES, width * 0.36);
    const x = linear(from, Math.max(to, from + 1000), names, width - 16);
    const height = all.length * ROW + 24;
    const most = Math.floor(names / 7) - 1;
    const short = (text) => (text.length > most ? `${text.slice(0, most - 1)}…` : text);
    swap(box, s('svg', { width, height, role: 'img', 'aria-label': `${plural(all.length, 'sender')}, from the first to the last message of each. The table below has the same.` },
      all.map((one, i) => {
        const [a, b] = [Date.parse(one.first_heard_at), Date.parse(one.last_heard_at)];
        const y = i * ROW + ROW / 2;
        return s('g', { 'data-group': one.group || kind }, s('title', {}, `${nameOf(kind, one)}: ${when(a, true)} to ${when(b, true)}, ${plural(one.messages, 'message')}`),
          s('line', { x1: names, x2: width - 16, y1: y + ROW / 2, y2: y + ROW / 2, class: 'grid' }), s('text', { x: 0, y: y + 4, class: 'who' }, short(nameOf(kind, one))),
          s('rect', { x: x(a) - 3, y: y - 5, width: x(b) - x(a) + 6, height: 10, rx: 5, class: 'heard' }));
      }), axisX(timeTicks(from, to, (width - names) / 90).map(({ t, label }) => ({ at: t, label })), x, height - 6)));
  });
  return [box, list.length > MOST && h('p', { class: 'soft small' }, `The first ${MOST} of ${list.length}. The table has all of them.`)];
}

// The list beside the map: who was heard and where they are now. Whoever is new, or came back, is at the top.
// A row stays the same element while its values change, so that a click or the focus is never lost.
import { h, narrow, region, s, ticking } from '../lib/dom.js';
import { span } from '../lib/format.js';
import { now } from '../lib/store.js';
import { fromUs } from '../lib/us.js';
import { button, link } from './fields.js';
import { isNew } from './markers.js';
import { kinds } from './messages.js';
import { shapes } from './worldmap.js';

const MOST = 100;
const FEW = 6; // On a phone, where the page itself scrolls. The rest is one press away.
const ROSE = 5000; // For this long a row shows that it is new.

// ranking gives whoever appears, or is heard again after a while, a place above all others. Between those
// moments nobody changes places, however often they send.
export function ranking() {
  const ranks = new Map();
  let [next, first] = [0, true];
  return (places) => {
    const here = new Set(places.map((p) => p.key));
    for (const key of ranks.keys()) if (!here.has(key)) ranks.delete(key);
    for (const p of [...places].sort((a, b) => a.at - b.at)) {
      const [before, fresh] = [ranks.get(p.key), isNew(p)];
      if (!before || (fresh && !before.fresh)) ranks.set(p.key, { rank: ++next, fresh, rose: first ? 0 : Date.now() });
      else before.fresh = fresh;
    }
    if (places.length) first = false;
    return [...places].sort((a, b) => ranks.get(b.key).rank - ranks.get(a.key).rank).map((p) => [p, Date.now() - ranks.get(p.key).rose < ROSE]);
  };
}

// heardList needs what to do with a click, what opens the table of everything, and why it may be empty.
export function heardList({ pick, table, why, records }) {
  const order = ranking();
  const rows = new Map();
  let all = false;
  const shown = () => (narrow() && !all ? FEW : MOST);
  let seen = { places: [], chosen: '', left: '' };

  function row(key) {
    const shape = s('path', {});
    const mark = s('g', {}, shape);
    const [name, says, near] = [h('strong', {}), h('span', { class: 'soft small' }), h('span', { class: 'dim small' })];
    const one = { at: 0 };
    const age = ticking(() => span(now() - one.at), { class: 'small' });
    const el = h('li', {}, h('button', { type: 'button', class: 'plain', onclick: () => pick(key) },
      s('svg', { viewBox: '-12 -12 24 24', class: 'marks', 'aria-hidden': 'true' }, mark), h('span', { class: 'who' }, name, says, near), h('span', { class: 'ago' }, age, h('span', { class: 'dim small' }, ' ago'))));
    const text = (node, words) => { if (node.textContent !== words) node.textContent = words; };
    return Object.assign(one, { el, draw(p, rose, chosen) {
      const { place, brief } = kinds[p.kind];
      const turn = place.direction(p.sender);
      const kind = place.shape(p.sender, turn);
      one.at = p.at;
      shape.setAttribute('d', shapes[kind]);
      shape.setAttribute('transform', `rotate(${kind === 'fixed' ? 0 : turn || 0})`);
      mark.setAttribute('data-kind', p.kind);
      mark.setAttribute('data-age', isNew(p) ? 'new' : 'old');
      text(name, place.name(p.sender));
      text(says, brief(p.sender));
      text(near, fromUs(p.sender));
      age.tick();
      el.toggleAttribute('data-rose', rose);
      el.firstChild.setAttribute('aria-pressed', String(chosen));
    } });
  }

  const head = region({ class: 'heard-now' }, () => [seen.places.length, seen.places.filter(isNew).length, seen.places[0]?.at], () => {
    const { places } = seen;
    if (!places.length) return h('p', { class: 'soft', 'data-testid': 'nobody' }, why()[0], '.');
    return [h('strong', {}, `${places.length} on the map`), h('span', { class: 'soft small' }, `${places.filter(isNew).length} new, the last `, ticking(() => `${span(now() - Math.max(...places.map((p) => p.at)))} ago`))];
  });
  const list = h('ul', { class: 'list heard', 'data-testid': 'heard-list' });
  const foot = region({ class: 'stack' }, () => [seen.places.length, all, narrow(), seen.left], () => {
    const { places, left } = seen;
    return [places.length > shown() && (narrow() && !all ? button(`Show all ${places.length}`, () => { all = true; update(); }, { tone: 'small' }) : h('p', { class: 'soft small' }, `The newest ${shown()} of ${places.length}. The others are on the map.`)),
      left && h('p', { class: 'soft small', 'data-testid': 'unplaced' }, left),
      places.length > 0 && h('div', { class: 'actions' }, button('Everything they said, as a table', table, { tone: 'small' }), records && link('#/records?holds=aircraft', 'Records', 'small', 'records'))];
  });

  function update(next = seen) {
    seen = next;
    const ordered = order(seen.places).slice(0, shown());
    const keep = new Set(ordered.map(([p]) => p.key));
    for (const [key, one] of rows) if (!keep.has(key)) { one.el.remove(); rows.delete(key); }
    const focused = document.activeElement;
    ordered.forEach(([p, rose], i) => {
      if (!rows.has(p.key)) rows.set(p.key, row(p.key));
      const one = rows.get(p.key);
      one.draw(p, rose, p.key === seen.chosen);
      if (list.children[i] !== one.el) list.insertBefore(one.el, list.children[i] || null);
    });
    if (focused !== document.activeElement && list.contains(focused)) focused.focus({ preventScroll: true });
    head.update();
    foot.update();
  }
  return { el: h('div', { class: 'stack tight' }, head, list, foot), update };
}

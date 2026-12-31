// The panel beside the map: one part at a time, each with a tab that stays in sight and says how much is in it.
import { h } from '../lib/dom.js';
import { badge } from './fields.js';

// mapSide needs the parts as { id, title, el, count, needs, hidden }. count and needs are asked at every update:
// how many there are, and in words what waits for an answer there. chose(id) is told when someone opens one.
export function mapSide(parts, first, chose) {
  let open = parts.some((p) => p.id === first) ? first : parts[0].id;
  const tab = (p) => h('button', { type: 'button', role: 'tab', id: `tab-${p.id}`, 'aria-controls': `part-${p.id}`, onclick: () => show(p.id) }, h('span', {}, p.title));
  const tabs = parts.map(tab);
  const panes = parts.map((p) => h('div', { role: 'tabpanel', id: `part-${p.id}`, 'aria-labelledby': `tab-${p.id}`, class: 'stack' }, p.el));
  const keys = (e) => {
    const step = { ArrowRight: 1, ArrowLeft: -1 }[e.key];
    if (!step) return;
    e.preventDefault();
    const shown = parts.filter((p, i) => !tabs[i].hidden);
    const next = shown[(shown.findIndex((p) => p.id === open) + step + shown.length) % shown.length];
    show(next.id);
    tabs[parts.indexOf(next)].focus();
  };

  function show(id) {
    open = id;
    chose(id);
    draw();
    panes[parts.findIndex((p) => p.id === id)].scrollTop = 0;
  }
  function draw() {
    parts.forEach((p, i) => {
      const [here, many, needs] = [p.id === open, p.count?.() || 0, p.needs?.() || ''];
      tabs[i].hidden = Boolean(p.hidden?.());
      tabs[i].setAttribute('aria-selected', String(here));
      tabs[i].tabIndex = here ? 0 : -1;
      panes[i].hidden = !here;
      const said = `${many} ${needs}`;
      if (tabs[i].dataset.said === said) return;
      tabs[i].dataset.said = said;
      tabs[i].replaceChildren(tabs[i].firstChild, ...(needs ? [h('span', { class: 'badge warn', title: needs, 'aria-label': needs }, '?')] : many ? [badge('', String(many))] : []));
    });
  }
  draw();
  return { el: h('section', { class: 'map-side', 'data-testid': 'map-side' }, h('div', { class: 'side-tabs', role: 'tablist', 'aria-label': 'Beside the map', onkeydown: keys }, tabs), panes), show, update: draw };
}

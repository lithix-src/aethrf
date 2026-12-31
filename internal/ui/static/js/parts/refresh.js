// What arrives here now, of every kind, with the one button that looks again at all of it. What is new
// or unusually busy comes first. Only Refresh and the buttons of the news use the receiver.
import { h, region, ticking } from '../lib/dom.js';
import { why } from '../lib/faults.js';
import { every, span } from '../lib/format.js';
import { begin, end, fresh, load, often, renew, under } from '../lib/fresh.js';
import { can, isOwner, mayScan, now, refresh } from '../lib/store.js';
import { alarm, badge, button, card, choice, confirm, link } from './fields.js';
import { scanning } from './found.js';
import { listenButton } from './golive.js';
import { watchButton } from './screen.js';

const MHZ = 1e6;
const WIDEST = 200; // MHz, of a closer look.
const FIRST = 2; // As many news are in sight. The rest opens, so that what is below stays in reach.
const choices = [[0, 'Never'], [900, '15 min'], [1800, '30 min'], [3600, '1 h'], [10800, '3 h']];
const names = { television: 'TV', fm_radio: 'FM', weather_radio: 'Weather radio', aircraft: 'Aircraft', ships: 'Ships', sensors: 'Sensors', everything: 'Other' };
const pages = { television: '#/live', fm_radio: '#/live', weather_radio: '#/live', aircraft: '#/map', ships: '#/map' };
const states = { new: ['good', 'New'], busier: ['data', 'Busier'], changed: ['data', 'Changed'] };
const mayManage = () => isOwner() || can('manage');

// closer returns the range of a closer look: whole MHz around one signal or several.
function closer(n) {
  const [low, high] = n.from_hz ? [Math.floor(n.from_hz / MHZ), Math.ceil(n.to_hz / MHZ)] : [Math.round(n.frequency_hz / MHZ), Math.round(n.frequency_hz / MHZ)];
  const from = Math.min(Math.max(low - 5, 1), 5990);
  return { from_hz: from * MHZ, to_hz: Math.min(high + 5, from + WIDEST, 6000) * MHZ };
}

const acts = {
  watch: (n) => watchButton(n.frequency_hz, 'Watch', 'small'),
  listen: (n) => listenButton(n.frequency_hz, 'Listen', 'small'),
  show_map: () => link('#/map', 'Show the map', 'small', 'map'),
  open_record: (n) => link(`#/record/${n.observation_id}`, 'Open the record', 'small'),
  look_closer: (n) => mayScan() && scanning({ id: 'look-closer' }, 'Look closer', null, { tone: 'small', more: () => ({ range: closer(n) }) }),
};

export function refreshCard() {
  let [open, all, busy, problem] = [false, false, false, ''];
  const rows = new Map(); // By what they are about, so that a closer look in progress stays.

  const attempt = (act) => async () => {
    [busy, problem] = [true, ''];
    el.update();
    try { await act(); refresh().catch(() => {}); } catch (err) { problem = err.reason ? why(err.reason) : err.message; }
    busy = false;
    el.update();
  };
  const moved = async () => {
    if (await confirm('Look anew at this place?', 'The lists of channels and stations start empty, and fill up again within about 3 minutes. Records stay.', 'Yes, we are somewhere else', 'primary')) await attempt(() => begin(true))();
  };

  function row(n) {
    const key = `${n.state} ${n.title} ${n.observation_id}`;
    if (!rows.has(key)) {
      rows.set(key, h('li', { 'data-testid': 'news', 'data-state': n.state }, h('div', {}, h('strong', {}, n.title, ' ', badge(...states[n.state])), h('span', { class: 'soft small' }, n.why)),
        h('div', { class: 'look-row' }, n.actions.map((a) => acts[a]?.(n)))));
    }
    return rows.get(key);
  }

  // What a round does now, or why the last one could not look at everything.
  function progress(r) {
    if (!r) return '';
    const step = r.steps.find((s) => s.state === 'running');
    if (r.state === 'waiting') return `${r.done} of ${r.total} looks done. The radio is in use, and the rest follows when it is free.`;
    if (r.state === 'running') return `${step ? `Looking: ${step.title}. ` : ''}${r.done} of ${r.total} done${r.seconds_left ? `, about ${span(r.seconds_left * 1000)} left` : ''}.`;
    if (r.reason) return `The last refresh ended early. ${why(r.reason)}`;
    // What no radio can do is no news: the list of kinds says it.
    const not = r.steps.filter((s) => ['failed', 'skipped'].includes(s.state) && s.reason !== 'adapter_unavailable');
    const reasons = [...new Set(not.map((s) => s.reason))];
    return reasons.map((one) => `Not looked at: ${[...new Set(not.filter((s) => s.reason === one).map((s) => s.title))].join(', ')}. ${why(one)}`).join(' ');
  }

  const kind = (k) => {
    const words = [names[k.kind], h('b', {}, k.looked_at ? String(k.now) : '–')];
    const props = { 'data-kind': k.kind, title: `${k.title}: ${k.summary}` };
    const to = pages[k.kind] || (k.observation_id && `#/record/${k.observation_id}`);
    return to && k.looked_at ? h('a', { ...props, href: to }, words) : h('span', { ...props, class: 'faint' }, words);
  };

  // Next to the button: how old everything is, and when the station looks by itself.
  const age = (f) => h('span', {}, f.looked_at ? ticking(() => `Looked ${span(Math.max(0, now() - Date.parse(f.looked_at)))} ago`) : 'Not everything was looked at yet',
    f.every_seconds ? `, looks by itself ${every(f.every_seconds)}` : ', does not look by itself');

  const settings = (f) => h('details', { open, ontoggle: (event) => { open = event.target.open; } }, h('summary', {}, 'Each kind, and how often'),
    h('ul', { class: 'list close' }, f.kinds.map((k) => h('li', { 'data-kind': k.kind }, h('div', {}, h('strong', {}, k.title), h('span', { class: 'soft small' }, k.summary)),
      h('span', { class: 'dim small' }, k.looked_at ? ticking(() => `${span(Math.max(0, now() - Date.parse(k.looked_at)))} ago`) : 'Never here')))),
    mayManage() && h('div', { class: 'stack tight' }, h('p', { class: 'label' }, 'Look by itself, while the radio is free'),
      choice('How often the station looks by itself', choices.map(([value, label]) => ({ value, label })), f.every_seconds, (value) => attempt(() => often(Number(value)))()),
      mayScan() && h('div', { class: 'look-row' }, button('We are somewhere else now', moved, { tone: 'small', mark: 'map', disabled: busy }), h('span', { class: 'dim small' }, 'Forgets what arrived at the last place, and looks anew.'))));

  const el = region({ class: 'refresh' }, () => [fresh.now && { ...fresh.now, as_of: 0, summary: 0 }, busy, problem, mayScan(), mayManage(), under()], () => {
    const f = fresh.now;
    if (!f) return null;
    const keys = f.news.map((n) => `${n.state} ${n.title} ${n.observation_id}`);
    for (const key of rows.keys()) if (!keys.includes(key)) rows.delete(key);
    const words = progress(f.round);
    return card({ is: ['heard', 'Here now'], 'data-testid': 'refresh' },
      h('header', {}, h('div', { class: 'here' }, f.kinds.map(kind)), h('div', { class: 'look-row' }, mayScan() && (under() ? [f.round.by === 'station' && button('Refresh now', attempt(() => begin()), { tone: 'small', disabled: busy }), button('Stop looking', attempt(end), { mark: 'stop', tone: 'small', disabled: busy })]
          : button('Refresh', attempt(() => begin()), { mark: 'search', tone: 'primary', disabled: busy })))),
      under() && h('div', { class: 'progress', role: 'progressbar', 'aria-label': 'Looks done', 'aria-valuenow': f.round.done, 'aria-valuemin': 0, 'aria-valuemax': f.round.total, vars: { '--done': `${(100 * f.round.done) / f.round.total}%` } }, h('span', {})),
      words && h('p', { class: 'soft small', role: 'status', 'data-testid': 'round' }, words), problem && alarm(problem),
      f.news.length > 0 && h('ul', { class: 'list news' }, f.news.slice(0, FIRST).map(row)),
      f.news.length > FIRST && h('details', { open: all, ontoggle: (event) => { all = event.target.open; } }, h('summary', {}, `${f.news.length - FIRST} more`), h('ul', { class: 'list news' }, f.news.slice(FIRST).map(row))),
      h('div', { class: 'here-foot' }, !under() && h('p', { class: 'dim small' }, age(f), !f.news.length && ['. ', f.news_summary]), settings(f)));
  });
  const redraw = el.update;
  el.update = () => {
    renew();
    const chosen = el.querySelector('.choice')?.contains(document.activeElement);
    redraw();
    if (chosen && !el.contains(document.activeElement)) el.querySelector('.choice input:checked')?.focus(); // So that the arrow keys go on.
  };
  // start waits for the first answer, so that the page does not move when it comes.
  el.start = (asked = load()) => asked.then(redraw, () => {});
  return el;
}

// Changes the first page by hand: a small copy of it, in which each place says what it shows. Every change
// applies at once on every open first page, and "Previous view" takes it back.
import { h, icon, swap } from '../lib/dom.js';
import { get } from '../lib/api.js';
import { channel } from '../lib/bands.js';
import { extent, megahertz } from '../lib/format.js';
import { state } from '../lib/store.js';
import { ask, button, card, choice, select } from './fields.js';

const LAYOUTS = [['single', 'One', 1], ['side_by_side', 'Two side by side', 2], ['stacked', 'Two, one below', 2], ['main_left', 'A large one and two', 3], ['columns', 'Three alike', 3]];
const PANELS = [['spectrum_focus', 'Spectrum'], ['waterfall_slice', 'Waterfall'], ['live_tuner', 'Player'], ['geo_map', 'Map'], ['band_context', 'What changed'], ['situation_board', 'Situation board']];
const ADDED = ['situation_board', 'geo_map', 'waterfall_slice', 'spectrum_focus'];
const MOST = 3;
const shows = (layout) => LAYOUTS.find(([name]) => name === layout)[2];

// pointers leaves out what the station says about a panel, which it does not take back.
const pointers = ({ title, ready, missing, ...rest }) => rest;
const named = (hz) => `${megahertz(hz, 25_000).replace(/0$/, '')} MHz`;
// typed asks for a frequency in words, and calls show(hz).
const typed = (title, show) => ask(title, 'Frequency in MHz', 'Show it', async (text) => {
  const hz = Math.round(Number(text.replace(',', '.')) * 1e6);
  if (!(hz > 0)) throw new Error('Write a frequency in MHz, such as 98.5.');
  await show(hz);
});
const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);

// options of a panel are [pointers, words]. `heard` are the stations of the newest scans.
function options(name, heard) {
  const bands = state.profiles.filter((p) => p.spectrum_sweep);
  if (name === 'geo_map') return [[{}, 'Aircraft and ships'], [{ kind: 'aircraft' }, 'Aircraft'], [{ kind: 'ships' }, 'Ships']];
  if (name === 'live_tuner') return heard.map((hz) => [{ frequency_hz: hz }, named(hz)]);
  if (name === 'band_context') return [[{}, 'The newest scan'], ...heard.map((hz) => [{ frequency_hz: hz }, named(hz)])];
  if (name === 'situation_board') return [];
  return [[{}, 'The newest scan'], ...bands.map((p) => [{ from_hz: p.spectrum_sweep.start_hz, to_hz: p.spectrum_sweep.stop_hz }, `${p.title || p.id}, ${extent(p)}`])];
}

// editor changes view(), and apply(next) shows the result everywhere.
export function editor({ view, apply }) {
  const el = h('div', {});
  let heard = [];
  let open = false;
  const opener = button('Change this page', async () => {
    open = !open;
    opener.setAttribute('aria-expanded', String(open));
    if (open) {
      const { signals } = await get('/v1/signals', { limit: 40 }).catch(() => ({ signals: [] }));
      heard = [...new Set(signals.map((one) => channel(one.frequency_hz)).filter(Boolean))].slice(0, 12);
    }
    draw();
  }, { mark: 'recipes', 'aria-expanded': 'false' });

  const send = (panels, layout) => apply({ ...(layout && shows(layout) === panels.length && { layout }), panels });

  // added is what a new panel starts with: something that is not there yet.
  const added = (panels) => ({ panel: ADDED.find((one) => !panels.some((p) => p.panel === one)) });

  function lay(layout) {
    const panels = view().panels.map(pointers).slice(0, shows(layout));
    while (panels.length < shows(layout)) panels.push(added(panels));
    send(panels, layout);
  }

  function place(p, i, panels, layout) {
    const put = (next) => send(panels.map((one, at) => (at === i ? next : one)), layout);
    const now = pointers(p);
    const { panel: name, ...about } = now;
    const list = options(name, heard);
    if ((list.length || Object.keys(about).length) && !list.some(([one]) => same(one, about))) list.unshift([about, p.title || 'As it is']);
    const words = PANELS.find(([one]) => one === name)[1];
    const other = 'another';
    const pick = (value) => {
      if (value !== other) return put({ panel: name, ...list[Number(value)][0] });
      return typed('Another frequency', (hz) => put({ panel: name, frequency_hz: hz }));
    };
    const kind = (next) => {
      const [first] = options(next, heard);
      if (next === 'live_tuner' && !first) return typed('Which station?', (hz) => put({ panel: next, frequency_hz: hz }));
      return put({ panel: next, ...(first?.[0] || {}) });
    };
    const swapWith = (j) => { const next = [...panels]; [next[i], next[j]] = [next[j], next[i]]; send(next, layout); };
    return h('div', { class: 'place', 'data-testid': 'place-of', role: 'group', 'aria-label': `Place ${i + 1}: ${words}` },
      select(`Place ${i + 1}`, PANELS, name, kind),
      list.length > 0 && select('Shows', [...list.map(([, text], at) => [String(at), text]), ...(name === 'geo_map' ? [] : [[other, 'Another frequency']])], String(list.findIndex(([one]) => same(one, about))), pick),
      h('div', { class: 'actions' }, i > 0 && button('Earlier', () => swapWith(i - 1), { tone: 'small', 'aria-label': `Move ${words} to place ${i}` }), i < panels.length - 1 && button('Later', () => swapWith(i + 1), { tone: 'small', 'aria-label': `Move ${words} to place ${i + 2}` }),
        panels.length > 1 && button('Remove', () => send(panels.filter((_, at) => at !== i)), { tone: 'small quiet-danger', 'aria-label': `Remove ${words}` })));
  }

  let drawn = '';
  // draw leaves it alone unless the view changed, so that a list that someone opened stays open. The focus stays, too.
  function draw() {
    const v = open && view();
    const next = v ? JSON.stringify([v, heard]) : '';
    if (next === drawn) return;
    drawn = next;
    const inside = () => [...el.querySelectorAll('button, select, input')];
    const at = inside().indexOf(document.activeElement);
    if (!v) return void swap(el);
    const panels = v.panels.map(pointers);
    swap(el, card({ is: ['act', 'Choose'], class: 'editor', 'data-testid': 'editor' }, h('header', {}, h('h2', {}, 'Change this page'), button('Done', () => opener.click(), { tone: 'small primary' })),
      choice('Layout', LAYOUTS.map(([value, label]) => ({ value, label })), v.layout, lay, { class: 'choice wrap' }),
      h('div', { class: 'panels-box' }, h('div', { class: 'panels places', 'data-layout': v.layout }, v.panels.map((p, i) => place(p, i, panels, v.layout)))),
      h('div', { class: 'actions' }, panels.length < MOST && button('Add a panel', () => send([...panels, added(panels)]), { tone: 'small', mark: 'plus' }),
        h('p', { class: 'dim small' }, icon('info'), ' Every change shows at once on each open first page. “Reset view” brings the usual one back.'))));
    if (at >= 0) inside()[Math.min(at, inside().length - 1)].focus();
  }
  return { el, opener, update: draw };
}

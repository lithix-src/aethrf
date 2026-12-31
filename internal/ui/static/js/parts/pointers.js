// What a panel of the first page can point to, in words: the list of kinds that someone adds one from, and the
// menu of a panel that is there, which does with buttons what dragging does.
import { h, swap } from '../lib/dom.js';
import { get } from '../lib/api.js';
import { channel } from '../lib/bands.js';
import { extent, megahertz } from '../lib/format.js';
import { state } from '../lib/store.js';
import { whatIs } from './anychannel.js';
import { ask, button, card, select } from './fields.js';

const KINDS = [
  ['spectrum_focus', 'Spectrum', 'How strong everything is in a band'], ['waterfall_slice', 'Waterfall', 'The same over time'],
  ['live_tuner', 'Player', 'Listen or watch when you press it'], ['geo_map', 'Map', 'Aircraft and ships nearby'],
  ['band_context', 'What changed', 'And what lives in the band'], ['situation_board', 'Situation board', 'How things are, at a glance'],
];
export const nameOf = (panel) => KINDS.find(([name]) => name === panel)[1];

const named = (hz) => `${megahertz(hz, 25_000).replace(/0$/, '')} MHz`;
const about = ({ title, ready, missing, width, height, panel, ...rest }) => JSON.stringify(rest);

// typed asks for a frequency in words, and answers in hertz, or nothing if someone
// thinks better of it.
const typed = (title, player) => new Promise((done) => {
  ask(title, player ? 'Frequency in MHz, or television channel' : 'Frequency in MHz', 'Show it', async (text) => {
    if (player) { done((await whatIs(text)).frequency_hz); return; }
    const hz = Math.round(Number(text.replace(',', '.')) * 1e6);
    if (!(hz > 0)) throw new Error('Write a frequency in MHz, such as 98.5.');
    done(hz);
  });
  document.querySelector('dialog[open]').addEventListener('close', () => setTimeout(done, 0), { once: true });
});

// The stations of the newest scans, as they were when someone last asked.
let heard = [];
async function listen() {
  const { signals } = await get('/v1/signals', { limit: 40 }).catch(() => ({ signals: [] }));
  heard = [...new Set(signals.map((one) => channel(one.frequency_hz)).filter((hz) => hz > 0))].slice(0, 12);
}

// options of a panel are [pointers, words].
function options(name) {
  const bands = state.profiles.filter((p) => p.spectrum_sweep);
  const everything = [{}, 'The newest scan'];
  if (name === 'geo_map') return [[{}, 'Aircraft and ships'], [{ kind: 'aircraft' }, 'Aircraft'], [{ kind: 'ships' }, 'Ships']];
  if (name === 'live_tuner') return heard.map((hz) => [{ frequency_hz: hz }, named(hz)]);
  if (name === 'situation_board') return [];
  return [everything, ...bands.map((p) => [{ from_hz: p.spectrum_sweep.start_hz, to_hz: p.spectrum_sweep.stop_hz }, `${p.title || p.id}, ${extent(p)}`]),
    ...(name === 'band_context' ? heard.map((hz) => [{ frequency_hz: hz }, named(hz)]) : [])];
}

// first is what a new panel points to: a station that was heard, or else one that someone names.
async function first(name) {
  if (name !== 'live_tuner') return { panel: name };
  const hz = heard[0] || await typed('Which station?', true);
  return hz && { panel: name, frequency_hz: hz };
}

// palette is the list of what can be added. Each entry can be dragged to its place, or pressed.
export function palette(board) {
  let on = false;
  const el = h('div', { class: 'palette-box', hidden: true });
  const opener = button('Add a panel', () => toggle(), { mark: 'plus', tone: 'small', 'aria-expanded': 'false' });
  const add = async (name) => { const p = !board.full() && await first(name); if (p) await board.add(p); draw(); };
  function draw() {
    const full = board.full();
    if (!on) return void swap(el);
    const had = document.activeElement?.dataset?.adds;
    swap(el, card({ is: ['act', 'Choose'], class: 'palette', 'data-testid': 'palette', 'aria-label': 'Add a panel' },
      h('header', {}, h('p', {}, full ? 'Eight panels are the most. Remove one first.' : 'Drag one to its place, or press it to add it at the end.'), button('Done', () => toggle(), { tone: 'small primary' })),
      h('div', { class: 'kinds' }, KINDS.map(([name, words, more]) => h('button', {
        type: 'button', class: 'kind', 'data-adds': name, 'aria-label': `Add ${words}`, title: more, disabled: full, onclick: () => add(name),
        onpointerdown: (e) => board.take(e, name, () => first(name)),
      }, h('strong', {}, words), h('span', {}, more))))));
    if (had) el.querySelector(`[data-adds="${had}"]`)?.focus();
  }
  function toggle() {
    on = !on;
    el.hidden = !on;
    opener.setAttribute('aria-expanded', String(on));
    draw();
    if (on) listen(); else opener.focus();
  }
  return { el, opener, update: () => { if (on && board.full() !== Boolean(el.querySelector('.kind:disabled'))) draw(); } };
}

// optionsMenu belongs to one panel at a time. `does` are the steps of the board.
export function optionsMenu(does) {
  let tile = null;
  let drawn = '';
  const el = h('div', { class: 'tile-menu', role: 'dialog', 'data-testid': 'tile-menu', onkeydown: (e) => { if (e.key === 'Escape') { e.stopPropagation(); shut(true); } } });
  const outside = (e) => { if (!el.contains(e.target) && !tile?.grip.contains(e.target)) shut(); };

  function shut(back = false) {
    if (!tile) return;
    const { grip } = tile;
    tile = null;
    drawn = '';
    el.remove();
    document.removeEventListener('pointerdown', outside, true);
    if (back) grip.focus();
  }

  function shows() {
    const name = tile.p.panel;
    const list = options(name);
    const now = about(tile.p);
    let at = list.findIndex(([one]) => JSON.stringify(one) === now);
    if (!list.length && now === '{}') return null;
    if (at < 0) { list.unshift([null, tile.p.title || 'As it is']); at = 0; }
    const other = name !== 'geo_map' && ['other', 'Another frequency'];
    return select('Shows', [...list.map(([, text], i) => [String(i), text]), ...(other ? [other] : [])], String(at), async (value) => {
      const mine = tile;
      shut(true);
      const p = value === 'other' ? { frequency_hz: await typed('Another frequency', name === 'live_tuner') } : list[Number(value)][0];
      if (p && (value !== 'other' || p.frequency_hz)) does.point(mine, { panel: name, ...p });
    });
  }

  // another turns the panel into one of another kind, at its place and in its size.
  const another = () => select('Panel', KINDS.map(([name, text]) => [name, text]), tile.p.panel, async (name) => {
    const mine = tile;
    shut(true);
    if (name === 'live_tuner' && !heard.length) await listen();
    const p = await first(name);
    if (p) does.point(mine, p);
  });

  function draw() {
    const [place, count] = [does.place(tile), does.count()];
    const next = JSON.stringify([about(tile.p), place, count, heard]);
    if (next === drawn) return;
    drawn = next;
    const had = document.activeElement?.closest('.tile-menu') && document.activeElement.textContent;
    const step = (text, work, props) => button(text, work, { tone: 'small', ...props });
    swap(el, another(), shows(), h('div', { class: 'actions' }, h('span', { class: 'label' }, 'Move'), step('Earlier', () => does.shift(tile, -1), { disabled: place === 0 }), step('Later', () => does.shift(tile, 1), { disabled: place === count - 1 })),
      !does.single() && h('div', { class: 'actions' }, h('span', { class: 'label' }, 'Size'), step('Narrower', () => does.grow(tile, [-1, 0])), step('Wider', () => does.grow(tile, [1, 0])), step('Shorter', () => does.grow(tile, [0, -1])), step('Taller', () => does.grow(tile, [0, 1]))),
      count > 1 && h('div', { class: 'actions' }, button('Remove this panel', () => { const mine = tile; shut(); does.remove(mine); }, { tone: 'small quiet-danger' })),
      h('p', { class: 'dim small keys' }, 'Or drag this panel by its Edit button, and pull its edges. Keys on that button: arrows move it, Shift and an arrow change its size, Delete removes it.'));
    if (had) [...el.querySelectorAll('button')].find((b) => b.textContent === had && !b.disabled)?.focus();
  }

  return {
    on: (one) => tile === one,
    close: shut,
    update: () => { if (tile) draw(); },
    async toggle(one) {
      if (tile === one) return shut(true);
      shut();
      tile = one;
      el.setAttribute('aria-label', `Change ${nameOf(one.p.panel)}`);
      draw();
      one.el.append(el);
      document.addEventListener('pointerdown', outside, true);
      el.querySelector('select, button:not(:disabled)')?.focus({ preventScroll: true });
      el.scrollIntoView({ block: 'nearest' });
      await listen();
      if (tile !== one) return undefined;
      const had = el.querySelector('select:focus');
      draw();
      if (had) el.querySelector('select')?.focus({ preventScroll: true });
      return undefined;
    },
  };
}

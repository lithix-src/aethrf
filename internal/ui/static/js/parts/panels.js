// The panels of an arranged view. The station names a panel and points to what it is about, and
// everything that is drawn comes from the station's records here. None of them uses the receiver,
// except the button to listen or to watch.
import { h, region, swap } from '../lib/dom.js';
import { get } from '../lib/api.js';
import { channel, tvChannel } from '../lib/bands.js';
import { change, clock, db, hertz, megahertz, plural, span, when, zone } from '../lib/format.js';
import { gap } from '../lib/faults.js';
import { watch } from '../lib/live.js';
import { comparable, levelAt, notable, sameRange, snap, spectraOf, spectrumOf, stopHz, usual } from '../lib/spectra.js';
import { now, profile, state } from '../lib/store.js';
import { about as bandAbout, place } from './band.js';
import { list as changeList, changesOf } from './changes.js';
import { drawers, onScreen, onTheAir } from './drawers.js';
import { badge, card, facts, link, note } from './fields.js';
import { blockedListening, listenNote, listenTo, starting } from './golive.js';
import { blockedWatching, watchNote, watchTelevision } from './screen.js';
import { spectrumChart } from './spectrum.js';
import { blind, parse } from './timeline.js';
import { legend, waterfall } from './waterfall.js';

const HOUR = 3600_000;
const ROWS = 48;
const small = (...text) => h('p', { class: 'dim small' }, text);
// What each panel is about, as the first page groups its blocks.
const blocks = { spectrum_focus: 'measured', waterfall_slice: 'measured', live_tuner: ['heard', 'On the air'], geo_map: ['heard', 'Nearby'], band_context: 'know', situation_board: ['station', 'How things are'] };
const toRecord = (id) => link(`#/record/${id}`, 'Open the record', 'small', 'records');
const middle = (p) => p.frequency_hz || (p.from_hz ? Math.round((p.from_hz + p.to_hz) / 2) : undefined);

// chosen asks the station which record a panel is about. It decides for the panels as for every visual.
const chosen = async (p, visual) => (await get('/v1/visuals', { visual, observation_id: p.observation_id, frequency_hz: p.observation_id ? undefined : middle(p) })).visuals[0];

// cut keeps the bins between two frequencies. Nothing is made up at the ends.
function cut(sp, p) {
  if (!p.from_hz) return sp;
  const from = Math.max(0, Math.floor((p.from_hz - sp.startHz) / sp.binHz));
  const to = Math.min(sp.levels.length, Math.ceil((p.to_hz - sp.startHz) / sp.binHz));
  return from >= to ? null : { ...sp, startHz: sp.startHz + from * sp.binHz, levels: sp.levels.slice(from, to) };
}

async function spectrum(p) {
  const found = await chosen(p, 'spectrum');
  if (!found?.ready) return [note('Nothing to see yet', found?.missing || 'Nothing was recorded yet.')];
  const o = await get(`/v1/observations/${found.observation_id}`);
  const whole = await spectrumOf(o);
  const own = whole && cut(whole, p);
  if (!own) return [small('The station no longer keeps these levels.')];
  const base = p.baseline_id && await get(`/v1/observations/${p.baseline_id}`);
  const before = base ? await spectrumOf(base) : null;
  const all = base ? [] : (await spectraOf(o.profile.id, { radio: o.receiver_id, to: Date.parse(o.started_at) })).filter((sp) => comparable(sp, { ...whole, gains: o.applied_gains }));
  const typical = base ? null : usual(all);
  const behind = base ? before && cut(before, p) : typical && cut({ ...whole, levels: typical }, p);
  const alike = behind && behind.startHz === own.startHz && behind.binHz === own.binHz && behind.levels.length === own.levels.length;
  const at = p.frequency_hz ? snap(own, p.frequency_hz) : notable(own, alike ? behind.levels : null);
  const was = at && behind ? levelAt(behind, at.hz) : NaN;
  const named = base ? 'Baseline' : 'Usual level';
  const chart = spectrumChart(() => ({ spectrum: own, picked: at, lines: [behind && { levels: behind.levels, kind: 'usual', spectrum: behind }, { levels: own.levels, kind: 'latest' }].filter(Boolean) }), null, () => `Spectrum of ${when(o.started_at, true)}`);
  return [h('div', { class: 'under-chart label' }, h('span', {}, 'Relative power · ', h('span', { class: 'exact' }, 'dB')), h('span', {}, `${when(o.started_at, true)} ${zone()}`)), chart,
    at && facts([[`${megahertz(at.hz, own.binHz)} MHz`, db(at.db)], [named, Number.isNaN(was) ? 'Not known yet' : db(was)], !Number.isNaN(was) && ['Difference', change(at.db - was)]]),
    h('div', { class: 'actions' }, toRecord(o.id), base && h('a', { class: 'button small', href: `#/record/${base.id}` }, `Baseline of ${when(base.started_at, true)}`))];
}

const words = (g) => `${gap(g)}, ${when(g.from)} to ${clock(g.to)} (${span(g.to - g.from)})`;

async function falling(p) {
  const found = await chosen(p, 'waterfall');
  if (!found?.ready) return [note('Nothing to see yet', found?.missing || 'Nothing was recorded yet.')];
  const o = p.observation_id && await get(`/v1/observations/${p.observation_id}`);
  const to = o ? Date.parse(o.started_at) + 1 : p.to ? Date.parse(p.to) : Math.floor(now());
  const from = p.from ? Date.parse(p.from) : to - (p.hours || 24) * HOUR;
  const spectra = await spectraOf(found.profile_id, { from, to });
  const latest = spectra.at(-1);
  const segments = parse(await get('/v1/coverage', { from: new Date(from).toISOString(), to: new Date(Math.min(to, now())).toISOString() })).segments;
  const gaps = segments.filter((g) => blind.includes(g.state) && g.to - g.from > 60_000);
  const named = gaps.length ? h('details', { open: gaps.length <= 3, 'data-testid': 'gaps' }, h('summary', {}, plural(gaps.length, 'gap')), h('ul', { class: 'list small' }, gaps.slice(-20).reverse().map((g) => h('li', {}, words(g))))) : small('No gap in this time.');
  if (!latest) return [note('No scan in this time', `Nothing was scanned here between ${when(from)} and ${when(to)}.`), named];
  const rows = spectra.filter((sp) => sameRange(sp, latest)).slice(-ROWS).map((sp) => cut(sp, p)).filter(Boolean);
  if (!rows.length) return [note('No scan covers this', 'The scans of this time end before these frequencies.'), named];
  return [h('div', { class: 'under-chart' }, h('span', { class: 'dim small' }, `${plural(rows.length, 'scan')} since ${when(rows[0].from)}, newest at the top`), legend()),
    waterfall(() => ({ spectra: rows, gaps, picked: p.frequency_hz ? { hz: p.frequency_hz } : null })), named];
}

// A tuner is a player for one broadcast. Pressing its button starts the receiver, and nothing else does.
function tuner(p, info) {
  const at = channel(p.frequency_hz);
  const look = { frequency_hz: p.frequency_hz };
  const [visual, on, start] = at > 0
    ? ['sound', () => onTheAir(look), () => [starting('Listen live', blockedListening, () => listenTo(at, { stay: true }), { tone: 'primary', mark: 'sound' }), listenNote()]]
    : ['video', () => onScreen(look), () => [starting('Watch live', blockedWatching, () => watchTelevision(p.frequency_hz, 0, { stay: true }), { tone: 'primary', mark: 'screen' }), watchNote()]];
  const el = h('div', { class: 'stack' });
  let drawn = null;
  let was = null;
  let turn = 0;
  async function draw() {
    const mine = ++turn;
    was = Boolean(on());
    const next = was ? await drawers[visual]({ ...look, ready: true }, {}) : null;
    if (mine !== turn) { next?.close?.(); return; }
    drawn?.close?.();
    drawn = next;
    swap(el, next ? next.parts : [h('p', { class: 'big' }, at > 0 ? megahertz(at, 2.5e4).replace(/0$/, '') : `Channel ${tvChannel(p.frequency_hz).number}`, at > 0 && h('small', {}, ' MHz')),
      place(p.frequency_hz), info().ready ? start() : note('Not possible now', info().missing), small('Uses the receiver until you stop.')]);
  }
  const off = watch((what) => { if (what === 'state' && Boolean(on()) !== was) draw(); });
  return { el, draw, close() { turn++; off(); drawn?.close?.(); } };
}

async function geo(p, kept) {
  const found = await get('/v1/visuals', { visual: 'map', observation_id: p.observation_id, kind: p.kind, hours: p.observation_id ? undefined : p.hours });
  const look = found.visuals[0];
  return drawers.map({ ...look, fixed: Boolean(p.observation_id) }, kept);
}

async function context(p) {
  const found = await chosen(p, 'spectrum').catch(() => null);
  const id = p.observation_id || found?.observation_id;
  const o = id && await get(`/v1/observations/${id}`);
  const changes = o?.profile.spectrum_sweep && await changesOf(o.id).catch(() => null);
  const near = p.frequency_hz && changes?.changes.filter((c) => c.subject !== 'signal' || Math.abs(c.frequency_hz - p.frequency_hz) <= 200_000);
  const sweep = o?.profile.spectrum_sweep;
  return [h('div', { class: 'stack', 'data-testid': 'changes' }, h('h3', {}, 'What changed'), !changes ? small('Nothing here was scanned yet, or its levels are gone.')
    : near ? near.length ? changeList({ ...changes, changes: near, summary: `Near ${hertz(p.frequency_hz)}, in the scan of ${when(o.started_at)}:` }, profile(o.profile.id) || o.profile) : h('p', {}, `Nothing changed near ${hertz(p.frequency_hz)} in the scan of ${when(o.started_at)}, as far as the station can tell. ${changes.state === 'compared' ? '' : changes.summary}`)
      : changeList(changes, profile(o.profile.id) || o.profile)),
  h('h3', {}, 'What lives here'), p.frequency_hz ? place(p.frequency_hz) : p.from_hz ? bandAbout(p.from_hz, p.to_hz) : sweep ? bandAbout(sweep.start_hz, sweep.stop_hz) : small('This record is of no scan.'), o && h('div', { class: 'actions' }, toRecord(o.id))];
}

const TONES = { good: ['good', 'Good'], attention: ['warn', 'Look here'], unknown: ['', 'Not known'] };

async function situation() {
  const s = await get('/v1/situation');
  return [h('ul', { class: 'list situation' }, s.items.map((one) => h('li', { 'data-topic': one.topic, 'data-state': one.state }, h('div', {}, h('strong', {}, one.title), h('span', { class: 'soft small' }, one.detail),
    one.observation_id && h('a', { class: 'small', href: `#/record/${one.observation_id}` }, 'Open the record')), badge(...TONES[one.state])))), small(`As of ${clock(s.as_of, true)}. Nobody looked is “not known”, and never “good”.`)];
}

const makers = { spectrum_focus: spectrum, waterfall_slice: falling, geo_map: geo, band_context: context, situation_board: situation };

// panel draws one, as the station described it. Its update gets the newest description. What depends on
// records is drawn again only when there is a new one, and the situation every ten seconds.
export function panel(p, testid = 'panel') {
  let info = p;
  const body = h('div', { class: 'stack' });
  const tags = region({ class: 'tags actions' }, () => [info.ready, state.station.mode], () => [state.station.mode === 'simulation' && badge('simulated', 'Simulated'), !info.ready && badge('warn', 'Nothing yet')]);
  const el = card({ is: blocks[p.panel], class: 'panel', 'data-testid': testid, 'data-panel': p.panel, 'aria-label': p.title }, h('header', {}, h('h2', {}, p.title.charAt(0).toUpperCase() + p.title.slice(1)), tags), body);
  let closed = false;
  let drawn = null;
  let turn = 0;
  let seen = state.latest?.id;
  let at = Date.now();
  let touched = 0;
  const kept = {}; // What someone picked in it. It stays when it is drawn again.
  body.addEventListener('focusin', () => { touched = Date.now(); });
  const player = p.panel === 'live_tuner' && tuner(p, () => info);
  if (player) swap(body, player.el);

  async function draw() {
    const mine = ++turn;
    at = Date.now();
    let next;
    try {
      if (player) { await player.draw(); return; }
      next = !info.ready && p.panel !== 'band_context' ? [h('div', { 'data-testid': 'missing' }, note('Nothing to see yet', info.missing))] : await makers[p.panel](p, kept);
    } catch (err) { next = [note('This panel cannot be drawn', err.message, 'warn', 'warn')]; }
    if (closed || mine !== turn) { next.close?.(); return; }
    drawn?.close?.();
    drawn = next;
    swap(body, next.parts || next);
  }
  draw();
  return {
    el,
    update(described) {
      const changed = described && described.ready !== info.ready;
      if (described) info = described;
      tags.update();
      const news = !player && !p.observation_id && seen !== state.latest?.id;
      if (state.silentSince || (body.contains(document.activeElement) && Date.now() - touched < 30_000)) return;
      if (!changed && !news && !(p.panel === 'situation_board' && Date.now() - at > 10_000)) return;
      seen = state.latest?.id;
      draw();
    },
    close() { closed = true; player?.close?.(); drawn?.close?.(); },
  };
}

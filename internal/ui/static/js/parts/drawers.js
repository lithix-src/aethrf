// What draws each visual that an agent can choose: see parts/visual.js. Each gets the
// station's description of the visual, reads records, and returns { parts, update, close }.
// None of them uses the receiver, except the button to listen, which says so.
import { h, swap } from '../lib/dom.js';
import { get } from '../lib/api.js';
import { channel, bandAt, picturesAt, tvChannel } from '../lib/bands.js';
import { outages } from '../lib/change.js';
import { db, megahertz, plural, when, zone } from '../lib/format.js';
import { going, hearing, live, picturing, watch, watching } from '../lib/live.js';
import { located, ofRecord, recent, withLive } from '../lib/positions.js';
import { levelAt, sameRange, snap, spectraOf, spectrumOf, stopHz } from '../lib/spectra.js';
import { load as loadUs } from '../lib/us.js';
import { now, title } from '../lib/store.js';
import { activity, scansOf, summary } from './activity.js';
import { link } from './fields.js';
import { listenButton, listenNote } from './golive.js';
import { livePlayer } from './liveplayer.js';
import { heardWhen } from './heardwhen.js';
import { mapKey, markers, ours, sender } from './markers.js';
import { messages } from './messages.js';
import { gallery, livePictures, lookButton } from './pictures.js';
import { player } from './player.js';
import { liveScreen, videoPlayer, watchButton, watchNote } from './screen.js';
import { spectrumChart } from './spectrum.js';
import { blind, parse } from './timeline.js';
import { trend } from './trend.js';
import { legend, waterfall } from './waterfall.js';
import { worldMap } from './worldmap.js';

const hour = 3600_000;
const ROWS = 48;
const MOST = 2100; // A week at the usual 5 minutes.
const MHZ = (hz, bin) => `${megahertz(hz, bin)} MHz`;
const iso = (t) => new Date(t).toISOString();
const small = (...text) => h('p', { class: 'dim small' }, text);

// chosen is the line below a chart that says what someone picked in it.
const picking = () => h('div', { class: 'actions picked', 'data-testid': 'picked', role: 'status' });
const toRecord = (id) => link(`#/record/${id}`, 'Open the record', 'small', 'records');

const covered = async (from, to) => outages(parse(await get('/v1/coverage', { from: iso(from), to: iso(to) })).segments, blind);

// window is the time that a visual over time covers. With a record it ends there.
function windowOf(look) {
  const to = look.fixed && look.newest_at ? Date.parse(look.newest_at) + 1 : Math.floor(now());
  return { from: to - look.hours * hour, to };
}

async function spectrum(look, kept) {
  const o = await get(`/v1/observations/${look.observation_id}`);
  const own = await spectrumOf(o);
  if (!own) return { parts: [small('The levels were just removed by retention.')] };
  // A live session of this page that covers the same is newer than any record.
  const inside = (sp) => sp && (look.frequency_hz ? look.frequency_hz >= sp.startHz && look.frequency_hz <= stopHz(sp) : sp.startHz === own.startHz);
  const onAir = () => !look.fixed && going() && inside(live.frame);
  const current = () => (onAir() ? live.frame : own);
  let hz = kept.hz || look.frequency_hz;
  const at = () => hz && snap(current(), hz);
  const line = picking();
  const time = h('div', { class: 'under-chart label' });
  const chart = spectrumChart(() => ({ spectrum: current(), picked: at(), lines: [{ levels: current().levels, kind: 'latest' }], range: onAir() ? live.range : null }), (p) => { if (!Number.isNaN(p.db)) { hz = kept.hz = p.hz; draw(); } }, () => `Spectrum of ${title(o.profile.id)}`);
  function draw() {
    const p = at();
    const { binHz } = own;
    swap(time, h('span', {}, 'Relative power · ', h('span', { class: 'exact' }, 'dB')), h('span', {}, onAir() ? 'Now' : `${when(o.started_at, true)} ${zone()}`));
    swap(line, p && [h('strong', { class: 'mono' }, `${MHZ(p.hz, binHz)} at ${db(p.db)}`), h('span', { class: 'soft' }, bandAt(p.hz).title), link(`#/look?frequency_hz=${Math.round(p.hz)}&visual=level`, 'Follow it over time', 'small', 'history'),
      channel(p.hz) > 0 && listenButton(channel(p.hz), undefined, 'small'), tvChannel(p.hz) && watchButton(p.hz, undefined, 'small')], toRecord(o.id));
    chart.redraw();
  }
  draw();
  let was = Boolean(onAir());
  const off = watch((what) => {
    if (what === 'frame' && onAir() && was) chart.redraw();
    else if (Boolean(onAir()) !== was) { was = !was; draw(); }
  });
  return { parts: [time, chart, h('div', { class: 'under-chart dim small' }, h('span', {}, title(o.profile.id)), h('span', {}, 'Frequency (MHz)')), line, channel(look.frequency_hz || 0) > 0 && listenNote()], close: off };
}

async function falling(look, kept) {
  const o = look.fixed && await get(`/v1/observations/${look.observation_id}`);
  const spectra = await spectraOf(look.profile_id, { to: o ? Date.parse(o.started_at) + 1 : undefined });
  if (o && spectra.at(-1)?.id !== o.id) { // A live view is not among them.
    const own = await spectrumOf(o);
    if (own) spectra.push({ ...own, from: Date.parse(o.started_at), to: Date.parse(o.ended_at), gains: o.applied_gains, source: o.config_source });
  }
  const latest = o ? spectra.at(-1) : spectra.findLast((sp) => !look.frequency_hz || (look.frequency_hz >= sp.startHz && look.frequency_hz <= stopHz(sp)));
  if (!latest) return { parts: [small('No scan of this recipe is stored any more.')] };
  const rows = spectra.filter((sp) => sameRange(sp, latest)).slice(-ROWS);
  const gaps = (await covered(rows[0].from, Math.max(rows[0].from + 1000, latest.to))).filter((g) => g.to - g.from > 60_000);
  const line = picking();
  const data = () => ({ spectra: rows, gaps, row: kept.row, picked: kept.hz || look.frequency_hz ? { hz: kept.hz || look.frequency_hz } : null });
  const map = waterfall(data, (sp, hz) => { kept.row = sp.id; kept.hz = snap(sp, hz).hz; draw(); });
  function draw() {
    const sp = rows.find((r) => r.id === kept.row);
    swap(line, sp && kept.hz ? [h('strong', { class: 'mono' }, `${MHZ(kept.hz, sp.binHz)} at ${db(levelAt(sp, kept.hz))}`), h('span', { class: 'soft' }, when(sp.from, true)), toRecord(sp.id)] : h('span', { class: 'soft small' }, 'Click a place to see when it was and how strong.'));
    map.redraw();
  }
  draw();
  return { parts: [h('div', { class: 'under-chart' }, h('span', { class: 'dim small' }, `${plural(rows.length, 'scan')} with ${title(look.profile_id)}, ${MHZ(latest.startHz)} to ${MHZ(stopHz(latest))}`), legend()), map, line] };
}

async function level(look) {
  const { from, to } = windowOf(look);
  const found = await get(`/v1/frequencies/${look.frequency_hz}/levels`, { from: iso(from), to: iso(to), profile_id: look.profile_id, points: 200 });
  const points = found.points.map((p) => ({ t: Date.parse(p.from), db: p.middle_db }));
  const steps = points.slice(1).map((p, i) => p.t - points[i].t).sort((a, b) => a - b);
  const cadence = steps[Math.floor(steps.length / 2)] || hour;
  const chart = trend(() => ({ from, to, points, gaps: outages(found.gaps.map((g) => ({ ...g, from: Date.parse(g.from), to: Date.parse(g.to) })), blind), cadence, typical: found.usual_low_db !== undefined && [found.usual_low_db, found.usual_high_db] }));
  return { parts: [h('p', { 'data-testid': 'in-words' }, found.summary), chart,
    found.jumps.length > 0 && h('div', { class: 'signals' }, found.jumps.slice(-6).map((j) => h('a', { class: 'button small', href: `#/record/${j.observation_id}` }, `${when(j.at)}: ${db(j.from_db)} to ${db(j.to_db)}`))),
    found.scans_left_out > 0 && small(`${plural(found.scans_left_out, 'scan')} made with other settings left out, because their levels cannot be compared.`)] };
}

async function onAndOff(look, kept) {
  const { from, to } = windowOf(look);
  const [spectra, gaps] = await Promise.all([spectraOf(look.profile_id, { from, to, most: MOST }), covered(from, to)]);
  const scans = scansOf(spectra, look.frequency_hz);
  const line = picking();
  const chart = activity(() => ({ from, to, scans, gaps, chosen: kept.row }), (scan) => { kept.row = scan.id; draw(); });
  function draw() {
    const one = scans.find((x) => x.id === kept.row);
    swap(line, one ? [h('strong', {}, one.on ? 'On' : 'Off'), h('span', { class: 'soft' }, `${when(one.t, true)}, ${db(one.above)} above the noise`), toRecord(one.id)] : h('span', { class: 'soft small' }, 'Click a strip to see its scan.'));
    chart.redraw();
  }
  draw();
  return { parts: [h('p', { 'data-testid': 'in-words' }, h('strong', {}, `${summary(scans)}.`)), chart, line, small('On means at least 8 dB above the noise of that scan. Hatched: nobody could look. Between two strips nobody looked either.')] };
}

async function heard(look) {
  const o = await get(`/v1/observations/${look.observation_id}`);
  const list = (await get(`/v1/observations/${o.id}/${look.kind}`))[look.kind];
  return { parts: [h('div', { class: 'under-chart' }, h('span', { class: 'soft small' }, `Read ${when(o.started_at, true)} to ${when(o.ended_at, true)} ${zone()}`), toRecord(o.id)), heardWhen(look.kind, list, Date.parse(o.started_at), Date.parse(o.ended_at)), h('div', { class: 'stack' }, messages(look.kind, list))] };
}

// onTheAir says that this page is listening to it now.
export const onTheAir = (look) => !look.fixed && going() && hearing() && Boolean(look.frequency_hz) && live.status?.frequency_hz === channel(look.frequency_hz);

async function sound(look) {
  if (onTheAir(look)) {
    const el = livePlayer();
    return { parts: [el], close: watch((what) => { if (what === 'state') el.update(); }) };
  }
  const o = await get(`/v1/observations/${look.observation_id}`);
  return { parts: [(o.recordings || []).filter((r) => r.state === 'available').map((r) => player(r, o)), h('div', { class: 'actions' }, look.frequency_hz && listenButton(look.frequency_hz, 'Listen live', ''), toRecord(o.id)), listenNote()], close: () => player.release() };
}

// onScreen says that this page is watching it now.
export const onScreen = (look) => !look.fixed && going() && watching() && Boolean(look.frequency_hz) && live.status?.television?.frequency_hz === tvChannel(look.frequency_hz)?.middle;

async function video(look) {
  if (onScreen(look)) {
    const el = liveScreen();
    return { parts: [el], close: watch((what) => { if (what === 'state') el.update(); }) };
  }
  const o = await get(`/v1/observations/${look.observation_id}`);
  return { parts: [o.videos.filter((v) => v.state === 'available').map((v) => videoPlayer(v, o)), h('div', { class: 'actions' }, look.frequency_hz && watchButton(look.frequency_hz, 'Watch live', ''), toRecord(o.id)), watchNote()], close: () => player.release() };
}

// onPictures says that this page is looking for them now.
export const onPictures = (look) => !look.fixed && going() && picturing() && (!look.frequency_hz || live.status?.frequency_hz === picturesAt(look.frequency_hz));

async function pictures(look) {
  if (onPictures(look)) {
    const el = livePictures();
    return { parts: [el], close: watch((what) => { if (what === 'state') el.update(); }) };
  }
  const o = await get(`/v1/observations/${look.observation_id}`);
  return { parts: [gallery(o.pictures), h('div', { class: 'actions' }, look.frequency_hz && lookButton(look.frequency_hz, 'Look for new ones', ''), toRecord(o.id))] };
}

async function map(look, kept) {
  const kind = look.kind || '';
  const wanted = kind ? [kind] : located;
  const since = now() - (look.hours || 0) * hour;
  const found = look.fixed ? await ofRecord(look.observation_id) : await recent(look.hours, kind, now());
  await loadUs(); // With the login of whoever looks, so that it never comes with the panel.
  const places = () => (look.fixed ? found.list : withLive(found.list, kind).filter((p) => p.at >= since));
  const line = h('div', { 'data-testid': 'picked' });
  kept.map ||= { view: null };
  const world = worldMap(look.fixed ? { view: null } : kept.map, (key) => { kept.sender = kept.sender === key ? '' : key; draw(); });
  let said = null;
  function draw() {
    const p = places().find((one) => one.key === kept.sender);
    world.show([...ours(), ...markers(places())], kept.sender);
    const next = p ? JSON.stringify(p) : '';
    if (next !== said) { said = next; swap(line, p ? h('div', { class: 'stack' }, h('hr'), sender(p)) : h('p', { class: 'soft small' }, 'Click a marker to see what it said about itself.')); }
  }
  draw();
  const off = watch((what) => { if (what === 'state' && !look.fixed) draw(); });
  return { parts: [h('div', { class: 'map-frame' }, world.el), mapKey(wanted), line, small('What each one said about itself, at the last place it named. The map is part of the station and loads nothing from the internet.')], close() { off(); world.close(); } };
}

export const drawers = { map, spectrum, waterfall: falling, level, activity: onAndOff, messages: heard, sound, video, pictures };

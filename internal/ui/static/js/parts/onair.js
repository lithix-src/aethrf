// What the live session of this page shows and does, in pieces: the bar with Stop, the sound,
// the messages, and the levels as they come in. The Live screen has all of them, and the first
// page has them above the chat. Showing them starts nothing.
import { h, region, swap, ticking } from '../lib/dom.js';
import { bandAt, reads } from '../lib/bands.js';
import { fault, isFault, why } from '../lib/faults.js';
import { clock, db, megahertz, plural, span } from '../lib/format.js';
import { finish, going, live, mayFinish, record, watch } from '../lib/live.js';
import { levelAt, stopHz, strongest } from '../lib/spectra.js';
import { speaker } from '../lib/sound.js';
import { activeDuties, now, profile, title } from '../lib/store.js';
import { alarm, badge, button, card, link, note } from './fields.js';
import { kinds, messages } from './messages.js';
import { scroller } from './scroll.js';
import { spectrumChart } from './spectrum.js';
import { legend } from './waterfall.js';

const words = { asking: 'Asking the station', waiting: 'Waiting for the receiver', on: 'Live', lost: 'Connection lost, trying again', ending: 'Stopping' };
const since = (at) => ticking(() => span(now() - Date.parse(at)));

export const hearing = () => Boolean(live.status?.frequency_hz || live.job?.tune || profile(live.job?.profile_id)?.broadcast_audio);
export const reading = () => reads(profile(live.job?.profile_id));

// over says how the session ended, and where its record is.
export function over() {
  const e = live.end;
  if (!e) return null;
  const kept = e.observation_id;
  return card({ 'data-testid': 'live-over' }, h('div', { class: 'setting' }, h('div', {}, h('h2', {}, kept ? 'Live view ended and saved' : 'Live view ended'), h('p', { class: 'soft' }, e.reason ? why(e.reason) : 'Nothing was kept.', isFault(e.reason) && ` ${fault(e.reason).fix} Then try again.`)),
    kept && link(`#/record/${kept}`, 'Open the record', 'primary', 'records')));
}

// onAir makes the pieces. picked(peak) is called when someone chose a frequency, and when its
// level changed. The result has { bar, problem, held, sound, said, picture, picked(), update(), close() }.
export function onAir({ chosen = () => {}, changed = () => {} } = {}) {
  let picked = null;
  const pick = (p) => { picked = p; chart.redraw(); chosen(); };
  const chart = spectrumChart(() => ({
    spectrum: live.frame, picked, range: live.range,
    lines: live.frame ? [{ levels: live.highest, kind: 'usual' }, { levels: live.frame.levels, kind: 'latest' }] : [],
  }), (p) => { if (!Number.isNaN(p.db)) pick(p); }, () => 'Live spectrum');
  const map = scroller();
  const signals = h('div', { class: 'signals', 'data-testid': 'live-signals' });
  let listed = 0;

  // Listing them anew many times a second would take a button away under the pointer.
  function list() {
    if (!live.frame || Date.now() - listed < 2000 || signals.matches(':hover, :focus-within')) return;
    listed = Date.now();
    swap(signals, strongest(live.frame, 10).sort((a, b) => a.hz - b.hz).map((p) => h('button', { type: 'button', onclick: () => pick(p) },
      `${megahertz(p.hz, live.frame.binHz)} MHz ${db(p.db)}`)));
  }

  const bar = region({}, () => [live.phase, live.job?.id, live.problem, live.status?.ends_at, live.job && mayFinish(live.job)], () => going() && h('div', { class: 'live-bar', 'data-testid': 'live-bar' },
    h('div', { class: 'actions' }, h('span', { class: `dot ${live.phase === 'on' ? 'busy' : 'fault'}` }), h('strong', { role: 'status' }, words[live.phase]),
      live.status && h('span', { class: 'mono' }, since(live.status.started_at)),
      live.status && h('span', { class: 'soft small' }, `Ends by itself at ${clock(live.status.ends_at)}, or soon after this page is closed.`)),
    live.job && mayFinish(live.job) && button(live.phase === 'ending' ? 'Stopping' : 'Stop', () => finish(), { tone: 'danger', mark: 'stop', disabled: live.phase === 'ending' })));
  const problem = region({}, () => live.problem, () => live.problem && alarm(live.problem));

  const due = () => activeDuties().filter((d) => Date.parse(d.next_due_at) < now()).map((d) => title(d.profile_id));
  const held = region({}, () => [going(), due()], () => going() && due().length > 0 && note('A scheduled scan is waiting', `${due().join(', ')} runs as soon as you stop. Scans that are skipped until then are recorded as missed.`, 'warn', 'warn'));

  const sound = region({}, () => [hearing(), live.phase, live.status?.frequency_hz, live.status?.station_heard, Math.round(live.status?.snr_db ?? 0), live.status?.stereo_pilot, live.status?.recording, live.status?.recorded_seconds, live.status?.record_limit_reached, speaker.playing()], () => {
    if (!going() || !hearing()) return null;
    const st = live.status;
    const hz = st?.frequency_hz || live.job?.tune?.frequency_hz || profile(live.job?.profile_id)?.broadcast_audio.frequency_hz;
    const heard = st?.station_heard;
    const volume = h('input', { type: 'range', min: 0, max: 100, 'aria-label': 'Volume', oninput: () => speaker.setVolume(volume.value / 100) });
    volume.value = speaker.volume() * 100;
    return card({ 'data-testid': 'listening' }, h('div', { class: 'setting' }, h('div', {}, h('p', { class: 'label' }, hz ? bandAt(hz).title : 'Broadcast'), h('p', { class: 'big' }, hz ? Number((hz / 1e6).toFixed(3)) : '', h('small', {}, ' MHz'))),
      heard === undefined ? badge('', 'Listening for a station') : heard ? badge('good', st.stereo_pilot ? 'Station heard, in stereo' : 'Station heard') : badge('warn', 'Probably only static')),
    h('div', { class: 'actions' }, speaker.playing() ? button('Sound off', () => speaker.off().then(() => sound.update()), { mark: 'sound' }) : button('Turn sound on', () => speaker.on().then(() => sound.update()), { mark: 'sound', tone: 'primary' }), volume,
      live.phase === 'on' && mayFinish(live.job) && button(st.recording ? 'Stop recording' : 'Record', () => record(!st.recording), { tone: st.recording ? 'danger' : '', mark: 'record', 'aria-pressed': String(st.recording), disabled: Boolean(st.record_limit_reached) }),
      st?.recorded_seconds > 0 && h('span', { class: 'mono', 'data-testid': 'recorded' }, `${span(st.recorded_seconds * 1000)} recorded`)),
    speaker.blocked() && h('p', { class: 'small', 'data-testid': 'needs-click', role: 'status' }, 'Your browser plays sound only after a click. Press Turn sound on.'),
    h('p', { class: 'dim small' }, st?.record_limit_reached ? 'One session keeps at most 10 minutes of sound.' : heard === false ? 'If this should be a station, try another one or move the antenna.' : 'Recorded sound is saved when you press Stop.'));
  });

  let explained = false; // The list is drawn anew every second, and must not fold up what someone reads.
  const said = region({}, () => [reading(), live.read], () => reading() && h('div', { onclick: (event) => { if (event.target.matches('summary')) explained = !explained; } },
    card({}, h('header', {}, h('h2', {}, kinds[reading()].live), live.read && badge(live.read.list.length ? 'good' : '', plural(live.read.messages, 'message'))),
      live.read?.list.some((one) => one.latitude !== undefined) && h('div', {}, link('#/map', 'Show on the map', '', 'map')),
      live.read?.list.length ? messages(live.read.kind, live.read.list, { open: explained }) : h('p', { class: 'soft' }, kinds[reading()].hint))));

  const picture = card({ 'data-testid': 'live-view' }, h('header', {}, h('h2', {}, 'Right now'), h('div', { class: 'keys' }, h('span', {}, h('i'), 'Now'), h('span', {}, h('i', { class: 'usual' }), 'Highest so far'))), chart,
    h('div', { class: 'under-chart dim small' }, h('span', {}, 'Relative power, dB'), h('span', {}, 'Frequency (MHz)')), h('hr'), h('header', {}, h('h2', {}, 'The last seconds'), legend()), map.el, h('hr'), h('p', { class: 'label' }, 'Strongest now'), signals);

  const update = () => [bar, problem, held, sound, said].forEach((r) => r.update());
  const off = watch((what) => {
    if (what === 'state') { update(); changed(); return; }
    const { frame } = live;
    if (picked) picked = picked.hz < frame.startHz || picked.hz >= stopHz(frame) ? null : { hz: picked.hz, db: levelAt(frame, picked.hz) };
    chart.redraw();
    map.add(frame);
    list();
    changed(frame);
  });
  return { bar, problem, held, sound, said, picture, picked: () => picked, update, close: off };
}

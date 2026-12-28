// What the receiver measures right now, until someone presses Stop. Opening this screen
// starts nothing: only the buttons on it do.
import { h, region, swap, ticking } from '../lib/dom.js';
import { get } from '../lib/api.js';
import { bandAt, channel, describe, reads } from '../lib/bands.js';
import { fault, isFault, why } from '../lib/faults.js';
import { clock, db, extent, megahertz, plural, span } from '../lib/format.js';
import { finish, forget, going, join, live, mayFinish, record, watch } from '../lib/live.js';
import { levelAt, stopHz, strongest } from '../lib/spectra.js';
import { speaker } from '../lib/sound.js';
import { activeDuties, canListen, now, profile, running, state, title } from '../lib/store.js';
import { about, place } from '../parts/band.js';
import { alarm, badge, button, card, link, note, page } from '../parts/fields.js';
import { blockedLive, goLive, listenButton, listenNote, listenTo, soundNote, trouble } from '../parts/golive.js';
import { kinds, messages } from '../parts/messages.js';
import { scroller } from '../parts/scroll.js';
import { spectrumChart } from '../parts/spectrum.js';
import { newestOf, stationText } from '../parts/stationtext.js';
import { legend } from '../parts/waterfall.js';

const words = { asking: 'Asking the station', waiting: 'Waiting for the receiver', on: 'Live', lost: 'Connection lost, trying again', ending: 'Stopping' };
const weather = [162_400_000, 162_425_000, 162_450_000, 162_475_000, 162_500_000, 162_525_000, 162_550_000];
const since = (at) => ticking(() => span(now() - Date.parse(at)));
const hearing = () => Boolean(live.status?.frequency_hz || live.job?.tune || profile(live.job?.profile_id)?.broadcast_audio);

const reading = () => reads(profile(live.job?.profile_id));

export async function render({ again }) {
  // The stations that the last scan of the FM band saw.
  const known = await get('/v1/observations', { signal_type: 'fm_broadcast', holds: 'spectrum', limit: 1 });
  const stations = (known.observations[0]?.signals || []).filter((s) => s.playable).sort((a, b) => b.level_db - a.level_db)
    .map((s) => channel(s.frequency_hz)).filter((hz, i, all) => hz && all.indexOf(hz) === i).slice(0, 14).sort((a, b) => a - b);
  const theirs = running();
  if (!going() && theirs?.live && mayFinish(theirs)) join(theirs);

  let picked = null;
  const chart = spectrumChart(() => ({
    spectrum: live.frame, picked, range: live.range,
    lines: live.frame ? [{ levels: live.highest, kind: 'usual' }, { levels: live.frame.levels, kind: 'latest' }] : [],
  }), (p) => { if (!Number.isNaN(p.db)) { picked = p; chart.redraw(); selected.update(); } }, () => 'Live spectrum');
  const map = scroller();
  const level = h('span', {}, '');
  const signals = h('div', { class: 'signals', 'data-testid': 'live-signals' });
  let listed = 0;

  // Listing them anew many times a second would take a button away under the pointer.
  function list() {
    if (!live.frame || Date.now() - listed < 2000 || signals.matches(':hover, :focus-within')) return;
    listed = Date.now();
    swap(signals, strongest(live.frame, 10).sort((a, b) => a.hz - b.hz).map((p) => h('button', { type: 'button', onclick: () => { picked = p; chart.redraw(); selected.update(); } },
      `${megahertz(p.hz, live.frame.binHz)} MHz ${db(p.db)}`)));
  }

  const listening = (hz) => live.status?.frequency_hz === hz;
  const tuner = () => {
    const field = h('input', { type: 'number', min: 87.5, max: 162.55, step: 'any', 'aria-label': 'Frequency in MHz', placeholder: '98.1' });
    const problem = h('div', {});
    const submit = (event) => {
      event.preventDefault();
      const hz = Math.round(Number(field.value) * 1e6);
      if (!bandAt(hz).playable) { swap(problem, h('p', { class: 'soft small', role: 'alert' }, 'Only FM radio, 87.5 to 108 MHz, and NOAA weather radio, 162.4 to 162.55 MHz, can be played.')); return; }
      listenTo(hz);
    };
    const go = (hz) => h('button', { type: 'button', 'aria-pressed': String(listening(hz)), onclick: () => listenTo(hz) }, Number((hz / 1e6).toFixed(3)));
    return h('div', { class: 'stack', 'data-testid': 'tuner' }, stations.length > 0 && [h('p', { class: 'label' }, 'FM stations seen in the last scan, MHz'), h('div', { class: 'signals' }, stations.map(go))],
      h('p', { class: 'label' }, 'NOAA weather radio, MHz'), h('div', { class: 'signals' }, weather.map(go)),
      h('form', { class: 'inline', onsubmit: submit }, field, h('button', { class: 'button' }, 'Listen')), problem);
  };

  const bar = region({}, () => [live.phase, live.job?.id, live.problem, live.status?.ends_at, live.job && mayFinish(live.job)], () => going() && h('div', { class: 'live-bar', 'data-testid': 'live-bar' },
    h('div', { class: 'actions' }, h('span', { class: `dot ${live.phase === 'on' ? 'busy' : 'fault'}` }), h('strong', { role: 'status' }, words[live.phase]),
      live.status && h('span', { class: 'mono' }, since(live.status.started_at)),
      live.status && h('span', { class: 'soft small' }, `Ends by itself at ${clock(live.status.ends_at)}, or soon after this page is closed.`)),
    live.job && mayFinish(live.job) && button(live.phase === 'ending' ? 'Stopping' : 'Stop', () => finish(), { tone: 'danger', mark: 'stop', disabled: live.phase === 'ending' })));
  const problem = region({}, () => live.problem, () => live.problem && alarm(live.problem));

  const due = () => activeDuties().filter((d) => Date.parse(d.next_due_at) < now()).map((d) => title(d.profile_id));
  const held = region({}, () => [going(), due()], () => going() && due().length > 0 && note('A scheduled scan is waiting', `${due().join(', ')} runs as soon as you stop. Scans that are skipped until then are recorded as missed.`, 'warn', 'warn'));

  // Its own region: a text every few seconds must not take the volume out of someone's hand.
  const sent = region({}, () => { const t = live.status?.station_text; return t && [t.name, t.program_type, t.call_sign, newestOf(t)]; }, () => stationText(live.status?.station_text, { live: true }));
  const sound = region({}, () => [hearing(), live.phase, live.status?.frequency_hz, live.status?.station_heard, Math.round(live.status?.snr_db ?? 0), live.status?.stereo_pilot, live.status?.recording, live.status?.recorded_seconds, live.status?.record_limit_reached, speaker.playing()], () => {
    if (!going() || !hearing()) return null;
    const st = live.status;
    const hz = st?.frequency_hz || live.job?.tune?.frequency_hz || profile(live.job?.profile_id)?.broadcast_audio.frequency_hz;
    const heard = st?.station_heard;
    const volume = h('input', { type: 'range', min: 0, max: 100, 'aria-label': 'Volume', oninput: () => speaker.setVolume(volume.value / 100) });
    volume.value = speaker.volume() * 100;
    return card({ 'data-testid': 'listening' }, h('div', { class: 'setting' }, h('div', {}, h('p', { class: 'label' }, hz ? bandAt(hz).title : 'Broadcast'), h('p', { class: 'big' }, hz ? Number((hz / 1e6).toFixed(3)) : '', h('small', {}, ' MHz'))),
      heard === undefined ? badge('', 'Listening for a station') : heard ? badge('good', st.stereo_pilot ? 'Station heard, in stereo' : 'Station heard') : badge('warn', 'Probably only static')),
    sent,
    h('div', { class: 'actions' }, speaker.playing() ? button('Sound off', () => speaker.off().then(() => sound.update()), { mark: 'sound' }) : button('Turn sound on', () => speaker.on().then(() => sound.update()), { mark: 'sound', tone: 'primary' }), volume,
      live.phase === 'on' && mayFinish(live.job) && button(st.recording ? 'Stop recording' : 'Record', () => record(!st.recording), { tone: st.recording ? 'danger' : '', mark: 'record', 'aria-pressed': String(st.recording), disabled: Boolean(st.record_limit_reached) }),
      st?.recorded_seconds > 0 && h('span', { class: 'mono', 'data-testid': 'recorded' }, `${span(st.recorded_seconds * 1000)} recorded`)),
    h('p', { class: 'dim small' }, st?.record_limit_reached ? 'One session keeps at most 10 minutes of sound.' : heard === false ? 'If this should be a station, try another one or move the antenna.' : 'Recorded sound is saved when you press Stop.'));
  });

  let explained = false; // The list is drawn anew every second, and must not fold up what someone reads.
  const said = region({}, () => [reading(), live.read], () => reading() && h('div', { onclick: (event) => { if (event.target.matches('summary')) explained = !explained; } },
    card({}, h('header', {}, h('h2', {}, kinds[reading()].live), live.read && badge(live.read.list.length ? 'good' : '', plural(live.read.messages, 'message'))),
      live.read?.list.some((one) => one.latitude !== undefined) && h('div', {}, link('#/map', 'Show on the map', '', 'map')),
      live.read?.list.length ? messages(live.read.kind, live.read.list, { open: explained }) : h('p', { class: 'soft' }, kinds[reading()].hint))));

  const selected = region({ class: 'card' }, () => [picked?.hz, live.status?.frequency_hz, hearing(), canListen(), blockedLive(), state.profiles.length], () => {
    if (!picked) return [h('h2', {}, 'What am I seeing?'), h('p', { class: 'soft' }, 'Each peak is a transmitter. Higher means stronger. Click one to see what it probably is.'), h('p', { class: 'dim small' }, 'The dashed line is the highest level since you started. It keeps short signals visible.')];
    const at = channel(picked.hz);
    return [h('p', { class: 'label' }, 'Selected frequency'), h('p', { class: 'big' }, megahertz(picked.hz, live.frame?.binHz), h('small', {}, ' MHz ')), h('p', { class: 'mono soft' }, 'Now ', level), place(picked.hz),
      at > 0 && !listening(at) && [listenButton(at), listenNote(), h('p', { class: 'dim small' }, 'The receiver does one thing at a time, so this view ends when the sound begins.')]];
  });

  const picture = card({ 'data-testid': 'live-view' }, h('header', {}, h('h2', {}, 'Right now'), h('div', { class: 'keys' }, h('span', {}, h('i'), 'Now'), h('span', {}, h('i', { class: 'usual' }), 'Highest so far'))), chart,
    h('div', { class: 'under-chart dim small' }, h('span', {}, 'Relative power, dB'), h('span', {}, 'Frequency (MHz)')), h('hr'), h('header', {}, h('h2', {}, 'The last seconds'), legend()), map.el, h('hr'), h('p', { class: 'label' }, 'Strongest now'), signals);
  const range = region({ class: 'card' }, () => [live.frame?.startHz, live.frame?.levels.length], () => live.frame && [h('h2', {}, 'What lives here'), about(live.frame.startHz, stopHz(live.frame))]);

  const recipes = state.profiles.filter((p) => p.spectrum_sweep);
  const choose = () => h('div', { class: 'stack' }, blockedLive() && note('Cannot go live now', blockedLive(), 'warn', 'lock'), !blockedLive() && trouble() && note('The receiver had a problem', trouble(), 'warn', 'warn'),
    card({}, h('header', {}, h('div', {}, h('h2', {}, 'Watch a band'), h('p', { class: 'soft' }, 'Runs until you press Stop. Nothing else can use the receiver meanwhile.')), link('#/find', 'Find more kinds', '', 'search')),
      h('ul', { class: 'list' }, recipes.map((p) => h('li', {}, h('div', {}, h('strong', {}, p.title || p.id), h('span', { class: 'soft small' }, describe(p))), h('span', { class: 'mono dim small' }, extent(p)), goLive(p))))),
    card({}, h('h2', {}, 'Listen to a broadcast'), h('p', { class: 'soft' }, 'FM radio and NOAA weather radio. Nothing else can be turned into sound: calls between people are private, and the rest has no sound or needs a decoder that the station lacks.'), soundNote(0, again) || tuner()));

  function over() {
    const e = live.end;
    if (!e) return null;
    const kept = e.observation_id;
    return card({ 'data-testid': 'live-over' }, h('div', { class: 'setting' }, h('div', {}, h('h2', {}, kept ? 'Live view ended and saved' : 'Live view ended'), h('p', { class: 'soft' }, e.reason ? why(e.reason) : 'Nothing was kept.', isFault(e.reason) && ` ${fault(e.reason).fix} Then try again.`)),
      kept && link(`#/record/${kept}`, 'Open the record', 'primary', 'records')));
  }

  const body = region({}, () => [going(), live.job?.id, live.phase === 'over' && live.end, blockedLive(), trouble(), state.profiles.length], () => {
    if (!going()) return h('div', { class: 'stack' }, over(), choose());
    return h('div', { class: 'split' }, h('div', { class: 'stack' }, held, sound, said, picture, range),
      h('div', { class: 'stack' }, selected, card({}, h('h2', {}, hearing() ? 'Change the station' : 'Listen instead'), soundNote(0, again) || tuner()),
        hearing() && card({}, h('h2', {}, 'Back to a whole band'), h('div', { class: 'actions' }, recipes.slice(0, 4).map((p) => goLive(p, p.title || p.id, ''))))));
  });
  const head = region({}, () => [going(), live.job?.profile_id, live.job?.tune], () => page('Live / the receiver works until you stop it', !going() || !live.job ? 'Live view' : hearing() ? 'Listening live' : `Live: ${title(live.job.profile_id)}`));

  const everything = [head, bar, problem, held, sent, sound, said, selected, range, body];
  const off = watch((what) => {
    if (what === 'state') { everything.forEach((r) => r.update()); return; }
    const { frame } = live;
    if (picked) picked = picked.hz < frame.startHz || picked.hz >= stopHz(frame) ? null : { hz: picked.hz, db: levelAt(frame, picked.hz) };
    level.textContent = picked ? db(picked.db) : '';
    chart.redraw();
    map.add(frame);
    list();
    range.update();
  });
  return {
    el: h('div', {}, head, bar, problem, body),
    update: () => everything.forEach((r) => r.update()),
    close() { off(); if (live.phase === 'over') forget(); },
  };
}

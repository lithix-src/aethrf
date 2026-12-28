// What the receiver measures right now, until someone presses Stop. Opening this screen
// starts nothing: only the buttons on it do.
import { h, region, swap } from '../lib/dom.js';
import { get } from '../lib/api.js';
import { bandAt, channel, describe, tvChannel } from '../lib/bands.js';
import { db, extent, megahertz } from '../lib/format.js';
import { forget, going, hearing, join, live, mayFinish, picturing, watching } from '../lib/live.js';
import { stopHz } from '../lib/spectra.js';
import { allRunning, canListen, profile, state, title } from '../lib/store.js';
import { restore } from '../lib/beside.js';
import { about, place } from '../parts/band.js';
import { playBeside } from '../parts/beside.js';
import { card, link, note, page } from '../parts/fields.js';
import { blockedLive, goLive, listenButton, listenNote, listenTo, soundNote, trouble } from '../parts/golive.js';
import { instead } from '../parts/instead.js';
import { onAir, over } from '../parts/onair.js';
import { pictureChooser } from '../parts/pictures.js';
import { radioField } from '../parts/radios.js';
import { screenTuner, watchButton, watchNote } from '../parts/screen.js';

const weather = [162_400_000, 162_425_000, 162_450_000, 162_475_000, 162_500_000, 162_525_000, 162_550_000];

export async function render({ again, query }) {
  // The stations that the last scan of the FM band saw.
  const known = await get('/v1/observations', { signal_type: 'fm_broadcast', holds: 'spectrum', limit: 1 });
  const stations = (known.observations[0]?.signals || []).filter((s) => s.playable).sort((a, b) => b.level_db - a.level_db)
    .map((s) => channel(s.frequency_hz)).filter((hz, i, all) => hz && all.indexOf(hz) === i).slice(0, 14).sort((a, b) => a - b);
  const television = await get('/v1/observations', { signal_type: 'tv_broadcast', holds: 'spectrum', limit: 1 });
  const channels = [...new Set((television.observations[0]?.signals || []).filter((s) => s.type === 'tv_broadcast').map((s) => tvChannel(s.frequency_hz)?.middle))].filter(Boolean).sort((a, b) => a - b);
  const own = allRunning().filter((j) => j.live && mayFinish(j));
  const theirs = own.find((j) => j.id === query.get('job')) || own[0];
  if (!going() && theirs) join(theirs);

  restore();

  const level = h('span', {}, '');
  const also = playBeside(stations);
  const air = onAir({
    chosen: () => selected.update(),
    changed(frame) {
      if (!frame) { mine.forEach((r) => r.update()); also.update(); return; }
      level.textContent = air.picked() ? db(air.picked().db) : '';
      range.update();
      offer.update();
    },
  });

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

  const selected = region({ class: 'card' }, () => [air.picked()?.hz, live.status?.frequency_hz, hearing(), canListen(), blockedLive(), state.profiles.length], () => {
    const picked = air.picked();
    if (!picked) return [h('h2', {}, 'What am I seeing?'), h('p', { class: 'soft' }, 'Each peak is a transmitter. Higher means stronger. Click one to see what it probably is.'), h('p', { class: 'dim small' }, 'The dashed line is the highest level since you started. It keeps short signals visible.')];
    const at = channel(picked.hz);
    return [h('p', { class: 'label' }, 'Selected frequency'), h('p', { class: 'big' }, megahertz(picked.hz, live.frame?.binHz), h('small', {}, ' MHz ')), h('p', { class: 'mono soft' }, 'Now ', level), place(picked.hz),
      at > 0 && !listening(at) && [listenButton(at), listenNote(), h('p', { class: 'dim small' }, 'The receiver does one thing at a time, so this view ends when the sound begins.')], tvChannel(picked.hz) && !watching() && [watchButton(picked.hz), watchNote()]];
  });

  const range = region({ class: 'card' }, () => [live.frame?.startHz, live.frame?.levels.length], () => live.frame && [h('h2', {}, 'What lives here'), about(live.frame.startHz, stopHz(live.frame))]);

  const offer = instead();
  const recipes = state.profiles.filter((p) => p.spectrum_sweep);
  const choose = () => h('div', { class: 'stack' }, blockedLive() && note('Cannot go live now', blockedLive(), 'warn', 'lock'), !blockedLive() && trouble() && note('The receiver had a problem', trouble(), 'warn', 'warn'),
    card({}, h('h2', {}, 'Listen to a broadcast'), h('p', { class: 'soft' }, 'FM radio and NOAA weather radio. Nothing else can be turned into sound: calls between people are private, and the rest has no sound or needs a decoder that the station lacks.'), soundNote(0, again) || tuner()),
    card({}, h('h2', {}, 'Watch television'), h('p', { class: 'soft' }, 'One channel, with picture and sound. It keeps the computer busy, and nothing else can use the receiver.'), screenTuner(channels)),
    card({}, h('h2', {}, 'Pictures from space'), pictureChooser()),
    card({}, h('header', {}, h('div', {}, h('h2', {}, 'See the signals of a band'), h('p', { class: 'soft' }, 'How strong each signal is, and not what is in it. Runs until you press Stop. Nothing else can use the receiver meanwhile.')), link('#/find', 'Find more kinds', '', 'search')),
      radioField(), h('ul', { class: 'list' }, recipes.map((p) => h('li', {}, h('div', {}, h('strong', {}, p.title || p.id), h('span', { class: 'soft small' }, describe(p))), h('span', { class: 'mono dim small' }, extent(p)), goLive(p))))));

  const body = region({}, () => [going(), watching() || picturing(), live.job?.id, live.phase === 'over' && live.end, blockedLive(), trouble(), state.profiles.length], () => {
    if (!going()) return h('div', { class: 'stack' }, over(), choose());
    const seen = watching() || picturing(); // Then the picture is what matters, and the signal only explains it.
    return h('div', { class: 'split' }, h('div', { class: 'stack' }, air.held, air.screen, air.shots, air.sound, also, air.said, offer,
      seen ? h('details', { 'data-testid': 'its-spectrum' }, h('summary', {}, 'The signal itself: its spectrum and strength'), h('div', { class: 'stack' }, air.picture, selected, range)) : [air.picture, range]),
      h('div', { class: 'stack' }, watching() && card({}, h('h2', {}, 'Change the channel'), screenTuner(channels)), !seen && selected, card({}, h('h2', {}, hearing() ? 'Change the station' : 'Listen instead'), soundNote(0, again) || tuner()),
        (hearing() || watching() || picturing()) && card({}, h('h2', {}, 'Back to a whole band'), h('div', { class: 'actions' }, recipes.slice(0, 4).map((p) => goLive(p, p.title || p.id, ''))))));
  });
  const head = region({}, () => [going(), live.job?.profile_id, live.job?.tune], () => page('Live / the receiver works until you stop it', !going() || !live.job ? 'Live view' : picturing() ? 'Looking for pictures from space' : watching() ? 'Watching live' : hearing() ? 'Listening live' : `Live: ${title(live.job.profile_id)}`));

  const mine = [head, selected, range, offer, body];
  return {
    el: h('div', {}, head, air.bar, air.problem, body),
    update() { air.update(); also.update(); mine.forEach((r) => r.update()); },
    close() { air.close(); also.close(); if (live.phase === 'over') forget(); },
  };
}

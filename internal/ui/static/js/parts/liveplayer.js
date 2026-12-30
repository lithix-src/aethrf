// The player for the broadcast that the station receives now. Pausing it only silences this
// page: the station goes on listening, and Play is back at this moment, as with any radio.
import { h, region, ticking } from '../lib/dom.js';
import { bandAt } from '../lib/bands.js';
import { span } from '../lib/format.js';
import { going, hearing, live, mayFinish, record } from '../lib/live.js';
import '../lib/nowplaying.js';
import { radioName, several } from '../lib/radios.js';
import { now, profile } from '../lib/store.js';
import { speaker } from '../lib/sound.js';
import { alerts } from './alerts.js';
import { badge, button, card } from './fields.js';
import { recordedNote } from './keep.js';
import { newestOf, stationText } from './stationtext.js';
import { playButton, volume } from './transport.js';

const tuned = () => live.status?.frequency_hz || live.job?.tune?.frequency_hz || profile(live.job?.profile_id)?.broadcast_audio?.frequency_hz;

// livePlayer returns an element with update(), which the screen calls when the session changed.
// Each part of it is redrawn alone, so that nothing takes the volume out of someone's hand.
export function livePlayer() {
  const status = () => live.status;
  const main = playButton(() => (speaker.playing() ? speaker.off() : speaker.on()), { play: 'Turn sound on', pause: 'Sound off' });
  const loud = volume();

  const head = region({}, () => [tuned(), live.job?.receiver_id, status()?.station_heard, status()?.stereo_pilot], () => {
    const hz = tuned();
    const heard = status()?.station_heard;
    return h('div', { class: 'setting' }, h('div', {}, h('p', { class: 'label' }, hz ? bandAt(hz).title : 'Broadcast'), h('p', { class: 'big' }, hz ? Number((hz / 1e6).toFixed(3)) : '', h('small', {}, ' MHz')), several() && live.job?.receiver_id && h('p', { class: 'soft small' }, `From ${radioName(live.job.receiver_id)}`)),
      heard === undefined ? badge('', 'Listening for a station') : heard ? badge('good', status().stereo_pilot ? 'Station heard, in stereo' : 'Station heard') : badge('warn', 'Probably only static'));
  });
  const sent = region({}, () => { const t = status()?.station_text; return t && [t.name, t.program_type, t.call_sign, newestOf(t)]; }, () => stationText(status()?.station_text, { live: true }));
  const warned = region({}, () => status()?.alerts, () => alerts(status()?.alerts, { live: true }));
  const time = region({ class: 'onair' }, () => [live.phase, status()?.started_at], () => {
    const from = Date.parse(status()?.started_at);
    return [h('span', { class: `dot ${live.phase === 'on' ? 'busy' : 'fault'}` }), h('strong', {}, 'Live'), Boolean(from) && ticking(() => span(now() - from), { class: 'mono dim' })];
  });
  const keep = region({}, () => [live.phase, status()?.recording, status()?.record_limit_reached], () => live.phase === 'on' && mayFinish(live.job)
    && button(status().recording ? 'Stop recording' : 'Record', () => record(!live.status.recording), { tone: status().recording ? 'danger' : '', mark: 'record', 'aria-pressed': String(status().recording), disabled: Boolean(status().record_limit_reached) }));
  const kept = region({}, () => status()?.recorded_seconds, () => status()?.recorded_seconds > 0 && h('span', { class: 'mono', 'data-testid': 'recorded' }, `${span(status().recorded_seconds * 1000)} recorded`));
  const after = recordedNote();
  const click = region({}, () => speaker.blocked(), () => speaker.blocked() && h('p', { class: 'small', 'data-testid': 'needs-click', role: 'status' }, 'Your browser plays sound only after a click. Press Turn sound on.'));
  const hint = region({}, () => [speaker.playing(), status()?.record_limit_reached, status()?.station_heard], () => h('p', { class: 'dim small' },
    !speaker.playing() ? 'Press Play to hear it. The station goes on listening while the sound is off.' : status()?.record_limit_reached ? `One session keeps at most ${span(Math.round(status().recorded_seconds) * 1000)} of sound. Settings, Limits has this.`
      : status()?.station_heard === false ? 'If this should be a station, try another one or move the antenna.' : 'Recorded sound is saved when you press Stop.'));

  const whole = card({ is: ['heard', 'On the air'], 'data-testid': 'listening' }, head, sent, warned, h('div', { class: 'transport' }, main, time, h('div', { class: 'extra' }, loud, keep, kept)), after, click, hint);
  const el = region({}, () => going() && hearing(), () => (going() && hearing() ? whole : null));
  const drawn = el.update;
  el.update = () => {
    drawn();
    if (!going() || !hearing()) return;
    main.show(speaker.playing());
    for (const part of [head, sent, warned, time, keep, kept, after, click, hint]) part.update();
  };
  el.update();
  return el;
}

// Television: the player for recorded video, the one for the channel that the station
// receives now, and the buttons that start it. Only those buttons use the receiver.
import { h, region, swap, ticking } from '../lib/dom.js';
import { blob, replace } from '../lib/api.js';
import { tvChannel } from '../lib/bands.js';
import { bytes, plural, span, when } from '../lib/format.js';
import { going, live, mayFinish, record, start, watching } from '../lib/live.js';
import { describe, gone, plays, televised } from '../lib/nowplaying.js';
import { onRadio, radioName, several } from '../lib/radios.js';
import { can, canWatch, now, profile, refresh, state, viewer } from '../lib/store.js';
import { tube } from '../lib/tube.js';
import { channelList } from './channels.js';
import { alarm, badge, button, card, note, select } from './fields.js';
import { blockedLive, starting, trouble } from './golive.js';
import { deleteButton, recordedNote, removed } from './keep.js';
import { filePlayer } from './player.js';
import { playButton, transport, volume } from './transport.js';

const name = (p) => [p.channel, p.name].filter(Boolean).join(' ') || `Program ${p.number}`;
const shown = (tv) => tv?.programs.find((p) => p.shown);
const titled = (hz) => `Channel ${tvChannel(hz)?.number}`;

export function wide(video) {
  if (document.fullscreenElement) return document.exitFullscreen();
  if (video.requestFullscreen) return video.requestFullscreen();
  return video.webkitEnterFullscreen?.(); // An iPhone has it only for a video.
}
const fill = (video) => button('Full screen', () => wide(video), { mark: 'expand' });

// videoPlayer shows one recording of the observation `o`. With now, it starts by itself, if the
// browser allows that.
export function videoPlayer(v, o, { now: at } = {}) {
  const on = o?.television?.programs.find((p) => p.number === v.program);
  const video = h('video', { preload: 'none', playsinline: true, class: 'screen' });
  const title = on ? name(on) : titled(v.frequency_hz);
  const { toggle, save, problem, attempt } = filePlayer(video, { path: `/v1/videos/${v.id}/file`, seconds: v.seconds, name: `${v.id}.mp4`, kind: 'an MP4 file', of: { observation_id: o?.id, frequency_hz: v.frequency_hz }, about: () => ({ title, artist: `Television, recorded ${when(v.started_at)}` }) });
  video.addEventListener('click', toggle);
  video.addEventListener('dblclick', () => wide(video));
  const drop = deleteButton(`/v1/admin/videos/${v.id}`, 'video', attempt, () => { video.pause(); swap(body, removed('deleted', 'video')); });
  const body = h('div', { class: 'stack' }, removed(v.state, 'video') || [video, transport(video, v.seconds, toggle, fill(video), save, drop)]);
  if (at && v.state === 'available') toggle();
  return swap(h('div', { class: 'player', 'data-testid': 'video' }),
    h('div', { class: 'setting' }, h('div', {}, h('strong', {}, title), h('p', { class: 'soft small' }, `${titled(v.frequency_hz)} · ${when(v.started_at, true)} · ${plural(Math.round(v.seconds), 'second')} · ${bytes(v.bytes)}`)), badge('good', 'Television')),
    body, problem);
}

// programs lists what a channel sends. The names are what the station says about itself.
export function programs(tv, pick) {
  if (!tv) return null;
  if (!tv.received) return h('p', { class: 'soft', 'data-testid': 'programs' }, 'Nothing could be read on this channel. The station may be too weak here, or send in the newer format ATSC 3.0. That does not mean that there is none.');
  const open = tv.programs.filter((p) => !p.encrypted);
  const closed = tv.programs.length - open.length;
  const flaws = tv.packets_damaged > 0 && `${tv.packets_damaged.toLocaleString('en-US')} of ${tv.packets.toLocaleString('en-US')} packets were damaged, which can show as blocks in the picture. `;
  const gaps = tv.interrupted && `The radio was tuned anew ${tv.interrupted.length === 1 ? 'once' : `${tv.interrupted.length} times`} to take in another channel too, so about a second is missing${tv.interrupted.length === 1 ? '' : ' each time'}. `;
  return h('div', { class: 'stack', 'data-testid': 'programs' },
    pick && open.length > 1 ? select('Program', open.map((p) => [String(p.number), name(p)]), String(shown(tv)?.number || ''), (n) => pick(Number(n)))
      : h('div', { class: 'actions tags' }, h('span', { class: 'label' }, 'Programs'), open.map((p) => badge(p.shown ? 'good' : '', name(p)))),
    h('p', { class: 'dim small' }, gaps, flaws, closed > 0 && `${plural(closed, 'program')} encrypted, and ${closed === 1 ? 'stays' : 'stay'} closed. `, 'The names are what the station says about itself.'));
}

// missing says why there is no picture, and what may help: a title and some sentences.
function missing(tv, hz) {
  const number = tvChannel(hz)?.number;
  if (live.phase !== 'on') return ['Waiting for the receiver', ''];
  if (!tv) return [`Looking for channel ${number}`, 'The picture comes a few seconds after the station is found.'];
  return {
    no_station: [`No television station arrives on channel ${number}`, 'Nothing could be read on this channel. Perhaps nobody sends here, it does not reach your antenna, or it uses the newer format ATSC 3.0, which the station cannot show. That does not mean that there is none.', 'Try another channel, or put the antenna at a window.'],
    not_readable: [`Channel ${number} arrives, but not well enough for a picture`, 'It is too weak, or too many echoes come with it. Television needs a clean signal: it is there completely or not at all.', 'Move the antenna a little at a time, best at a window and away from electronics. The picture appears here by itself.'],
    all_encrypted: [`Channel ${number} is encrypted`, 'The station closed all its programs. They stay closed.', 'Try another channel.'],
    not_shown: ['This program cannot be shown', 'It is encrypted, or the station stopped sending it.', 'Choose another program below.'],
  }[tv.no_picture] || ['Station found', 'The picture is about to start.'];
}

const tuned = () => live.status?.television?.frequency_hz || live.job?.tune?.frequency_hz || profile(live.job?.profile_id)?.broadcast_tv?.frequency_hz;

// liveScreen returns an element with update(), which the page calls when the session changed.
export function liveScreen() {
  const status = () => live.status;
  const tv = () => status()?.television;
  const main = playButton(() => (tube.playing() ? tube.off() : tube.on()), { play: 'Play', pause: 'Pause' });
  const loud = volume((v) => { tube.el.volume = v; if (tube.silent()) tube.loud(); });
  const head = region({}, () => [tuned(), live.job?.receiver_id, shown(tv()), tv()?.received, tv()?.no_picture], () => {
    const on = shown(tv());
    return h('div', { class: 'setting' }, h('div', {}, h('p', { class: 'label' }, `${titled(tuned())} · ${tuned() / 1e6} MHz`), h('p', { class: 'big' }, on ? name(on) : 'Television'), several() && live.job?.receiver_id && h('p', { class: 'soft small' }, `From ${radioName(live.job.receiver_id)}`)),
      !tv() ? badge('', 'Looking for the station') : tv().received ? badge('good', 'Station received') : badge('warn', tv().no_picture === 'not_readable' ? 'Too weak to read' : 'Nothing received'));
  });
  // The place of the picture is there from the first moment, and says why it is empty.
  const drawing = () => Boolean(shown(tv())) && tube.el.readyState >= 2;
  const picture = h('div', { class: 'screen-video' });
  const empty = region({ class: 'blank', role: 'status' }, () => [live.phase === 'on', drawing(), Boolean(tv()), tv()?.no_picture, tuned(), tube.problem()], () => {
    if (tube.problem()) return alarm(tube.problem());
    if (drawing()) return null;
    const [title, why, help] = missing(tv(), tuned());
    return [h('strong', {}, title), why && h('p', {}, why), help && h('p', {}, help)];
  });
  const slow = region({ role: 'status' }, () => Boolean(tv()?.too_slow), () => tv()?.too_slow && note('This computer cannot keep up',
    'It gets more from the radio than it can read, so the picture stops at times. Close other programs that are busy, and other pages with this picture. If it stays, this computer is too slow for television. Everything else works.', 'warn'));
  const list = region({}, () => { const t = tv(); return t?.received && [t.programs, t.interrupted?.length, t.packets_damaged > 0 && Math.floor(Date.now() / 5000)]; }, () => tv()?.received && programs(tv(), mayFinish(live.job) && ((n) => watchTelevision(tuned(), n, { stay: true }))));
  const time = region({ class: 'onair' }, () => [live.phase, status()?.started_at], () => {
    const from = Date.parse(status()?.started_at);
    return [h('span', { class: `dot ${live.phase === 'on' ? 'busy' : 'fault'}` }), h('strong', {}, 'Live'), Boolean(from) && ticking(() => span(now() - from), { class: 'mono dim' })];
  });
  const keep = region({}, () => [live.phase, status()?.recording, status()?.record_limit_reached], () => live.phase === 'on' && mayFinish(live.job)
    && button(status().recording ? 'Stop recording' : 'Record', () => record(!live.status.recording), { tone: status().recording ? 'danger' : '', mark: 'record', 'aria-pressed': String(status().recording), disabled: Boolean(status().record_limit_reached) }));
  const kept = region({}, () => [status()?.recorded_seconds, status()?.recording], () => status()?.recording && !status().recorded_seconds ? h('span', { class: 'soft small', role: 'status', 'data-testid': 'nothing-kept' }, 'Nothing is recorded yet. It starts with the next picture.') : status()?.recorded_seconds > 0 && h('span', { class: 'mono', 'data-testid': 'recorded' }, `${span(status().recorded_seconds * 1000)} recorded`));
  const after = recordedNote();
  const quiet = region({}, () => tube.silent(), () => tube.silent() && button('Turn sound on', () => tube.loud(), { mark: 'sound', tone: 'primary' }));
  const hint = region({}, () => status()?.record_limit_reached, () => h('p', { class: 'dim small' }, status()?.record_limit_reached ? `One session keeps at most ${span(Math.round(status().recorded_seconds) * 1000)} of video. Settings, Limits has this.` : 'Pausing stops only the picture on this page. Recorded video stays on this station, and is saved when you press Stop.'));
  const whole = card({ is: ['heard', 'On the air'], 'data-testid': 'watching' }, head, h('div', { class: 'screen-frame', 'data-testid': 'screen' }, picture, empty), h('div', { class: 'transport' }, main, time, h('div', { class: 'extra' }, quiet, loud, keep, kept, fill(tube.el))), after, slow, list, hint);
  const el = region({}, () => going() && watching(), () => (going() && watching() ? whole : null));
  const drawn = el.update;
  el.update = () => {
    drawn();
    if (!going() || !watching()) return;
    if (tube.el.parentNode !== picture) { tube.el.className = 'screen'; swap(picture, tube.el); if (tube.wants()) tube.on(); }
    picture.hidden = !shown(tv());
    main.show(tube.playing());
    for (const part of [head, after, empty, slow, list, time, keep, kept, quiet, hint]) part.update();
  };
  el.update();
  return el;
}

// Without a recipe for television, the first click adds one, if this login may.
const mayAdd = () => canWatch() && !viewer() && can('manage');
export function blockedWatching() {
  if (!canWatch()) return 'No radio of this station can receive television now. It takes a HackRF, because a channel is wider than other radios can take in, and the newest container of the station.';
  if (!viewer() && !can('manage')) return 'This login has no recipe for television. The owner can add one, or allow this login to use it.';
  return blockedLive(viewer() || { class: 'broadcast_tv' });
}

// With stay, the page that asked shows the player itself.
export async function watchTelevision(hz, program, { stay = false } = {}) {
  const { middle } = tvChannel(hz);
  tube.expect(); // This runs in a click, which is when a browser allows sound.
  if (mayAdd()) await saveViewer(middle);
  if (!viewer()) return;
  start({ profile_id: viewer().id, ...onRadio(), tune: { frequency_hz: middle, ...(program && { program }) } });
  if (!stay && !location.hash.startsWith('#/look')) location.hash = '#/live';
}

async function saveViewer(hz) {
  const gains = state.profiles.find((p) => p.spectrum_sweep)?.spectrum_sweep.gains || { lna_gain_db: 16, vga_gain_db: 20 };
  await replace('/v1/admin/profiles/watch', {
    title: 'Watch television', class: 'broadcast_tv', max_duration_seconds: 60,
    broadcast_tv: { frequency_hz: hz, seconds: 30, gains: { ...gains, amp_enabled: false, bias_tee_enabled: false } },
  });
  await refresh();
}

export const watchButton = (hz, text = `Watch channel ${tvChannel(hz).number}`, tone = 'primary') => starting(text, blockedWatching, () => watchTelevision(hz), { tone, mark: 'screen' });
export const watchNote = () => {
  const words = blockedWatching() || trouble() || (mayAdd() && 'The first click also adds a recipe for television to the station.');
  return words && h('p', { class: 'soft small' }, words);
};

const air = {
  play: () => tube.on(), pause: () => tube.off(),
  about: () => ({ title: televised(live.status?.television) || titled(tuned()), artist: 'Television, live' }),
};
tube.watch(() => {
  if (!going() || !watching()) gone(air);
  else if (tube.playing()) plays(air);
  else describe(air, false);
});

// anyChannel is the field for a channel that no list offers.
export function anyChannel() {
  const field = h('input', { type: 'number', min: 2, max: 36, step: 1, required: true, 'aria-label': 'Television channel', placeholder: '25' });
  const middle = (n) => (n < 5 ? 57 + 6 * (n - 2) : n < 7 ? 79 + 6 * (n - 5) : n < 14 ? 177 + 6 * (n - 7) : 473 + 6 * (n - 14)) * 1e6;
  return region({ 'data-testid': 'any-channel' }, () => Boolean(blockedWatching()), () => !blockedWatching() && h('div', { class: 'stack tight' }, h('p', { class: 'label' }, 'Any other channel'),
    h('form', { class: 'inline', onsubmit: (event) => { event.preventDefault(); watchTelevision(middle(Number(field.value))); } }, field, h('button', { class: 'button' }, 'Watch')),
    h('p', { class: 'dim small' }, 'This is the channel on the air, 2 to 36. It is often another number than the one on a television.')));
}

// screenTuner lets someone choose a channel: one that arrives here, or any other. It has an update().
export function screenTuner() {
  const list = channelList({ tv_broadcast: 'Channels that arrive here' }, { play: (hz) => watchTelevision(hz), tuned: () => (watching() ? tuned() : 0), blocked: blockedWatching, verb: 'Watch' });
  const why = region({}, () => [blockedWatching(), mayAdd()], () => { const words = blockedWatching() || (mayAdd() && 'The first click also adds a recipe for television to the station.'); return words && h('p', { class: 'soft small' }, words); });
  const parts = [why, list, anyChannel()];
  const el = h('div', { class: 'stack', 'data-testid': 'screen-tuner' }, parts);
  el.update = () => { for (const part of parts) part.update(); };
  return el;
}

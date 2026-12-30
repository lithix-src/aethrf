// The player for recorded sound, and what television shares with it. The file is fetched with the page's login when someone
// presses Play, never before.
import { h, swap } from '../lib/dom.js';
import { blob } from '../lib/api.js';
import { bytes, hertz, plural, when } from '../lib/format.js';
import { describe, gone, plays, titled } from '../lib/nowplaying.js';
import { alarm, badge, button } from './fields.js';
import { deleteButton, removed } from './keep.js';
import { transport } from './transport.js';

const open = new Set(); // What holds a file in memory: { url, stop() }.
const release = () => { for (const one of open) { one.stop(); URL.revokeObjectURL(one.url); } open.clear(); };

// filePlayer plays a file of the station in `media`, an audio or video element.
export function filePlayer(media, { path, seconds, name, kind, about, of }) {
  const problem = h('div', {});
  const self = { media, of, play: () => toggle(), pause: () => media.pause(), at: () => media.currentTime, seek: (to) => { media.currentTime = Math.max(0, Math.min(to, seconds)); }, about };
  media.addEventListener('play', () => plays(self));
  media.addEventListener('pause', () => describe(self, false));

  let fetched = null;
  const file = () => {
    fetched ||= blob(path).then((data) => {
      const url = URL.createObjectURL(data);
      open.add({ url, stop() { media.pause(); gone(self); } });
      const at = media.currentTime; // A place that was chosen before the file was there.
      media.src = url;
      media.currentTime = at;
      return url;
    }).catch((err) => { fetched = null; throw err; });
    return fetched;
  };
  const attempt = async (what) => {
    swap(problem);
    try { await what(); } catch (err) { if (!['NotAllowedError', 'AbortError'].includes(err.name)) swap(problem, alarm(err.message)); }
  };
  const toggle = () => attempt(async () => {
    if (!media.paused) { media.pause(); return; }
    await file();
    await media.play();
  });
  const save = button('Save', () => attempt(async () => { h('a', { href: await file(), download: name }).click(); }), { mark: 'down', title: `Save as ${kind}` });
  return { toggle, save, problem, attempt };
}

// player shows one recording of the observation `o`. With now, it starts by itself, if the browser
// allows that.
export function player(r, o, { now = false } = {}) {
  const box = h('div', { class: 'player', 'data-testid': 'recording' });
  const sound = h('audio', { preload: 'none' });
  const { toggle, save, problem, attempt } = filePlayer(sound, { path: `/v1/recordings/${r.id}/audio`, seconds: r.seconds, name: `${r.id}.wav`, kind: 'a WAV file', of: { observation_id: o?.id, frequency_hz: r.frequency_hz }, about: () => ({ title: titled(r.frequency_hz, o?.station_text), artist: `Recorded ${when(r.started_at)}` }) });
  const drop = deleteButton(`/v1/admin/recordings/${r.id}`, 'sound', attempt, () => { sound.pause(); swap(body, removed('deleted', 'sound')); });
  const body = h('div', { class: 'stack' }, removed(r.state, 'sound') || [transport(sound, r.seconds, toggle, save, drop), sound]);
  swap(box, h('div', { class: 'setting' }, h('div', {}, h('strong', {}, hertz(r.frequency_hz)), h('p', { class: 'soft small' }, `${when(r.started_at, true)} · ${plural(Math.round(r.seconds), 'second')} · ${bytes(r.bytes)}`)),
    r.station_heard ? badge('good', r.stereo_pilot ? 'Station heard, in stereo' : 'Station heard') : badge('warn', 'Probably only static')),
  body, problem);
  if (now && r.state === 'available') toggle();
  return box;
}

player.release = release;

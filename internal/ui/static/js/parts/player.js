// The player for recorded sound. The file is fetched with the page's login when someone
// presses Play, never before.
import { h, swap } from '../lib/dom.js';
import { blob } from '../lib/api.js';
import { bytes, hertz, plural, when } from '../lib/format.js';
import { describe, gone, plays, titled } from '../lib/nowplaying.js';
import { alarm, badge, button, note } from './fields.js';
import { transport } from './transport.js';

const open = new Set(); // What holds a file in memory: { url, stop() }.
const release = () => { for (const one of open) { one.stop(); URL.revokeObjectURL(one.url); } open.clear(); };

// player shows one recording of the observation `o`. With now, it starts by itself, if the browser
// allows that.
export function player(r, o, { now = false } = {}) {
  const seconds = Math.round(r.seconds);
  const box = h('div', { class: 'player', 'data-testid': 'recording' });
  const problem = h('div', {});
  const sound = h('audio', { preload: 'none' });
  const self = {
    play: () => toggle(), pause: () => sound.pause(), at: () => sound.currentTime, seek: (to) => { sound.currentTime = Math.max(0, Math.min(to, r.seconds)); },
    about: () => ({ title: titled(r.frequency_hz, o?.station_text), artist: `Recorded ${when(r.started_at)}` }),
  };
  sound.addEventListener('play', () => plays(self));
  sound.addEventListener('pause', () => describe(self, false));

  let fetched = null;
  const file = () => {
    fetched ||= blob(`/v1/recordings/${r.id}/audio`).then((data) => {
      const url = URL.createObjectURL(data);
      open.add({ url, stop() { sound.pause(); gone(self); } });
      const at = sound.currentTime; // A place that was chosen before the file was there.
      sound.src = url;
      sound.currentTime = at;
      return url;
    }).catch((err) => { fetched = null; throw err; });
    return fetched;
  };
  const attempt = async (what) => {
    swap(problem);
    try { await what(); } catch (err) { if (!['NotAllowedError', 'AbortError'].includes(err.name)) swap(problem, alarm(err.message)); }
  };
  const toggle = () => attempt(async () => {
    if (!sound.paused) { sound.pause(); return; }
    await file();
    await sound.play();
  });
  const save = button('Save', () => attempt(async () => { h('a', { href: await file(), download: `${r.id}.wav` }).click(); }), { mark: 'down', title: 'Save as a WAV file' });

  swap(box, h('div', { class: 'setting' }, h('div', {}, h('strong', {}, hertz(r.frequency_hz)), h('p', { class: 'soft small' }, `${when(r.started_at, true)} · ${plural(seconds, 'second')} · ${bytes(r.bytes)}`)),
    r.station_heard ? badge('good', r.stereo_pilot ? 'Station heard, in stereo' : 'Station heard') : badge('warn', 'Probably only static')),
  r.state === 'expired' ? note('', 'This sound was removed because the station keeps sound for a limited time. The rest of the record is kept.') : [transport(sound, r.seconds, toggle, save), sound], problem);
  if (now && r.state !== 'expired') toggle();
  return box;
}

player.release = release;

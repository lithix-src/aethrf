// Recorded sound: fetched with the page's login when someone presses Play, never before.
import { h, swap } from '../lib/dom.js';
import { blob } from '../lib/api.js';
import { bytes, hertz, plural, when } from '../lib/format.js';
import { alarm, badge, button, note } from './fields.js';

const open = new Set(); // Addresses that hold a file in memory.
const release = () => { for (const url of open) URL.revokeObjectURL(url); open.clear(); };

// With now, it starts by itself, if the browser allows that.
export function player(r, { now = false } = {}) {
  const seconds = Math.round(r.seconds);
  const box = h('div', { class: 'player', 'data-testid': 'recording' });
  const play = button(`Play ${seconds} s`, async () => {
    play.disabled = true;
    swap(problem);
    try {
      const url = URL.createObjectURL(await blob(`/v1/recordings/${r.id}/audio`));
      open.add(url);
      const sound = h('audio', { controls: true, src: url });
      play.replaceWith(sound, h('a', { class: 'button', href: url, download: `${r.id}.wav` }, 'Save as WAV'));
      await sound.play();
    } catch (err) {
      play.disabled = false;
      if (err.name !== 'NotAllowedError') swap(problem, alarm(err.message));
    }
  }, { tone: 'primary', mark: 'play' });
  const problem = h('div', {});
  swap(box, h('div', { class: 'setting' }, h('div', {}, h('strong', {}, hertz(r.frequency_hz)), h('p', { class: 'soft small' }, `${when(r.started_at, true)} · ${plural(seconds, 'second')} · ${bytes(r.bytes)}`)),
    r.station_heard ? badge('good', r.stereo_pilot ? 'Station heard, in stereo' : 'Station heard') : badge('warn', 'Probably only static')),
  r.state === 'expired' ? note('', 'This sound was removed because the station keeps sound for a limited time. The rest of the record is kept.') : h('div', { class: 'actions' }, play), problem);
  if (now && r.state !== 'expired') play.click();
  return box;
}

player.release = release;

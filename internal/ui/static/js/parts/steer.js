// What plays on this page, for the local agent: what it is, and louder, mute, pause, full screen and recording by words.
// The station says what was meant (see internal/discuss/control.go), and here it is done.
import { going, hearing, live, mayFinish, record, watching } from '../lib/live.js';
import { inPlayer } from '../lib/nowplaying.js';
import { speaker } from '../lib/sound.js';
import { tube } from '../lib/tube.js';
import { wide } from './screen.js';

const STEP = 0.2;
const onAir = () => going() && (watching() ? 'video' : hearing() && 'audio');

// playing says what is in the player, only with numbers and IDs. Undefined is nothing.
export function playing() {
  const player = onAir();
  if (player) {
    const hz = live.status?.television?.frequency_hz || live.status?.frequency_hz || live.job?.tune?.frequency_hz;
    return { player, live: true, state: (player === 'video' ? tube : speaker).playing() ? 'playing' : 'paused', ...(live.status?.recording && { recording: true }), ...(hz && { frequency_hz: hz }) };
  }
  const one = inPlayer();
  return one?.media ? { player: one.media.tagName.toLowerCase(), state: one.media.paused ? 'paused' : 'playing', ...one.of } : undefined;
}

// parts of what plays: how to turn it on and off, its sound, and its picture.
function current() {
  const player = onAir();
  if (player === 'audio') return { play: () => speaker.on(), pause: () => speaker.off(), mute: () => speaker.off(), loud: () => speaker.on() };
  const one = !player && inPlayer();
  const media = player ? tube.el : one?.media;
  if (!media) throw new Error('Nothing plays on this page.');
  return {
    media, mute: () => { media.muted = true; }, loud: () => { media.muted = false; },
    play: () => (player ? tube.on() : media.paused && one.play()), pause: () => (player ? tube.off() : media.pause()),
  };
}

// loudness moves every volume control of the page, and each tells its own player.
function loudness(to, it) {
  const level = Math.max(0, Math.min(1, to));
  speaker.setVolume(level);
  if (it.media) it.media.volume = level;
  for (const el of document.querySelectorAll('.volume input')) { el.value = level * 100; el.dispatchEvent(new Event('input')); }
  if (level > 0) it.loud();
}

const controls = {
  play: (it) => it.play(), pause: (it) => it.pause(), mute: (it) => it.mute(), unmute: (it) => it.loud(),
  louder: (it) => loudness(speaker.volume() + STEP, it), quieter: (it) => loudness(speaker.volume() - STEP, it), volume: (it, { volume }) => loudness(volume / 100, it),
  async full_screen(it) {
    if (!it.media) throw new Error('Sound has no picture that could fill the screen.');
    try { if (!document.fullscreenElement) await wide(it.media); } catch { throw new Error('The browser wants a click for that. Press Full screen next to the picture.'); }
  },
  start_recording: () => keep(true), stop_recording: () => keep(false),
};

function keep(on) {
  if (!onAir() || !mayFinish(live.job)) throw new Error('Only a live session of yours can be recorded.');
  return record(on);
}

export async function steer(action) {
  const done = controls[action.control];
  if (!done) throw new Error('This page cannot do that yet. Reload it to get the version of the station.');
  await done(current(), action);
}
